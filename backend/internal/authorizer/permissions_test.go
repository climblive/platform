package authorizer_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/authorizer"
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/climblive/platform/backend/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func authorizeRequest(auth *authorizer.Authorizer, header string, permission domain.Permission, resource domain.Resource) error {
	var result error
	handler := auth.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		result = auth.Authorize(r.Context(), permission, resource)
	}))
	request := httptest.NewRequest(http.MethodPost, "/", nil)
	if header == "session" {
		request.AddCookie(&http.Cookie{Name: sessions.CookieName, Value: "secret"})
	} else {
		request.Header.Set("Authorization", header)
	}
	handler.ServeHTTP(httptest.NewRecorder(), request)
	return result
}

func TestAuthorizeOrganizerUsesLoadedScope(t *testing.T) {
	repo := new(repositoryMock)
	resolver := new(sessionResolverMock)
	problem := domain.Problem{
		ID:            1,
		CompetitionID: testutils.RandomCompetitionID(),
		Ownership:     domain.OwnershipData{OrganizerID: 2},
	}
	identity := sessionCredentials(repo, resolver)
	repo.On("HasIdentityAdmin", mock.Anything, nil, identity.ID).Return(false, nil).Once()
	repo.On(
		"HasIdentityOrganizer",
		mock.Anything,
		nil,
		identity.ID,
		domain.OrganizerID(2),
	).Return(
		true,
		nil,
	).Once()
	auth := authorizer.NewAuthorizer(repo, resolver)

	assert.NoError(
		t,
		authorizeRequest(
			auth,
			"session",
			domain.ManageCompetition,
			problem,
		),
	)
	repo.AssertExpectations(t)
}

func TestAuthorizeCrossOrganizerDenied(t *testing.T) {
	repo := new(repositoryMock)
	resolver := new(sessionResolverMock)
	competition := domain.Competition{
		ID:        testutils.RandomCompetitionID(),
		Ownership: domain.OwnershipData{OrganizerID: 2},
	}
	identity := sessionCredentials(repo, resolver)
	repo.On("HasIdentityAdmin", mock.Anything, nil, identity.ID).Return(false, nil)
	repo.On(
		"HasIdentityOrganizer",
		mock.Anything,
		nil,
		identity.ID,
		domain.OrganizerID(2),
	).Return(
		false,
		nil,
	)
	auth := authorizer.NewAuthorizer(repo, resolver)

	assert.ErrorIs(
		t,
		authorizeRequest(
			auth,
			"session",
			domain.ManageCompetition,
			competition,
		),
		domain.ErrNoOwnership,
	)
	repo.AssertExpectations(t)
}

func TestAuthorizeCompetitorScorecard(t *testing.T) {
	repo := new(repositoryMock)
	resolver := new(sessionResolverMock)
	competitor := domain.Competitor{
		ID:            1,
		CompetitionID: testutils.RandomCompetitionID(),
		Ownership:     domain.OwnershipData{OrganizerID: 2},
	}
	identity := domain.Identity{ID: uuid.NewV4()}
	resolver.On(
		"Resolve",
		mock.Anything,
		"secret",
	).Return(
		domain.Session{ID: uuid.NewV4()},
		identity,
		false,
		nil,
	)
	repo.On("HasIdentityCompetitor", mock.Anything, nil, identity.ID, competitor.ID).Return(true, nil)
	auth := authorizer.NewAuthorizer(repo, resolver)

	assert.NoError(
		t,
		authorizeRequest(
			auth,
			"session",
			domain.ManageScorecard,
			competitor,
		),
	)
	assert.ErrorIs(
		t,
		authorizeRequest(
			auth,
			"session",
			domain.ManageCompetition,
			competitor,
		),
		domain.ErrInsufficientRole,
	)
	repo.AssertExpectations(t)
}

func TestAuthorizeCrossCompetitionScorecardDenied(t *testing.T) {
	repo := new(repositoryMock)
	resolver := new(sessionResolverMock)
	target := domain.Competitor{
		ID:            2,
		CompetitionID: testutils.RandomCompetitionID(),
		Ownership:     domain.OwnershipData{OrganizerID: 2},
	}
	identity := domain.Identity{ID: uuid.NewV4()}
	resolver.On(
		"Resolve",
		mock.Anything,
		"secret",
	).Return(
		domain.Session{ID: uuid.NewV4()},
		identity,
		false,
		nil,
	)
	repo.On("HasIdentityCompetitor", mock.Anything, nil, identity.ID, target.ID).Return(false, nil)
	auth := authorizer.NewAuthorizer(repo, resolver)

	assert.ErrorIs(
		t,
		authorizeRequest(
			auth,
			"session",
			domain.ManageScorecard,
			target,
		),
		domain.ErrNoOwnership,
	)
	repo.AssertExpectations(t)
}

func TestNamedCompetitorDoesNotNeedOrganizerRole(t *testing.T) {
	repo, resolver := new(repositoryMock), new(sessionResolverMock)
	identity := sessionCredentials(repo, resolver)
	competitor := domain.Competitor{
		ID:            1,
		CompetitionID: testutils.RandomCompetitionID(),
		Ownership:     domain.OwnershipData{OrganizerID: 2},
	}
	repo.On("HasIdentityAdmin", mock.Anything, nil, identity.ID).Return(false, nil)
	repo.On(
		"HasIdentityOrganizer",
		mock.Anything,
		nil,
		identity.ID,
		domain.OrganizerID(2),
	).Return(
		false,
		nil,
	)
	repo.On("HasIdentityCompetitor", mock.Anything, nil, identity.ID, competitor.ID).Return(true, nil)
	auth := authorizer.NewAuthorizer(repo, resolver)
	assert.NoError(
		t,
		authorizeRequest(
			auth,
			"session",
			domain.ManageScorecard,
			competitor,
		),
	)
	repo.AssertExpectations(t)
}

func TestAuthorizeUnknownPermissionAndIncompatibleScopeDenied(t *testing.T) {
	repo := new(repositoryMock)
	resolver := new(sessionResolverMock)
	auth := authorizer.NewAuthorizer(repo, resolver)
	assert.ErrorIs(
		t,
		auth.Authorize(
			t.Context(),
			domain.Permission("unknown"), domain.PlatformResource{},
		),
		domain.ErrNotAuthorized,
	)
	assert.ErrorIs(
		t,
		auth.Authorize(
			t.Context(),
			domain.ManagePlatform,
			domain.Organizer{ID: 1},
		),
		domain.ErrNotAuthorized,
	)
	assert.ErrorIs(
		t,
		auth.Authorize(
			t.Context(),
			domain.GrantRegistration,
			domain.Organizer{ID: 1},
		),
		domain.ErrNotAuthorized,
	)
	assert.ErrorIs(
		t,
		auth.Authorize(
			t.Context(),
			domain.ManageScorecard,
			nil,
		),
		domain.ErrNotAuthorized,
	)
	resolver.AssertNotCalled(t, "Resolve", mock.Anything, mock.Anything)
}

func TestAuthorizeMissingCredentials(t *testing.T) {
	repo := new(repositoryMock)
	resolver := new(sessionResolverMock)
	auth := authorizer.NewAuthorizer(repo, resolver)
	assert.ErrorIs(
		t,
		authorizeRequest(
			auth,
			"",
			domain.ManagePlatform, domain.PlatformResource{},
		),
		domain.ErrNotAuthenticated,
	)
	resolver.AssertNotCalled(t, "Resolve", mock.Anything, mock.Anything)
}

func TestAnonymousRegistrationGranterAndCompetitorPermissionsFormUnion(t *testing.T) {
	repo, resolver := new(repositoryMock), new(sessionResolverMock)
	identity := domain.Identity{ID: uuid.NewV4()}
	competition := domain.Competition{
		ID:        uuid.NewV4(),
		Ownership: domain.OwnershipData{OrganizerID: 1},
		TimeEnd:   time.Now().Add(time.Hour),
	}
	competitor := domain.Competitor{
		ID:            1,
		CompetitionID: competition.ID,
		Ownership:     competition.Ownership,
	}
	resolver.On(
		"Resolve",
		mock.Anything,
		"secret",
	).Return(
		domain.Session{ID: uuid.NewV4()},
		identity,
		false,
		nil,
	)
	repo.On("HasIdentityCompetitor", mock.Anything, nil, identity.ID, competitor.ID).Return(true, nil)
	repo.On(
		"HasIdentityRegistrationGranter",
		mock.Anything,
		nil,
		identity.ID,
		competition.ID,
	).Return(
		true,
		nil,
	)
	other := competition
	other.ID = uuid.NewV4()
	repo.On(
		"HasIdentityRegistrationGranter",
		mock.Anything,
		nil,
		identity.ID,
		other.ID,
	).Return(
		false,
		nil,
	)
	auth := authorizer.NewAuthorizer(repo, resolver)
	assert.NoError(
		t,
		authorizeRequest(
			auth,
			"session",
			domain.ManageScorecard,
			competitor,
		),
	)
	assert.NoError(
		t,
		authorizeRequest(
			auth,
			"session",
			domain.GrantRegistration,
			competition,
		),
	)
	assert.Error(
		t,
		authorizeRequest(
			auth,
			"session",
			domain.GrantRegistration,
			other,
		),
	)
	assert.Error(
		t,
		authorizeRequest(
			auth,
			"session",
			domain.ManageCompetition,
			competition,
		),
	)
	assert.Error(
		t,
		authorizeRequest(
			auth,
			"session",
			domain.ManageOrganizer,
			domain.Organizer{ID: 1},
		),
	)
	assert.Error(t, authorizeRequest(auth, "session", domain.ManagePlatform, domain.PlatformResource{}))
	repo.AssertNotCalled(
		t,
		"HasIdentityOrganizer",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
}

func TestAuthorizeAdminCannotBypassInvalidScope(t *testing.T) {
	repo := new(repositoryMock)
	resolver := new(sessionResolverMock)
	identity := sessionCredentials(repo, resolver)
	repo.On("HasIdentityAdmin", mock.Anything, nil, identity.ID).Return(true, nil)
	auth := authorizer.NewAuthorizer(repo, resolver)
	assert.NoError(t, authorizeRequest(auth, "session", domain.ManagePlatform, domain.PlatformResource{}))
	assert.ErrorIs(
		t,
		authorizeRequest(
			auth,
			"session",
			domain.ManagePlatform,
			domain.Organizer{ID: 1},
		),
		domain.ErrNotAuthorized,
	)
	assert.ErrorIs(
		t,
		authorizeRequest(
			auth,
			"session",
			domain.ManageCompetition,
			domain.Competition{},
		),
		domain.ErrNotAuthorized,
	)
}
