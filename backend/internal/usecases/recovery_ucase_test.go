package usecases_test

import (
	"context"
	"encoding/base64"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/grantjwt"
	"github.com/climblive/platform/backend/internal/grants"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type recoveryRepositoryMock struct{ repositoryMock }

func (m *recoveryRepositoryMock) GetSessionByID(ctx context.Context, tx domain.Transaction, id domain.SessionID) (domain.Session, error) {
	args := m.Called(ctx, tx, id)
	return args.Get(0).(domain.Session), args.Error(1)
}
func (m *recoveryRepositoryMock) GetCompetitorAssociations(ctx context.Context, tx domain.Transaction, id domain.CompetitorID) ([]domain.CompetitorAssociation, error) {
	args := m.Called(ctx, tx, id)
	return args.Get(0).([]domain.CompetitorAssociation), args.Error(1)
}
func (m *recoveryRepositoryMock) RevokeCompetitorAssociation(ctx context.Context, tx domain.Transaction, id domain.CompetitorID, identityID domain.IdentityID) error {
	return m.Called(ctx, tx, id, identityID).Error(0)
}

type recoverySessionsMock struct{ mock.Mock }

func (m *recoverySessionsMock) Anonymous(ctx context.Context, previous string) (domain.Session, domain.Identity, string, error) {
	args := m.Called(ctx, previous)
	return args.Get(0).(domain.Session), args.Get(1).(domain.Identity), args.String(2), args.Error(3)
}

func recoveryGrants(t *testing.T) *grants.Service {
	t.Helper()
	codec, err := grantjwt.New(
		"https://climblive.app",
		base64.StdEncoding.EncodeToString(make(
			[]byte,
			32,
		)),
	)
	require.NoError(t, err)
	return &grants.Service{Codec: codec}
}

func TestRecoveryIssuanceUsesTrustedScope(t *testing.T) {
	repo, auth := new(recoveryRepositoryMock), new(authorizerMock)
	competitor := domain.Competitor{
		ID:            123,
		CompetitionID: uuid.NewV4(),
		Ownership:     domain.OwnershipData{OrganizerID: 4},
	}
	issuer := domain.Identity{ID: uuid.NewV4(), Email: "organizer@example.invalid"}
	repo.On("GetCompetitor", mock.Anything, nil, competitor.ID).Return(competitor, nil)
	auth.On(
		"Authorize",
		mock.Anything,
		domain.ManageCompetition,
		competitor,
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
	uc := usecases.RecoveryUseCase{Repo: repo, Authorizer: auth, Grants: service}
	token, err := uc.Issue(t.Context(), competitor.ID)
	require.NoError(t, err)
	grant, err := service.ReadRole(token.Token)
	require.NoError(t, err)
	assert.Equal(t, competitor.ID, grant.ResourceID)
	auth.AssertExpectations(t)
}

func TestRecoveryIssuanceDeniesOtherOrganizerOrCompetitor(t *testing.T) {
	repo, auth := new(recoveryRepositoryMock), new(authorizerMock)
	competitor := domain.Competitor{
		ID:            123,
		CompetitionID: uuid.NewV4(),
		Ownership:     domain.OwnershipData{OrganizerID: 4},
	}
	repo.On("GetCompetitor", mock.Anything, nil, competitor.ID).Return(competitor, nil)
	auth.On(
		"Authorize",
		mock.Anything,
		domain.ManageCompetition,
		competitor,
	).Return(domain.ErrNotAuthorized)
	uc := usecases.RecoveryUseCase{Repo: repo, Authorizer: auth}
	_, err := uc.Issue(t.Context(), competitor.ID)
	assert.ErrorIs(t, err, domain.ErrNotAuthorized)
	auth.AssertNotCalled(t, "GetAuthentication", mock.Anything)
}

func exchangeRecovery(t *testing.T, named bool) {
	t.Helper()
	repo, sessions := new(recoveryRepositoryMock), new(recoverySessionsMock)
	service := recoveryGrants(t)
	competitor := domain.Competitor{ID: 123, CompetitionID: uuid.NewV4(), Name: "Alice"}
	competition := domain.Competition{ID: competitor.CompetitionID, Name: "Competition"}
	identity := domain.Identity{ID: uuid.NewV4()}
	previous := ""
	if named {
		identity.Email, previous = "recipient@example.invalid", "existing cookie"
	}
	session := domain.Session{ID: uuid.NewV4(), IdentityID: identity.ID}
	original, err := service.IssueRole(competitor.ID)
	require.NoError(t, err)
	repo.On("GetCompetitor", mock.Anything, nil, competitor.ID).Return(competitor, nil)
	repo.On("GetCompetition", mock.Anything, nil, competition.ID).Return(competition, nil)
	sessions.On(
		"Anonymous",
		mock.Anything,
		previous,
	).Return(
		session,
		identity,
		"resolved cookie",
		nil,
	).Once()
	uc := usecases.RecoveryUseCase{Repo: repo, Sessions: sessions, Grants: service}
	confirmation, actualSession, secret, err := uc.Exchange(t.Context(), original.Token, previous)
	require.NoError(t, err)
	assert.Equal(t, session, actualSession)
	assert.Equal(t, "resolved cookie", secret)
	assert.Equal(t, identity, confirmation.Identity)
	assert.Equal(t, competitor.Name, confirmation.CompetitorName)
	assert.Equal(t, competition.Name, confirmation.CompetitionName)
	completion, err := service.ReadCompletion(confirmation.Completion.Token)
	require.NoError(t, err)
	assert.Equal(t, session.ID, completion.SessionID)
	repo.AssertNotCalled(t, "Begin")
	sessions.AssertExpectations(t)
}

func TestRecoveryExchangeCreatesAnonymousSessionWithoutAssigningAccess(t *testing.T) {
	exchangeRecovery(t, false)
}
func TestRecoveryExchangeReusesNamedAccountWithoutIssuerPermissionLookup(t *testing.T) {
	exchangeRecovery(t, true)
}

func TestRecoveryInvalidExchangeDoesNotCreateSession(t *testing.T) {
	sessions := new(recoverySessionsMock)
	uc := usecases.RecoveryUseCase{Sessions: sessions, Grants: recoveryGrants(t)}
	_, _, _, err := uc.Exchange(t.Context(), "not a grant", "")
	assert.ErrorIs(t, err, domain.ErrInvalidGrant)
	sessions.AssertNotCalled(t, "Anonymous", mock.Anything, mock.Anything)
}

type recoveryFixture struct {
	uc         usecases.RecoveryUseCase
	repo       *recoveryRepositoryMock
	auth       *authorizerMock
	roles      *roleAssignerMock
	events     *eventBrokerMock
	tx         *transactionMock
	session    domain.Session
	competitor domain.Competitor
	token      string
}

func newRecoveryFixture(t *testing.T) *recoveryFixture {
	t.Helper()
	repo, auth, roles, tx := new(recoveryRepositoryMock), new(authorizerMock), new(roleAssignerMock), new(transactionMock)
	events := new(eventBrokerMock)
	identity := domain.Identity{ID: uuid.NewV4()}
	session := domain.Session{
		ID:         uuid.NewV4(),
		IdentityID: identity.ID,
		ExpiresAt:  time.Now().Add(time.Hour),
	}
	competitor := domain.Competitor{ID: 123, CompetitionID: uuid.NewV4(), Name: "Alice"}
	service := recoveryGrants(t)
	original, err := service.IssueRole(competitor.ID)
	require.NoError(t, err)
	grant, err := service.ReadRole(original.Token)
	require.NoError(t, err)
	completion, err := service.ExchangeRole(grant, session.ID)
	require.NoError(t, err)
	return &recoveryFixture{
		uc: usecases.RecoveryUseCase{
			Repo:        repo,
			Authorizer:  auth,
			Roles:       roles,
			Grants:      service,
			EventBroker: events,
		},
		repo:       repo,
		auth:       auth,
		roles:      roles,
		events:     events,
		tx:         tx,
		session:    session,
		competitor: competitor,
		token:      completion.Token,
	}
}

func (f *recoveryFixture) expectTransaction() *mock.Call {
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
	f.repo.On("GetCompetitor", mock.Anything, nil, f.competitor.ID).Return(f.competitor, nil)
	f.repo.On("Begin").Return(f.tx, nil)
	locked := f.repo.On("LockCompetition", mock.Anything, f.tx, f.competitor.CompetitionID).Return(nil)
	f.repo.On(
		"GetCompetitor",
		mock.Anything,
		f.tx,
		f.competitor.ID,
	).Return(
		f.competitor,
		nil,
	).NotBefore(locked)
	f.repo.On("GetSessionByID", mock.Anything, f.tx, f.session.ID).Return(f.session, nil)
	f.tx.On("Rollback").Return()
	return locked
}

func TestRecoveryCompletionAssignsExistingCompetitorOnlyAfterConfirmation(t *testing.T) {
	f := newRecoveryFixture(t)
	_, err := f.uc.Complete(t.Context(), f.token, false)
	assert.ErrorIs(t, err, domain.ErrInvalidData)
	f.repo.AssertNotCalled(t, "Begin")
	f.expectTransaction()
	assigned := f.roles.On(
		"Assign",
		mock.Anything,
		f.tx,
		f.session.IdentityID,
		domain.CompetitorRole,
		f.competitor,
	).Return(nil).Once()
	committed := f.tx.On("Commit").Return(nil).NotBefore(assigned)
	f.events.On("Dispatch", f.competitor.CompetitionID, domain.CompetitorAccessUpdatedEvent{CompetitorID: f.competitor.ID, Granted: true}).Return().NotBefore(committed).Once()
	actual, err := f.uc.Complete(t.Context(), f.token, true)
	require.NoError(t, err)
	assert.Equal(t, f.competitor, actual)
	f.auth.AssertNotCalled(t, "Authorize", mock.Anything, mock.Anything, mock.Anything)
	f.repo.AssertNotCalled(t, "StoreCompetitor", mock.Anything, mock.Anything, mock.Anything)
	f.roles.AssertExpectations(t)
	f.tx.AssertExpectations(t)
	f.events.AssertExpectations(t)
}

func TestRecoveryCompletionRejectsCopiedTokenOrAccountSwitch(t *testing.T) {
	f := newRecoveryFixture(t)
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
	_, err := f.uc.Complete(t.Context(), f.token, true)
	assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
	f.repo.AssertNotCalled(t, "Begin")
}

func TestRecoveryCompletionRejectsSessionRevokedAfterAuthentication(t *testing.T) {
	f := newRecoveryFixture(t)
	f.session.RevokedAt = time.Now()
	f.expectTransaction()
	_, err := f.uc.Complete(t.Context(), f.token, true)
	assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
	f.tx.AssertNotCalled(t, "Commit")
	f.roles.AssertNotCalled(
		t,
		"Assign",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
}

func TestRecoveryCompletionRejectsExpiredSession(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newRecoveryFixture(t)
		f.session.ExpiresAt = time.Now()
		time.Sleep(time.Nanosecond)
		f.expectTransaction()
		_, err := f.uc.Complete(t.Context(), f.token, true)
		assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
		f.tx.AssertNotCalled(t, "Commit")
	})
}

func TestRecoveryCompletionRejectsExpiryWhileWaitingForCompetitionLock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newRecoveryFixture(t)
		f.expectTransaction().Run(func(mock.Arguments) { time.Sleep(grants.RoleCompletionLifetime + time.Nanosecond) })
		_, err := f.uc.Complete(t.Context(), f.token, true)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		f.tx.AssertNotCalled(t, "Commit")
		f.roles.AssertNotCalled(
			t,
			"Assign",
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		)
	})
}

func TestRecoveryCompletionRollsBackConflictingAssociation(t *testing.T) {
	f := newRecoveryFixture(t)
	f.expectTransaction()
	f.roles.On(
		"Assign",
		mock.Anything,
		f.tx,
		f.session.IdentityID,
		domain.CompetitorRole,
		f.competitor,
	).Return(domain.ErrAlreadyRegistered)
	_, err := f.uc.Complete(t.Context(), f.token, true)
	assert.ErrorIs(t, err, domain.ErrAlreadyRegistered)
	f.tx.AssertNotCalled(t, "Commit")
}

func TestRecoveryAssociationsRequireCompetitionManagement(t *testing.T) {
	f := newRecoveryFixture(t)
	f.repo.On("GetCompetitor", mock.Anything, nil, f.competitor.ID).Return(f.competitor, nil)
	f.auth.On(
		"Authorize",
		mock.Anything,
		domain.ManageCompetition,
		f.competitor,
	).Return(domain.ErrNotAuthorized)
	_, err := f.uc.ListAssociations(t.Context(), f.competitor.ID)
	assert.ErrorIs(t, err, domain.ErrNotAuthorized)
	err = f.uc.RevokeAssociation(t.Context(), f.competitor.ID, f.session.IdentityID)
	assert.ErrorIs(t, err, domain.ErrNotAuthorized)
	f.repo.AssertNotCalled(t, "Begin")
}

func TestRecoveryAssociationListAndRevocationPreserveCompetitor(t *testing.T) {
	f := newRecoveryFixture(t)
	f.repo.On("GetCompetitor", mock.Anything, nil, f.competitor.ID).Return(f.competitor, nil)
	f.auth.On(
		"Authorize",
		mock.Anything,
		domain.ManageCompetition,
		f.competitor,
	).Return(nil)
	expected := []domain.CompetitorAssociation{{IdentityID: f.session.IdentityID}}
	f.repo.On("GetCompetitorAssociations", mock.Anything, nil, f.competitor.ID).Return(expected, nil)
	actual, err := f.uc.ListAssociations(t.Context(), f.competitor.ID)
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
	f.repo.On("Begin").Return(f.tx, nil)
	f.repo.On("LockCompetition", mock.Anything, f.tx, f.competitor.CompetitionID).Return(nil)
	f.repo.On(
		"RevokeCompetitorAssociation",
		mock.Anything,
		f.tx,
		f.competitor.ID,
		f.session.IdentityID,
	).Return(nil)
	committed := f.tx.On("Commit").Return(nil)
	f.events.On("Dispatch", f.competitor.CompetitionID, domain.CompetitorAccessUpdatedEvent{CompetitorID: f.competitor.ID, Granted: false}).Return().NotBefore(committed).Once()
	f.tx.On("Rollback").Return()
	require.NoError(t, f.uc.RevokeAssociation(t.Context(), f.competitor.ID, f.session.IdentityID))
	f.repo.AssertNotCalled(t, "DeleteCompetitor", mock.Anything, mock.Anything, mock.Anything)
	f.repo.AssertExpectations(t)
	f.events.AssertExpectations(t)
}
