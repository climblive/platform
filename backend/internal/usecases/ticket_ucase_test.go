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

func TestClaimTicket(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		repo := new(ticketRepositoryMock)
		tx := new(transactionMock)
		broker := new(eventBrokerMock)
		competition := domain.Competition{
			ID:                testutils.RandomCompetitionID(),
			Ownership:         domain.OwnershipData{OrganizerID: 1},
			NameRetentionTime: time.Hour,
		}
		ticket := domain.Ticket{
			ID:               uuid.New(),
			CompetitionID:    competition.ID,
			RegistrationCode: "ABCD1234",
		}
		category := domain.Category{
			ID:            2,
			CompetitionID: competition.ID,
			TimeEnd:       time.Now().Add(time.Hour),
		}
		repo.On("Begin").Return(tx, nil)
		repo.On("LockTicketByCode", mock.Anything, tx, ticket.RegistrationCode).Return(ticket, nil)
		repo.On("GetCompetition", mock.Anything, tx, competition.ID).Return(competition, nil)
		repo.On("GetCategory", mock.Anything, tx, category.ID).Return(category, nil)
		expected := domain.Competitor{
			CompetitionID:    competition.ID,
			Ownership:        competition.Ownership,
			CategoryID:       category.ID,
			Name:             "Alice",
			RegistrationCode: ticket.RegistrationCode,
			Entered:          time.Now(),
			ScrubBefore:      category.TimeEnd.Add(time.Hour),
		}
		stored := expected
		stored.ID = 3
		repo.On("StoreCompetitor", mock.Anything, tx, expected).Return(stored, nil)
		claimed := ticket
		claimed.CompetitorID, claimed.ClaimedAt = stored.ID, stored.Entered
		repo.On("StoreTicket", mock.Anything, tx, claimed).Return(nil)
		tx.On("Commit").Return(nil)
		tx.On("Rollback").Return()
		broker.On("Dispatch", competition.ID, domain.CompetitorEnteredEvent{
			CompetitorID: stored.ID,
			CategoryID:   category.ID,
		}).Return()
		broker.On(
			"Dispatch",
			competition.ID,
			domain.CompetitorReenteredFinalsEvent{CompetitorID: stored.ID},
		).Return()
		broker.On("Dispatch", competition.ID, domain.CompetitorPublicInfoUpdatedEvent{
			CompetitorID: stored.ID,
			CategoryID:   category.ID,
			Name:         stored.Name,
		}).Return()
		uc := usecases.TicketUseCase{Repo: repo, EventBroker: broker}

		competitor, err := uc.ClaimTicket(t.Context(), competition.ID, "abcd1234", domain.CompetitorRegistrationRequest{
			Name:       " Alice ",
			CategoryID: category.ID,
		})

		require.NoError(t, err)
		assert.Equal(t, stored.ID, competitor.ID)
		assert.Equal(t, "Alice", competitor.Name)
		repo.AssertExpectations(t)
		tx.AssertExpectations(t)
		broker.AssertExpectations(t)
	})
}

func TestClaimTicketAlreadyClaimed(t *testing.T) {
	repo := new(ticketRepositoryMock)
	tx := new(transactionMock)
	ticket := domain.Ticket{
		ID:               uuid.New(),
		CompetitionID:    testutils.RandomCompetitionID(),
		RegistrationCode: "12345678",
		CompetitorID:     3,
	}
	repo.On("Begin").Return(tx, nil)
	repo.On("LockTicketByCode", mock.Anything, tx, ticket.RegistrationCode).Return(ticket, nil)
	tx.On("Rollback").Return()
	uc := usecases.TicketUseCase{Repo: repo}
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
	repo := new(ticketRepositoryMock)
	tx := new(transactionMock)
	ticket := domain.Ticket{
		ID:               uuid.New(),
		CompetitionID:    testutils.RandomCompetitionID(),
		RegistrationCode: "12345678",
	}
	repo.On("Begin").Return(tx, nil)
	repo.On("LockTicketByCode", mock.Anything, tx, ticket.RegistrationCode).Return(ticket, nil)
	tx.On("Rollback").Return()
	uc := usecases.TicketUseCase{Repo: repo}
	_, err := uc.ClaimTicket(
		t.Context(),
		testutils.RandomCompetitionID(),
		ticket.RegistrationCode,
		domain.CompetitorRegistrationRequest{},
	)
	assert.ErrorIs(t, err, domain.ErrInvalidData)
	tx.AssertNotCalled(t, "Commit")
}

func TestClaimTicketEnded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		repo := new(ticketRepositoryMock)
		tx := new(transactionMock)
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
		repo.On("Begin").Return(tx, nil)
		repo.On("LockTicketByCode", mock.Anything, tx, ticket.RegistrationCode).Return(ticket, nil)
		repo.On("GetCompetition", mock.Anything, tx, competition.ID).Return(competition, nil)
		repo.On("GetCategory", mock.Anything, tx, category.ID).Return(category, nil)
		tx.On("Rollback").Return()
		uc := usecases.TicketUseCase{Repo: repo}
		_, err := uc.ClaimTicket(t.Context(), competition.ID, ticket.RegistrationCode, domain.CompetitorRegistrationRequest{
			Name:       "Alice",
			CategoryID: category.ID,
		})
		assert.ErrorIs(t, err, domain.ErrCompetitionEnded)
		repo.AssertNotCalled(t, "StoreTicket", mock.Anything, mock.Anything, mock.Anything)
		tx.AssertNotCalled(t, "Commit")
	})
}

func TestClaimTicketInvalidNameDoesNotConsume(t *testing.T) {
	repo := new(ticketRepositoryMock)
	tx := new(transactionMock)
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
	repo.On("Begin").Return(tx, nil)
	repo.On("LockTicketByCode", mock.Anything, tx, ticket.RegistrationCode).Return(ticket, nil)
	repo.On("GetCompetition", mock.Anything, tx, competition.ID).Return(competition, nil)
	repo.On("GetCategory", mock.Anything, tx, category.ID).Return(category, nil)
	tx.On("Rollback").Return()
	uc := usecases.TicketUseCase{Repo: repo}
	_, err := uc.ClaimTicket(t.Context(), competition.ID, ticket.RegistrationCode, domain.CompetitorRegistrationRequest{
		Name:       "  ",
		CategoryID: category.ID,
	})
	assert.ErrorIs(t, err, domain.ErrEmptyName)
	repo.AssertNotCalled(t, "StoreCompetitor", mock.Anything, mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "StoreTicket", mock.Anything, mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "Commit")
	tx.AssertExpectations(t)
}

func TestClaimTicketCategoryOutsideCompetition(t *testing.T) {
	repo := new(ticketRepositoryMock)
	tx := new(transactionMock)
	competition := domain.Competition{ID: testutils.RandomCompetitionID()}
	ticket := domain.Ticket{
		ID:               uuid.New(),
		CompetitionID:    competition.ID,
		RegistrationCode: "12345678",
	}
	category := domain.Category{ID: 2, CompetitionID: testutils.RandomCompetitionID()}
	repo.On("Begin").Return(tx, nil)
	repo.On("LockTicketByCode", mock.Anything, tx, ticket.RegistrationCode).Return(ticket, nil)
	repo.On("GetCompetition", mock.Anything, tx, competition.ID).Return(competition, nil)
	repo.On("GetCategory", mock.Anything, tx, category.ID).Return(category, nil)
	tx.On("Rollback").Return()
	uc := usecases.TicketUseCase{Repo: repo}
	_, err := uc.ClaimTicket(t.Context(), competition.ID, ticket.RegistrationCode, domain.CompetitorRegistrationRequest{
		Name:       "Alice",
		CategoryID: category.ID,
	})
	assert.ErrorIs(t, err, domain.ErrInvalidData)
	repo.AssertNotCalled(t, "StoreTicket", mock.Anything, mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "Commit")
}
