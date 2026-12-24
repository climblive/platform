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

func authorizeRequest(auth *authorizer.Authorizer, header string, permission domain.Permission, resource domain.Resource) error {
	var result error
	handler := auth.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		result = auth.Authorize(r.Context(), permission, resource)
	}))
	request := httptest.NewRequest(http.MethodPost, "/", nil)
	request.Header.Set("Authorization", header)
	handler.ServeHTTP(httptest.NewRecorder(), request)
	return result
}

func TestAuthorizeOrganizerUsesStoredHierarchy(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	competitionID := testutils.RandomCompetitionID()
	problem := domain.Problem{ID: 1, CompetitionID: competitionID, Ownership: domain.OwnershipData{OrganizerID: 999}}
	competition := domain.Competition{ID: competitionID, Ownership: domain.OwnershipData{OrganizerID: 2}}
	decoder.On("Decode", "valid").Return(authorizer.Claims{Username: "organizer"}, nil)
	repo.On("GetProblem", mock.Anything, nil, problem.ID).Return(problem, nil)
	repo.On("GetCompetition", mock.Anything, nil, competitionID).Return(competition, nil)
	repo.On("GetUserByUsername", mock.Anything, nil, "organizer").Return(domain.User{Organizers: []domain.Organizer{{ID: 2}}}, nil)
	auth := authorizer.NewAuthorizer(repo, decoder)

	err := authorizeRequest(auth, "Bearer valid", domain.ManageCompetition, domain.Problem{ID: 1, Ownership: domain.OwnershipData{OrganizerID: 123}})

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestAuthorizeCrossOrganizerDenied(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	competition := domain.Competition{ID: testutils.RandomCompetitionID(), Ownership: domain.OwnershipData{OrganizerID: 2}}
	decoder.On("Decode", "valid").Return(authorizer.Claims{Username: "organizer"}, nil)
	repo.On("GetCompetition", mock.Anything, nil, competition.ID).Return(competition, nil)
	repo.On("GetUserByUsername", mock.Anything, nil, "organizer").Return(domain.User{Organizers: []domain.Organizer{{ID: 1}}}, nil)
	auth := authorizer.NewAuthorizer(repo, decoder)

	err := authorizeRequest(auth, "Bearer valid", domain.ManageCompetition, domain.Competition{ID: competition.ID, Ownership: domain.OwnershipData{OrganizerID: 1}})

	assert.ErrorIs(t, err, domain.ErrNoOwnership)
	repo.AssertExpectations(t)
}

func TestAuthorizeCompetitorScorecard(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	competition := domain.Competition{ID: testutils.RandomCompetitionID(), Ownership: domain.OwnershipData{OrganizerID: 2}}
	competitor := domain.Competitor{ID: 1, CompetitionID: competition.ID}
	repo.On("GetCompetitor", mock.Anything, nil, competitor.ID).Return(competitor, nil)
	repo.On("GetCompetition", mock.Anything, nil, competition.ID).Return(competition, nil)
	repo.On("GetCompetitorByCode", mock.Anything, nil, "ABCD1234").Return(competitor, nil)
	auth := authorizer.NewAuthorizer(repo, decoder)

	assert.NoError(t, authorizeRequest(auth, "Regcode ABCD1234", domain.ManageScorecard, domain.CompetitorResource(1)))
	assert.ErrorIs(t, authorizeRequest(auth, "Regcode ABCD1234", domain.ManageCompetition, domain.CompetitorResource(1)), domain.ErrInsufficientRole)
	repo.AssertExpectations(t)
}

func TestAuthorizeCrossCompetitionScorecardDenied(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	competition := domain.Competition{ID: testutils.RandomCompetitionID(), Ownership: domain.OwnershipData{OrganizerID: 2}}
	target := domain.Competitor{ID: 2, CompetitionID: competition.ID}
	caller := domain.Competitor{ID: 1, CompetitionID: testutils.RandomCompetitionID()}
	repo.On("GetCompetitor", mock.Anything, nil, target.ID).Return(target, nil)
	repo.On("GetCompetition", mock.Anything, nil, competition.ID).Return(competition, nil)
	repo.On("GetCompetitorByCode", mock.Anything, nil, "ABCD1234").Return(caller, nil)
	auth := authorizer.NewAuthorizer(repo, decoder)

	err := authorizeRequest(auth, "Regcode ABCD1234", domain.ManageScorecard, target)

	assert.ErrorIs(t, err, domain.ErrNoOwnership)
	repo.AssertExpectations(t)
}

func TestAuthorizeUnknownPermissionAndIncompatibleScopeDenied(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	auth := authorizer.NewAuthorizer(repo, decoder)
	assert.ErrorIs(t, auth.Authorize(t.Context(), domain.Permission("unknown"), domain.PlatformResource{}), domain.ErrNotAuthorized)
	assert.ErrorIs(t, auth.Authorize(t.Context(), domain.ManagePlatform, domain.CompetitorResource(1)), domain.ErrNotAuthorized)
	assert.ErrorIs(t, auth.Authorize(t.Context(), domain.GrantRegistration, domain.OrganizerResource(1)), domain.ErrNotAuthorized)
	assert.ErrorIs(t, auth.Authorize(t.Context(), domain.ManageScorecard, nil), domain.ErrNotAuthorized)
	repo.AssertNotCalled(t, "GetUserByUsername", mock.Anything, mock.Anything, mock.Anything)
}

func TestAuthorizeMissingCredentials(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	auth := authorizer.NewAuthorizer(repo, decoder)
	assert.ErrorIs(t, authorizeRequest(auth, "", domain.ManageScorecard, domain.CompetitorResource(1)), domain.ErrNotAuthenticated)
	repo.AssertNotCalled(t, "GetCompetitor", mock.Anything, mock.Anything, mock.Anything)
}

func TestAuthorizeAdminCannotBypassInvalidScope(t *testing.T) {
	repo := new(repositoryMock)
	decoder := new(jwtDecoderMock)
	decoder.On("Decode", "valid").Return(authorizer.Claims{Username: "admin"}, nil)
	repo.On("GetUserByUsername", mock.Anything, nil, "admin").Return(domain.User{Admin: true}, nil)
	auth := authorizer.NewAuthorizer(repo, decoder)
	assert.NoError(t, authorizeRequest(auth, "Bearer valid", domain.ManagePlatform, domain.PlatformResource{}))
	assert.ErrorIs(t, authorizeRequest(auth, "Bearer valid", domain.ManagePlatform, domain.OrganizerResource(1)), domain.ErrNotAuthorized)
}
