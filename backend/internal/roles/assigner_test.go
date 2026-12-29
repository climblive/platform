package roles_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/roles"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type repositoryMock struct{ mock.Mock }

func (m *repositoryMock) GetCompetition(ctx context.Context, tx domain.Transaction, id domain.CompetitionID) (domain.Competition, error) {
	args := m.Called(ctx, tx, id)
	return args.Get(0).(domain.Competition), args.Error(1)
}

func (m *repositoryMock) AssignIdentityRegistrationGranter(ctx context.Context, tx domain.Transaction, association domain.IdentityRegistrationGranter) error {
	return m.Called(ctx, tx, association).Error(0)
}

func (m *repositoryMock) GetIdentity(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (domain.Identity, error) {
	args := m.Called(ctx, tx, id)
	return args.Get(0).(domain.Identity), args.Error(1)
}
func (m *repositoryMock) GetCompetitor(ctx context.Context, tx domain.Transaction, id domain.CompetitorID) (domain.Competitor, error) {
	args := m.Called(ctx, tx, id)
	return args.Get(0).(domain.Competitor), args.Error(1)
}
func (m *repositoryMock) GetOrganizer(ctx context.Context, tx domain.Transaction, id domain.OrganizerID) (domain.Organizer, error) {
	args := m.Called(ctx, tx, id)
	return args.Get(0).(domain.Organizer), args.Error(1)
}
func (m *repositoryMock) AssignIdentityCompetitor(ctx context.Context, tx domain.Transaction, id domain.IdentityID, competitionID domain.CompetitionID, competitorID domain.CompetitorID) error {
	return m.Called(ctx, tx, id, competitionID, competitorID).Error(0)
}
func (m *repositoryMock) AssignIdentityOrganizer(ctx context.Context, tx domain.Transaction, identity domain.Identity, id domain.OrganizerID) error {
	return m.Called(ctx, tx, identity, id).Error(0)
}
func (m *repositoryMock) AssignIdentityAdmin(ctx context.Context, tx domain.Transaction, identity domain.Identity) error {
	return m.Called(ctx, tx, identity).Error(0)
}

type transactionMock struct{ mock.Mock }

func (m *transactionMock) Commit() error { return m.Called().Error(0) }
func (m *transactionMock) Rollback()     { m.Called() }

func TestAssignAnonymousCompetitorUsesStoredScope(t *testing.T) {
	repo := new(repositoryMock)
	tx := new(transactionMock)
	identity := domain.Identity{ID: uuid.NewV4()}
	competitor := domain.Competitor{ID: 1, CompetitionID: uuid.NewV4()}
	repo.On("GetIdentity", mock.Anything, tx, identity.ID).Return(identity, nil)
	repo.On("GetCompetitor", mock.Anything, tx, competitor.ID).Return(competitor, nil)
	repo.On(
		"AssignIdentityCompetitor",
		mock.Anything,
		tx,
		identity.ID,
		competitor.CompetitionID,
		competitor.ID,
	).Return(nil)
	assigner := roles.Assigner{Repo: repo}
	assert.NoError(
		t,
		assigner.Assign(
			t.Context(),
			tx,
			identity.ID,
			domain.CompetitorRole,
			domain.Competitor{
				ID:            1,
				CompetitionID: uuid.NewV4(),
			},
		),
	)
	repo.AssertExpectations(t)
}

func TestAssignAnonymousRegistrationGranterUsesStoredCompetitionLifecycle(t *testing.T) {
	repo, tx := new(repositoryMock), new(transactionMock)
	identity := domain.Identity{ID: uuid.NewV4()}
	competition := domain.Competition{
		ID:          uuid.NewV4(),
		TimeEnd:     time.Now().Add(time.Hour),
		GracePeriod: time.Minute,
	}
	repo.On("GetIdentity", mock.Anything, tx, identity.ID).Return(identity, nil)
	repo.On("GetCompetition", mock.Anything, tx, competition.ID).Return(competition, nil)
	repo.On("AssignIdentityRegistrationGranter", mock.Anything, tx, mock.MatchedBy(func(a domain.IdentityRegistrationGranter) bool {
		return a.IdentityID == identity.ID && a.CompetitionID == competition.ID &&
			a.ExpiresAt.Equal(competition.TimeEnd.Add(time.Minute)) &&
			a.RevokedAt.IsZero()
	})).Return(nil).Once()
	assigner := roles.Assigner{Repo: repo}
	assert.NoError(
		t,
		assigner.Assign(
			t.Context(),
			tx,
			identity.ID,
			domain.RegistrationGranterRole,
			domain.Competition{
				ID:      competition.ID,
				TimeEnd: time.Now().Add(365 * 24 * time.Hour),
			},
		),
	)
	repo.AssertExpectations(t)
}

func TestRegistrationGranterCannotUseOrganizerScope(t *testing.T) {
	repo, tx := new(repositoryMock), new(transactionMock)
	identity := domain.Identity{ID: uuid.NewV4()}
	repo.On("GetIdentity", mock.Anything, tx, identity.ID).Return(identity, nil)
	assigner := roles.Assigner{Repo: repo}
	assert.ErrorIs(
		t,
		assigner.Assign(
			t.Context(),
			tx,
			identity.ID,
			domain.RegistrationGranterRole,
			domain.Organizer{ID: 1},
		),
		domain.ErrNotAllowed,
	)
	repo.AssertNotCalled(
		t,
		"AssignIdentityRegistrationGranter",
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
}

func TestAssignAnonymousOrganizerDenied(t *testing.T) {
	repo := new(repositoryMock)
	tx := new(transactionMock)
	identity := domain.Identity{ID: uuid.NewV4()}
	repo.On("GetIdentity", mock.Anything, tx, identity.ID).Return(identity, nil)
	assigner := roles.Assigner{Repo: repo}
	assert.ErrorIs(
		t,
		assigner.Assign(
			t.Context(),
			tx,
			identity.ID,
			domain.OrganizerRole,
			domain.OrganizerResource(1),
		),
		domain.ErrNotAllowed,
	)
	repo.AssertNotCalled(
		t,
		"AssignIdentityOrganizer",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
}

func TestAssignAnonymousAdminDenied(t *testing.T) {
	repo := new(repositoryMock)
	tx := new(transactionMock)
	identity := domain.Identity{ID: uuid.NewV4()}
	repo.On("GetIdentity", mock.Anything, tx, identity.ID).Return(identity, nil)
	assigner := roles.Assigner{Repo: repo}
	assert.ErrorIs(
		t,
		assigner.Assign(
			t.Context(),
			tx,
			identity.ID,
			domain.AdminRole,
			domain.PlatformResource{},
		),
		domain.ErrNotAllowed,
	)
}

func TestAssignVerifiedOrganizer(t *testing.T) {
	repo := new(repositoryMock)
	tx := new(transactionMock)
	identity := domain.Identity{ID: uuid.NewV4(), Email: "Alice@example.com"}
	organizer := domain.Organizer{ID: 1}
	repo.On("GetIdentity", mock.Anything, tx, identity.ID).Return(identity, nil)
	repo.On("GetOrganizer", mock.Anything, tx, organizer.ID).Return(organizer, nil)
	repo.On("AssignIdentityOrganizer", mock.Anything, tx, identity, organizer.ID).Return(nil)
	assigner := roles.Assigner{Repo: repo}
	assert.NoError(t, assigner.Assign(t.Context(), tx, identity.ID, domain.OrganizerRole, organizer))
	repo.AssertExpectations(t)
}

func TestAssignRejectsUnknownRole(t *testing.T) {
	repo := new(repositoryMock)
	tx := new(transactionMock)
	identity := domain.Identity{ID: uuid.NewV4(), Email: "Alice@example.com"}
	repo.On("GetIdentity", mock.Anything, tx, identity.ID).Return(identity, nil)
	assigner := roles.Assigner{Repo: repo}
	assert.ErrorIs(
		t,
		assigner.Assign(
			t.Context(),
			tx,
			identity.ID,
			domain.Role("unknown"),
			domain.PlatformResource{},
		),
		domain.ErrNotAllowed,
	)
}

func TestAssignRejectsIncompatibleScope(t *testing.T) {
	repo := new(repositoryMock)
	tx := new(transactionMock)
	identity := domain.Identity{ID: uuid.NewV4(), Email: "Alice@example.com"}
	repo.On("GetIdentity", mock.Anything, tx, identity.ID).Return(identity, nil)
	assigner := roles.Assigner{Repo: repo}
	assert.ErrorIs(
		t,
		assigner.Assign(
			t.Context(),
			tx,
			identity.ID,
			domain.OrganizerRole,
			domain.CompetitorResource(1),
		),
		domain.ErrNotAllowed,
	)
}

func TestAssignPreservesCompetitionAssociationConflict(t *testing.T) {
	repo := new(repositoryMock)
	tx := new(transactionMock)
	identity := domain.Identity{ID: uuid.NewV4()}
	competitor := domain.Competitor{ID: 1, CompetitionID: uuid.NewV4()}
	repo.On("GetIdentity", mock.Anything, tx, identity.ID).Return(identity, nil)
	repo.On("GetCompetitor", mock.Anything, tx, competitor.ID).Return(competitor, nil)
	repo.On(
		"AssignIdentityCompetitor",
		mock.Anything,
		tx,
		identity.ID,
		competitor.CompetitionID,
		competitor.ID,
	).Return(domain.ErrAlreadyRegistered)
	assigner := roles.Assigner{Repo: repo}
	assert.ErrorIs(
		t,
		assigner.Assign(
			t.Context(),
			tx,
			identity.ID,
			domain.CompetitorRole,
			competitor,
		),
		domain.ErrAlreadyRegistered,
	)
}
