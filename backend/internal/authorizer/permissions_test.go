package authorizer_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/climblive/platform/backend/internal/authorizer"
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func authorizeRequest(auth *authorizer.Authorizer, header string, permission domain.Permission, scope domain.Scope) error {
	var result error
	handler := auth.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		result = auth.Authorize(r.Context(), permission, scope)
	}))
	request := httptest.NewRequest(http.MethodPost, "/", nil)
	request.Header.Set("Authorization", header)
	handler.ServeHTTP(httptest.NewRecorder(), request)
	return result
}

func TestAuthorizeOrganizerUsesLoadedScope(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	problem := domain.Problem{ID: 1, CompetitionID: testutils.RandomCompetitionID(), Ownership: domain.OwnershipData{OrganizerID: 2}}
	decoder.On("Decode", "valid").Return(authorizer.Claims{Username: "organizer"}, nil)
	repo.On("GetUserByUsername", mock.Anything, nil, "organizer").Return(domain.User{Organizers: []domain.Organizer{{ID: 2}}}, nil).Once()
	auth := authorizer.NewAuthorizer(repo, decoder)

	assert.NoError(t, authorizeRequest(auth, "Bearer valid", domain.ManageCompetition, domain.ProblemScope(problem)))
	repo.AssertExpectations(t)
}

func TestAuthorizeCrossOrganizerDenied(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	competition := domain.Competition{ID: testutils.RandomCompetitionID(), Ownership: domain.OwnershipData{OrganizerID: 2}}
	decoder.On("Decode", "valid").Return(authorizer.Claims{Username: "organizer"}, nil)
	repo.On("GetUserByUsername", mock.Anything, nil, "organizer").Return(domain.User{Organizers: []domain.Organizer{{ID: 1}}}, nil)
	auth := authorizer.NewAuthorizer(repo, decoder)

	assert.ErrorIs(t, authorizeRequest(auth, "Bearer valid", domain.ManageCompetition, domain.CompetitionScope(competition)), domain.ErrNoOwnership)
	repo.AssertExpectations(t)
}

func TestAuthorizeCompetitorScorecard(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	competitor := domain.Competitor{ID: 1, CompetitionID: testutils.RandomCompetitionID(), Ownership: domain.OwnershipData{OrganizerID: 2}}
	repo.On("GetCompetitorByCode", mock.Anything, nil, "ABCD1234").Return(competitor, nil)
	auth := authorizer.NewAuthorizer(repo, decoder)

	assert.NoError(t, authorizeRequest(auth, "Regcode ABCD1234", domain.ManageScorecard, domain.CompetitorScope(competitor)))
	assert.ErrorIs(t, authorizeRequest(auth, "Regcode ABCD1234", domain.ManageCompetition, domain.CompetitorScope(competitor)), domain.ErrInsufficientRole)
	repo.AssertExpectations(t)
}

func TestAuthorizeCrossCompetitionScorecardDenied(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	target := domain.Competitor{ID: 2, CompetitionID: testutils.RandomCompetitionID(), Ownership: domain.OwnershipData{OrganizerID: 2}}
	caller := domain.Competitor{ID: 1, CompetitionID: testutils.RandomCompetitionID()}
	repo.On("GetCompetitorByCode", mock.Anything, nil, "ABCD1234").Return(caller, nil)
	auth := authorizer.NewAuthorizer(repo, decoder)

	assert.ErrorIs(t, authorizeRequest(auth, "Regcode ABCD1234", domain.ManageScorecard, domain.CompetitorScope(target)), domain.ErrNoOwnership)
	repo.AssertExpectations(t)
}

func TestAuthorizeUnknownPermissionAndIncompatibleScopeDenied(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	auth := authorizer.NewAuthorizer(repo, decoder)
	assert.ErrorIs(t, auth.Authorize(t.Context(), domain.Permission("unknown"), domain.PlatformScope()), domain.ErrNotAuthorized)
	assert.ErrorIs(t, auth.Authorize(t.Context(), domain.ManagePlatform, domain.OrganizerScope(domain.Organizer{ID: 1})), domain.ErrNotAuthorized)
	assert.ErrorIs(t, auth.Authorize(t.Context(), domain.GrantRegistration, domain.OrganizerScope(domain.Organizer{ID: 1})), domain.ErrNotAuthorized)
	assert.ErrorIs(t, auth.Authorize(t.Context(), domain.ManageScorecard, domain.Scope{}), domain.ErrNotAuthorized)
	repo.AssertNotCalled(t, "GetUserByUsername", mock.Anything, mock.Anything, mock.Anything)
}

func TestAuthorizeMissingCredentials(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	auth := authorizer.NewAuthorizer(repo, decoder)
	assert.ErrorIs(t, authorizeRequest(auth, "", domain.ManagePlatform, domain.PlatformScope()), domain.ErrNotAuthenticated)
	repo.AssertNotCalled(t, "GetUserByUsername", mock.Anything, mock.Anything, mock.Anything)
}

func TestAuthorizeAdminCannotBypassInvalidScope(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	decoder.On("Decode", "valid").Return(authorizer.Claims{Username: "admin"}, nil)
	repo.On("GetUserByUsername", mock.Anything, nil, "admin").Return(domain.User{Admin: true}, nil)
	auth := authorizer.NewAuthorizer(repo, decoder)
	assert.NoError(t, authorizeRequest(auth, "Bearer valid", domain.ManagePlatform, domain.PlatformScope()))
	assert.ErrorIs(t, authorizeRequest(auth, "Bearer valid", domain.ManagePlatform, domain.OrganizerScope(domain.Organizer{ID: 1})), domain.ErrNotAuthorized)
	assert.ErrorIs(t, authorizeRequest(auth, "Bearer valid", domain.ManageCompetition, domain.CompetitionScope(domain.Competition{})), domain.ErrNotAuthorized)
}
