package usecases_test

import (
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/grants"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRegistrationIssuanceUsesTrustedCompetitionScope(t *testing.T) {
	repo, auth := new(recoveryRepositoryMock), new(authorizerMock)
	competition := domain.Competition{
		ID:        uuid.NewV4(),
		Ownership: domain.OwnershipData{OrganizerID: 4},
	}
	issuer := domain.Identity{ID: uuid.NewV4(), Email: "organizer@example.invalid"}
	repo.On("GetCompetition", mock.Anything, nil, competition.ID).Return(competition, nil)
	auth.On(
		"Authorize",
		mock.Anything,
		domain.GrantRegistration,
		competition,
	).Return(nil).Once()
	auth.On(
		"GetAuthentication",
		mock.Anything,
	).Return(
		domain.Authentication{
			Identity:  issuer,
			SessionID: uuid.NewV4(),
		},
		nil,
	)
	service := recoveryGrants(t)
	uc := usecases.RegistrationUseCase{Repo: repo, Authorizer: auth, Grants: service}
	token, err := uc.Issue(t.Context(), competition.ID)
	require.NoError(t, err)
	grant, err := service.ReadRegistration(token.Token)
	require.NoError(t, err)
	assert.Equal(t, competition.ID, grant.CompetitionID)
	auth.AssertExpectations(t)
}

func TestRegistrationIssuanceRequiresPermission(t *testing.T) {
	repo, auth := new(recoveryRepositoryMock), new(authorizerMock)
	competition := domain.Competition{
		ID:        uuid.NewV4(),
		Ownership: domain.OwnershipData{OrganizerID: 4},
	}
	repo.On("GetCompetition", mock.Anything, nil, competition.ID).Return(competition, nil)
	auth.On(
		"Authorize",
		mock.Anything,
		domain.GrantRegistration,
		competition,
	).Return(domain.ErrNotAuthorized)
	uc := usecases.RegistrationUseCase{Repo: repo, Authorizer: auth}
	_, err := uc.Issue(t.Context(), competition.ID)
	assert.ErrorIs(t, err, domain.ErrNotAuthorized)
	auth.AssertNotCalled(t, "GetAuthentication", mock.Anything)
}

func TestRegistrationExchangeReusesNamedSessionWithoutIssuerLookup(t *testing.T) {
	repo, sessions := new(recoveryRepositoryMock), new(recoverySessionsMock)
	service := recoveryGrants(t)
	competition := domain.Competition{ID: uuid.NewV4(), Name: "Competition"}
	identity := domain.Identity{ID: uuid.NewV4(), Email: "recipient@example.invalid"}
	session := domain.Session{ID: uuid.NewV4(), IdentityID: identity.ID}
	original, err := service.IssueRegistration(competition.ID)
	require.NoError(t, err)
	repo.On("GetCompetition", mock.Anything, nil, competition.ID).Return(competition, nil)
	sessions.On(
		"Anonymous",
		mock.Anything,
		"existing cookie",
	).Return(
		session,
		identity,
		"existing cookie",
		nil,
	).Once()
	uc := usecases.RegistrationUseCase{Repo: repo, Sessions: sessions, Grants: service}
	confirmation, actual, secret, err := uc.Exchange(t.Context(), original.Token, "existing cookie")
	require.NoError(t, err)
	assert.Equal(t, session, actual)
	assert.Equal(t, "existing cookie", secret)
	assert.Equal(t, identity, confirmation.Identity)
	assert.Equal(t, competition.Name, confirmation.CompetitionName)
	completion, err := service.ReadRegistrationCompletion(confirmation.Completion.Token)
	require.NoError(t, err)
	assert.Equal(t, session.ID, completion.SessionID)
	repo.AssertNotCalled(t, "Begin")
	sessions.AssertExpectations(t)
}

func TestRegistrationInvalidExchangeDoesNotCreateSession(t *testing.T) {
	sessions := new(recoverySessionsMock)
	uc := usecases.RegistrationUseCase{Sessions: sessions, Grants: recoveryGrants(t)}
	_, _, _, err := uc.Exchange(t.Context(), "not a grant", "")
	assert.ErrorIs(t, err, domain.ErrInvalidGrant)
	sessions.AssertNotCalled(t, "Anonymous", mock.Anything, mock.Anything)
}

type registrationFixture struct {
	uc          usecases.RegistrationUseCase
	repo        *recoveryRepositoryMock
	auth        *authorizerMock
	roles       *roleAssignerMock
	tx          *transactionMock
	session     domain.Session
	competition domain.Competition
	token       string
}

func newRegistrationFixture(t *testing.T) *registrationFixture {
	t.Helper()
	repo, auth, roles, tx := new(recoveryRepositoryMock), new(authorizerMock), new(roleAssignerMock), new(transactionMock)
	session := domain.Session{
		ID:         uuid.NewV4(),
		IdentityID: uuid.NewV4(),
		ExpiresAt:  time.Now().Add(time.Hour),
	}
	competition := domain.Competition{
		ID:        uuid.NewV4(),
		Ownership: domain.OwnershipData{OrganizerID: 1},
	}
	service := recoveryGrants(t)
	original, err := service.IssueRegistration(competition.ID)
	require.NoError(t, err)
	grant, err := service.ReadRegistration(original.Token)
	require.NoError(t, err)
	completion, err := service.ExchangeRegistration(grant, session.ID)
	require.NoError(t, err)
	return &registrationFixture{
		uc: usecases.RegistrationUseCase{
			Repo:       repo,
			Authorizer: auth,
			Grants:     service,
			Roles:      roles,
		},
		repo:        repo,
		auth:        auth,
		roles:       roles,
		tx:          tx,
		session:     session,
		competition: competition,
		token:       completion.Token,
	}
}

func (f *registrationFixture) expectTransaction() *mock.Call {
	f.auth.On(
		"GetAuthentication",
		mock.Anything,
	).Return(
		domain.Authentication{
			Identity:  domain.Identity{ID: f.session.IdentityID},
			SessionID: f.session.ID,
		},
		nil,
	)
	f.repo.On("Begin").Return(f.tx, nil)
	locked := f.repo.On("LockCompetition", mock.Anything, f.tx, f.competition.ID).Return(nil)
	f.repo.On(
		"GetSessionByID",
		mock.Anything,
		f.tx,
		f.session.ID,
	).Return(
		f.session,
		nil,
	).NotBefore(locked)
	f.tx.On("Rollback").Return()
	return locked
}

func TestRegistrationCompletionCreatesCompetitorAndAssociationWithoutTicket(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newRegistrationFixture(t)
		f.expectTransaction()
		f.competition.RegisteredCompetitors = 499
		f.repo.On("GetCompetition", mock.Anything, f.tx, f.competition.ID).Return(f.competition, nil)
		time.Sleep(grants.RegistrationLifetime + time.Nanosecond)
		category := domain.Category{
			ID:            2,
			CompetitionID: f.competition.ID,
			TimeEnd:       time.Now().Add(time.Hour),
		}
		f.repo.On("GetCategory", mock.Anything, f.tx, category.ID).Return(category, nil)
		expected := domain.Competitor{
			Ownership:     f.competition.Ownership,
			CompetitionID: f.competition.ID,
			CategoryID:    category.ID,
			Name:          "Alice",
			Entered:       time.Now(),
			ScrubBefore:   category.TimeEnd,
		}
		stored := expected
		stored.ID = 123
		f.repo.On("StoreCompetitor", mock.Anything, f.tx, expected).Return(stored, nil).Once()
		assigned := f.roles.On(
			"Assign",
			mock.Anything,
			f.tx,
			f.session.IdentityID,
			domain.CompetitorRole,
			stored,
		).Return(nil).Once()
		f.tx.On("Commit").Return(nil).Once().NotBefore(assigned)
		broker := new(eventBrokerMock)
		broker.On("Dispatch", f.competition.ID, mock.Anything).Return().Times(3)
		f.uc.EventBroker = broker
		actual, err := f.uc.Complete(
			t.Context(),
			f.token,
			domain.CompetitorRegistrationRequest{
				Name:       " Alice ",
				CategoryID: category.ID,
			},
		)
		require.NoError(t, err)
		assert.Equal(t, stored.ID, actual.ID)
		assert.Equal(t, "Alice", actual.Name)
		f.repo.AssertExpectations(t)
		f.roles.AssertExpectations(t)
		f.tx.AssertExpectations(t)
		f.auth.AssertNotCalled(t, "Authorize", mock.Anything, mock.Anything, mock.Anything)
	})
}

func TestRegistrationCompletionRejectsCopiedToken(t *testing.T) {
	f := newRegistrationFixture(t)
	f.auth.On(
		"GetAuthentication",
		mock.Anything,
	).Return(
		domain.Authentication{
			Identity:  domain.Identity{ID: uuid.NewV4()},
			SessionID: uuid.NewV4(),
		},
		nil,
	)
	_, err := f.uc.Complete(t.Context(), f.token, domain.CompetitorRegistrationRequest{})
	assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
	f.repo.AssertNotCalled(t, "Begin")
}

func TestRegistrationCompletionRejectsRevokedSessionAfterAuthentication(t *testing.T) {
	f := newRegistrationFixture(t)
	f.session.RevokedAt = time.Now()
	f.expectTransaction()
	_, err := f.uc.Complete(t.Context(), f.token, domain.CompetitorRegistrationRequest{})
	assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
	f.repo.AssertNotCalled(t, "StoreCompetitor", mock.Anything, mock.Anything, mock.Anything)
	f.tx.AssertNotCalled(t, "Commit")
}

func TestRegistrationCompletionRejectsSessionExpiryAfterLockWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newRegistrationFixture(t)
		f.session.ExpiresAt = time.Now().Add(time.Minute)
		f.expectTransaction().Run(func(mock.Arguments) { time.Sleep(time.Minute + time.Nanosecond) })
		_, err := f.uc.Complete(t.Context(), f.token, domain.CompetitorRegistrationRequest{})
		assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
		f.tx.AssertNotCalled(t, "Commit")
	})
}

func TestRegistrationCompletionRejectsTokenExpiryAfterLockWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newRegistrationFixture(t)
		f.expectTransaction().Run(func(mock.Arguments) { time.Sleep(grants.RegistrationCompletionLifetime + time.Nanosecond) })
		_, err := f.uc.Complete(t.Context(), f.token, domain.CompetitorRegistrationRequest{})
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		f.tx.AssertNotCalled(t, "Commit")
	})
}

func TestRegistrationCompletionRejectsFullCompetition(t *testing.T) {
	f := newRegistrationFixture(t)
	f.expectTransaction()
	f.competition.RegisteredCompetitors = 500
	f.repo.On("GetCompetition", mock.Anything, f.tx, f.competition.ID).Return(f.competition, nil)
	_, err := f.uc.Complete(
		t.Context(),
		f.token,
		domain.CompetitorRegistrationRequest{
			Name:       "Alice",
			CategoryID: 2,
		},
	)
	assert.ErrorIs(t, err, domain.ErrCompetitionFull)
	f.repo.AssertNotCalled(t, "StoreCompetitor", mock.Anything, mock.Anything, mock.Anything)
	f.tx.AssertNotCalled(t, "Commit")
}

func TestRegistrationCompletionRollsBackWhenExpiryPassesDuringCreation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newRegistrationFixture(t)
		f.expectTransaction()
		f.repo.On("GetCompetition", mock.Anything, f.tx, f.competition.ID).Return(f.competition, nil)
		category := domain.Category{
			ID:            2,
			CompetitionID: f.competition.ID,
			TimeEnd:       time.Now().Add(time.Hour),
		}
		f.repo.On("GetCategory", mock.Anything, f.tx, category.ID).Return(category, nil)
		stored := domain.Competitor{ID: 123, CompetitionID: f.competition.ID}
		f.repo.On("StoreCompetitor", mock.Anything, f.tx, mock.Anything).Return(stored, nil)
		f.roles.On(
			"Assign",
			mock.Anything,
			f.tx,
			f.session.IdentityID,
			domain.CompetitorRole,
			stored,
		).Return(nil).Run(func(mock.Arguments) { time.Sleep(grants.RegistrationCompletionLifetime + time.Nanosecond) })
		_, err := f.uc.Complete(
			t.Context(),
			f.token,
			domain.CompetitorRegistrationRequest{
				Name:       "Alice",
				CategoryID: category.ID,
			},
		)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		f.tx.AssertNotCalled(t, "Commit")
		f.tx.AssertCalled(t, "Rollback")
	})
}
