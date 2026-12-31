package usecases_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/testutils"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type ticketRepositoryMock struct {
	repositoryMock
}

func (m *ticketRepositoryMock) GetTicketByCode(ctx context.Context, tx domain.Transaction, code string) (domain.Ticket, error) {
	args := m.Called(ctx, tx, code)
	return args.Get(0).(domain.Ticket), args.Error(1)
}

func (m *ticketRepositoryMock) LockTicketByCode(ctx context.Context, tx domain.Transaction, code string) (domain.Ticket, error) {
	args := m.Called(ctx, tx, code)
	return args.Get(0).(domain.Ticket), args.Error(1)
}

func (m *ticketRepositoryMock) GetTicketsByCompetition(ctx context.Context, tx domain.Transaction, id domain.CompetitionID) ([]domain.Ticket, error) {
	args := m.Called(ctx, tx, id)
	return args.Get(0).([]domain.Ticket), args.Error(1)
}

func (m *ticketRepositoryMock) LockCompetition(ctx context.Context, tx domain.Transaction, id domain.CompetitionID) error {
	return m.Called(ctx, tx, id).Error(0)
}

func TestCreateTickets(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		repo := new(ticketRepositoryMock)
		auth := new(authorizerMock)
		codes := new(codeGeneratorMock)
		tx := new(transactionMock)
		competition := domain.Competition{
			ID:        testutils.RandomCompetitionID(),
			Ownership: domain.OwnershipData{OrganizerID: 1},
		}
		ticket := domain.Ticket{
			Number:           500,
			CompetitionID:    competition.ID,
			RegistrationCode: "12345678",
			CreatedAt:        time.Now(),
		}
		repo.On("GetCompetition", mock.Anything, nil, competition.ID).Return(competition, nil)
		auth.On("HasOwnership", mock.Anything, competition.Ownership).Return(domain.OrganizerRole, nil)
		repo.On("Begin").Return(tx, nil)
		locked := repo.On("LockCompetition", mock.Anything, tx, competition.ID).Return(nil).Once()
		existing := make([]domain.Ticket, 499)
		for i := range existing {
			existing[i].Number = i + 1
		}
		listed := repo.On("LockTicketsByCompetition", mock.Anything, tx, competition.ID).Return(existing, nil).Once().NotBefore(locked)
		codes.On("Generate", 8).Return("87654321").Once()
		codes.On("Generate", 8).Return(ticket.RegistrationCode).Once()
		collision := repo.On("StoreTicket", mock.Anything, tx, mock.Anything).Run(func(args mock.Arguments) {
			actual := args.Get(2).(domain.Ticket)
			assert.NotEqual(t, domain.TicketID{}, actual.ID)
			ticket.ID = actual.ID
			expected := ticket
			expected.RegistrationCode = "87654321"
			assert.Equal(t, expected, actual)
		}).Return(domain.ErrDuplicate).Once().NotBefore(listed)
		stored := repo.On("StoreTicket", mock.Anything, tx, mock.Anything).Run(func(args mock.Arguments) {
			actual := args.Get(2).(domain.Ticket)
			assert.Equal(t, ticket, actual)
		}).Return(nil).Once().NotBefore(collision)
		tx.On("Commit").Return(nil).Once().NotBefore(stored)
		tx.On("Rollback").Return()
		uc := usecases.TicketUseCase{Repo: repo, Authorizer: auth, CodeGenerator: codes}

		tickets, err := uc.CreateTickets(t.Context(), competition.ID, 1)

		require.NoError(t, err)
		assert.Equal(t, []domain.Ticket{ticket}, tickets)
		repo.AssertNotCalled(t, "StoreCompetitor", mock.Anything, mock.Anything, mock.Anything)
		repo.AssertExpectations(t)
		auth.AssertExpectations(t)
		codes.AssertExpectations(t)
		tx.AssertExpectations(t)
	})
}

func TestCreateTicketsBadCredentials(t *testing.T) {
	repo := new(ticketRepositoryMock)
	auth := new(authorizerMock)
	competition := domain.Competition{
		ID:        testutils.RandomCompetitionID(),
		Ownership: domain.OwnershipData{OrganizerID: 1},
	}
	repo.On("GetCompetition", mock.Anything, nil, competition.ID).Return(competition, nil)
	auth.On(
		"HasOwnership",
		mock.Anything,
		competition.Ownership,
	).Return(
		domain.NilRole,
		domain.ErrNoOwnership,
	)
	uc := usecases.TicketUseCase{Repo: repo, Authorizer: auth}
	_, err := uc.CreateTickets(t.Context(), competition.ID, 1)
	assert.ErrorIs(t, err, domain.ErrNoOwnership)
	repo.AssertNotCalled(t, "Begin")
}

func TestCreateTicketsLimit(t *testing.T) {
	repo := new(ticketRepositoryMock)
	auth := new(authorizerMock)
	tx := new(transactionMock)
	competition := domain.Competition{
		ID:        testutils.RandomCompetitionID(),
		Ownership: domain.OwnershipData{OrganizerID: 1},
	}
	repo.On("GetCompetition", mock.Anything, nil, competition.ID).Return(competition, nil)
	auth.On("HasOwnership", mock.Anything, competition.Ownership).Return(domain.OrganizerRole, nil)
	repo.On("Begin").Return(tx, nil)
	repo.On("LockCompetition", mock.Anything, tx, competition.ID).Return(nil)
	repo.On("LockTicketsByCompetition", mock.Anything, tx, competition.ID).Return(make([]domain.Ticket, 500), nil)
	tx.On("Rollback").Return()
	uc := usecases.TicketUseCase{Repo: repo, Authorizer: auth}
	_, err := uc.CreateTickets(t.Context(), competition.ID, 1)
	assert.ErrorIs(t, err, domain.ErrLimitExceeded)
	repo.AssertNotCalled(t, "StoreTicket", mock.Anything, mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "Commit")
}

func newClaim(t *testing.T, ticket domain.Ticket) (*usecases.TicketUseCase, *ticketRepositoryMock, *transactionMock, *roleAssignerMock, domain.Identity) {
	t.Helper()
	repo, tx, auth, roles := new(ticketRepositoryMock), new(transactionMock), new(authorizerMock), new(roleAssignerMock)
	identity := domain.Identity{ID: uuid.NewV4()}
	auth.On(
		"GetAuthentication",
		mock.Anything,
	).Return(
		domain.Authentication{
			Identity:  identity,
			SessionID: uuid.NewV4(),
		},
		nil,
	)
	repo.On("Begin").Return(tx, nil)
	repo.On("LockCompetition", mock.Anything, tx, ticket.CompetitionID).Return(nil)
	repo.On("LockTicketByCode", mock.Anything, tx, ticket.RegistrationCode).Return(ticket, nil)
	tx.On("Rollback").Return()
	return &usecases.TicketUseCase{
		Repo:       repo,
		Authorizer: auth,
		Roles:      roles,
	}, repo, tx, roles, identity
}

type roleAssignerMock struct{ mock.Mock }

func (m *roleAssignerMock) Assign(ctx context.Context, tx domain.Transaction, id domain.IdentityID, role domain.Role, resource domain.Resource) error {
	return m.Called(ctx, tx, id, role, resource).Error(0)
}

func TestClaimTicket(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		competition := domain.Competition{
			ID:                testutils.RandomCompetitionID(),
			Ownership:         domain.OwnershipData{OrganizerID: 1},
			NameRetentionTime: time.Hour,
		}
		ticket := domain.Ticket{
			ID:               uuid.New(),
			CompetitionID:    competition.ID,
			RegistrationCode: "12345678",
		}
		category := domain.Category{
			ID:            2,
			CompetitionID: competition.ID,
			TimeEnd:       time.Now().Add(time.Hour),
		}
		uc, repo, tx, roles, identity := newClaim(t, ticket)
		broker := new(eventBrokerMock)
		uc.EventBroker = broker
		repo.On("GetCompetition", mock.Anything, tx, competition.ID).Return(competition, nil)
		repo.On("GetCategory", mock.Anything, tx, category.ID).Return(category, nil)
		expected := domain.Competitor{
			CompetitionID: competition.ID,
			Ownership:     competition.Ownership,
			CategoryID:    category.ID,
			Name:          "Alice",
			Entered:       time.Now(),
			ScrubBefore:   category.TimeEnd.Add(time.Hour),
		}
		stored := expected
		stored.ID = 3
		repo.On("StoreCompetitor", mock.Anything, tx, expected).Return(stored, nil)
		assigned := roles.On(
			"Assign",
			mock.Anything,
			tx,
			identity.ID,
			domain.CompetitorRole,
			stored,
		).Return(nil).Once()
		ticket.CompetitorID, ticket.ClaimedAt = stored.ID, stored.Entered
		claimed := repo.On(
			"StoreTicket",
			mock.Anything,
			tx,
			ticket,
		).Return(nil).Once().NotBefore(assigned)
		tx.On("Commit").Return(nil).Once().NotBefore(claimed)
		broker.On("Dispatch", competition.ID, mock.Anything).Return().Times(3)

		competitor, err := uc.ClaimTicket(
			t.Context(),
			competition.ID,
			ticket.RegistrationCode,
			domain.CompetitorRegistrationRequest{
				Name:       " Alice ",
				CategoryID: category.ID,
			},
		)

		require.NoError(t, err)
		assert.Equal(t, stored.ID, competitor.ID)
		assert.Equal(t, "Alice", competitor.Name)
		repo.AssertExpectations(t)
		roles.AssertExpectations(t)
		tx.AssertExpectations(t)
		broker.AssertExpectations(t)
	})
}

func TestClaimTicketAlreadyClaimed(t *testing.T) {
	ticket := domain.Ticket{
		ID:               uuid.New(),
		CompetitionID:    testutils.RandomCompetitionID(),
		RegistrationCode: "12345678",
		CompetitorID:     3,
	}
	uc, repo, tx, _, _ := newClaim(t, ticket)
	_, err := uc.ClaimTicket(
		t.Context(),
		ticket.CompetitionID,
		ticket.RegistrationCode,
		domain.CompetitorRegistrationRequest{},
	)
	assert.ErrorIs(t, err, domain.ErrAlreadyRegistered)
	repo.AssertNotCalled(t, "StoreCompetitor", mock.Anything, mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "Commit")
}

func TestClaimTicketWrongCompetition(t *testing.T) {
	ticket := domain.Ticket{
		ID:               uuid.New(),
		CompetitionID:    testutils.RandomCompetitionID(),
		RegistrationCode: "12345678",
	}
	uc, repo, tx, _, _ := newClaim(t, ticket)
	other := testutils.RandomCompetitionID()
	repo.On("LockCompetition", mock.Anything, tx, other).Return(nil)
	_, err := uc.ClaimTicket(
		t.Context(),
		other,
		ticket.RegistrationCode,
		domain.CompetitorRegistrationRequest{},
	)
	assert.ErrorIs(t, err, domain.ErrInvalidData)
	tx.AssertNotCalled(t, "Commit")
}

func TestClaimTicketEnded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		competition := domain.Competition{ID: testutils.RandomCompetitionID(), GracePeriod: time.Minute}
		ticket := domain.Ticket{
			ID:               uuid.New(),
			CompetitionID:    competition.ID,
			RegistrationCode: "12345678",
		}
		category := domain.Category{
			ID:            2,
			CompetitionID: competition.ID,
			TimeEnd:       time.Now().Add(-time.Minute - time.Nanosecond),
		}
		uc, repo, tx, _, _ := newClaim(t, ticket)
		repo.On("GetCompetition", mock.Anything, tx, competition.ID).Return(competition, nil)
		repo.On("GetCategory", mock.Anything, tx, category.ID).Return(category, nil)
		_, err := uc.ClaimTicket(
			t.Context(),
			competition.ID,
			ticket.RegistrationCode,
			domain.CompetitorRegistrationRequest{
				Name:       "Alice",
				CategoryID: category.ID,
			},
		)
		assert.ErrorIs(t, err, domain.ErrCompetitionEnded)
		repo.AssertNotCalled(t, "StoreTicket", mock.Anything, mock.Anything, mock.Anything)
		tx.AssertNotCalled(t, "Commit")
	})
}

func TestClaimTicketInvalidNameDoesNotConsume(t *testing.T) {
	competition := domain.Competition{ID: testutils.RandomCompetitionID()}
	ticket := domain.Ticket{
		ID:               uuid.New(),
		CompetitionID:    competition.ID,
		RegistrationCode: "12345678",
	}
	category := domain.Category{
		ID:            2,
		CompetitionID: competition.ID,
		TimeEnd:       time.Now().Add(time.Hour),
	}
	uc, repo, tx, _, _ := newClaim(t, ticket)
	repo.On("GetCompetition", mock.Anything, tx, competition.ID).Return(competition, nil)
	repo.On("GetCategory", mock.Anything, tx, category.ID).Return(category, nil)
	_, err := uc.ClaimTicket(
		t.Context(),
		competition.ID,
		ticket.RegistrationCode,
		domain.CompetitorRegistrationRequest{
			Name:       "  ",
			CategoryID: category.ID,
		},
	)
	assert.ErrorIs(t, err, domain.ErrEmptyName)
	repo.AssertNotCalled(t, "StoreCompetitor", mock.Anything, mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "StoreTicket", mock.Anything, mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "Commit")
}

func TestClaimTicketCategoryOutsideCompetition(t *testing.T) {
	competition := domain.Competition{ID: testutils.RandomCompetitionID()}
	ticket := domain.Ticket{
		ID:               uuid.New(),
		CompetitionID:    competition.ID,
		RegistrationCode: "12345678",
	}
	category := domain.Category{ID: 2, CompetitionID: testutils.RandomCompetitionID()}
	uc, repo, tx, _, _ := newClaim(t, ticket)
	repo.On("GetCompetition", mock.Anything, tx, competition.ID).Return(competition, nil)
	repo.On("GetCategory", mock.Anything, tx, category.ID).Return(category, nil)
	_, err := uc.ClaimTicket(
		t.Context(),
		competition.ID,
		ticket.RegistrationCode,
		domain.CompetitorRegistrationRequest{
			Name:       "Alice",
			CategoryID: category.ID,
		},
	)
	assert.ErrorIs(t, err, domain.ErrInvalidData)
	repo.AssertNotCalled(t, "StoreTicket", mock.Anything, mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "Commit")
}

func TestClaimTicketRequiresSession(t *testing.T) {
	auth, repo := new(authorizerMock), new(ticketRepositoryMock)
	auth.On(
		"GetAuthentication",
		mock.Anything,
	).Return(
		domain.Authentication{},
		domain.ErrNotAuthenticated,
	)
	uc := usecases.TicketUseCase{Repo: repo, Authorizer: auth}
	_, err := uc.ClaimTicket(
		t.Context(),
		testutils.RandomCompetitionID(),
		"12345678",
		domain.CompetitorRegistrationRequest{},
	)
	assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
	repo.AssertNotCalled(t, "Begin")
}

func TestClaimTicketConflictingAssociationRollsBack(t *testing.T) {
	competition := domain.Competition{ID: testutils.RandomCompetitionID()}
	ticket := domain.Ticket{
		ID:               uuid.New(),
		CompetitionID:    competition.ID,
		RegistrationCode: "12345678",
	}
	category := domain.Category{
		ID:            2,
		CompetitionID: competition.ID,
		TimeEnd:       time.Now().Add(time.Hour),
	}
	uc, repo, tx, roles, identity := newClaim(t, ticket)
	repo.On("GetCompetition", mock.Anything, tx, competition.ID).Return(competition, nil)
	repo.On("GetCategory", mock.Anything, tx, category.ID).Return(category, nil)
	stored := domain.Competitor{ID: 3, CompetitionID: competition.ID}
	repo.On("StoreCompetitor", mock.Anything, tx, mock.Anything).Return(stored, nil)
	roles.On(
		"Assign",
		mock.Anything,
		tx,
		identity.ID,
		domain.CompetitorRole,
		stored,
	).Return(domain.ErrAlreadyRegistered)
	_, err := uc.ClaimTicket(
		t.Context(),
		competition.ID,
		ticket.RegistrationCode,
		domain.CompetitorRegistrationRequest{
			Name:       "Alice",
			CategoryID: category.ID,
		},
	)
	assert.ErrorIs(t, err, domain.ErrAlreadyRegistered)
	repo.AssertNotCalled(t, "StoreTicket", mock.Anything, mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "Commit")
	tx.AssertExpectations(t)
}

func TestClaimedTicketCannotLookUpScorecard(t *testing.T) {
	repo := new(ticketRepositoryMock)
	repo.On(
		"GetTicketByCode",
		mock.Anything,
		nil,
		"12345678",
	).Return(
		domain.Ticket{CompetitorID: 3},
		nil,
	)
	uc := usecases.TicketUseCase{Repo: repo}
	_, err := uc.GetTicketByCode(t.Context(), "12345678")
	assert.ErrorIs(t, err, domain.ErrAlreadyRegistered)
}

func TestFullCompetitionDoesNotConsumePrintedTicket(t *testing.T) {
	competition := domain.Competition{ID: uuid.NewV4(), RegisteredCompetitors: 500}
	ticket := domain.Ticket{
		ID:               uuid.New(),
		CompetitionID:    competition.ID,
		RegistrationCode: "12345678",
	}
	uc, repo, tx, roles, _ := newClaim(t, ticket)
	repo.On("GetCompetition", mock.Anything, tx, competition.ID).Return(competition, nil)
	_, err := uc.ClaimTicket(
		t.Context(),
		competition.ID,
		ticket.RegistrationCode,
		domain.CompetitorRegistrationRequest{
			Name:       "Alice",
			CategoryID: 1,
		},
	)
	assert.ErrorIs(t, err, domain.ErrCompetitionFull)
	repo.AssertNotCalled(t, "StoreCompetitor", mock.Anything, mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "StoreTicket", mock.Anything, mock.Anything, mock.Anything)
	roles.AssertNotCalled(
		t,
		"Assign",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
	tx.AssertNotCalled(t, "Commit")
}
