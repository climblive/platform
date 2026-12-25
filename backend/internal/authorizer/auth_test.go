package authorizer_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/authorizer"
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestOrdinaryRequestsRejectBearerEvenWithCookie(t *testing.T) {
	repo, resolver := new(repositoryMock), new(sessionResolverMock)
	auth := authorizer.NewAuthorizer(repo, resolver)
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer cognito-token")
	r.AddCookie(&http.Cookie{Name: sessions.CookieName, Value: "secret"})
	auth.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, err := auth.GetAuthentication(r.Context())
		assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
	})).ServeHTTP(httptest.NewRecorder(), r)
	resolver.AssertNotCalled(t, "Resolve", mock.Anything, mock.Anything)
}

func TestRegcodeIsRejectedEvenWithCookie(t *testing.T) {
	repo, resolver := new(repositoryMock), new(sessionResolverMock)
	auth := authorizer.NewAuthorizer(repo, resolver)
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Regcode abcd1234")
	r.AddCookie(&http.Cookie{Name: sessions.CookieName, Value: "secret"})
	auth.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, err := auth.GetAuthentication(r.Context())
		assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
	})).ServeHTTP(httptest.NewRecorder(), r)
	resolver.AssertNotCalled(t, "Resolve", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

func TestSessionAuthenticationRenewsCookie(t *testing.T) {
	repo, resolver := new(repositoryMock), new(sessionResolverMock)
	identity := domain.Identity{ID: uuid.NewV4(), Email: "Alice@example.com"}
	session := domain.Session{ID: uuid.NewV4(), IdentityID: identity.ID, ExpiresAt: time.Now().Add(sessions.NamedLifetime)}
	resolver.On("Resolve", mock.Anything, "secret").Return(session, identity, true, nil)
	repo.On("GetUsernameByIdentity", mock.Anything, nil, identity.ID).Return("retained-username", nil)
	auth := authorizer.NewAuthorizer(repo, resolver)
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: sessions.CookieName, Value: "secret"})
	w := httptest.NewRecorder()
	auth.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		actor, err := auth.GetAuthentication(r.Context())
		require.NoError(t, err)
		assert.Equal(t, identity, actor.Identity)
		assert.Equal(t, session.ID, actor.SessionID)
		assert.Equal(t, "retained-username", actor.Username)
	})).ServeHTTP(w, r)
	require.Len(t, w.Result().Cookies(), 1)
	assert.Equal(t, session.ExpiresAt.Unix(), w.Result().Cookies()[0].Expires.Unix())
	repo.AssertExpectations(t)
	resolver.AssertExpectations(t)
}

func TestInvalidSessionCannotAuthenticate(t *testing.T) {
	repo, resolver := new(repositoryMock), new(sessionResolverMock)
	resolver.On("Resolve", mock.Anything, "revoked").Return(domain.Session{}, domain.Identity{}, false, domain.ErrNotAuthenticated)
	auth := authorizer.NewAuthorizer(repo, resolver)
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: sessions.CookieName, Value: "revoked"})
	auth.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, err := auth.GetAuthentication(r.Context())
		assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
	})).ServeHTTP(httptest.NewRecorder(), r)
	resolver.AssertExpectations(t)
}

func TestNamedSessionDoesNotRequireLegacyUsername(t *testing.T) {
	repo, resolver := new(repositoryMock), new(sessionResolverMock)
	identity := domain.Identity{ID: uuid.NewV4(), Email: "Alice@example.com"}
	session := domain.Session{ID: uuid.NewV4(), IdentityID: identity.ID}
	resolver.On("Resolve", mock.Anything, "secret").Return(session, identity, false, nil)
	repo.On("GetUsernameByIdentity", mock.Anything, nil, identity.ID).Return("", domain.ErrNotFound)
	auth := authorizer.NewAuthorizer(repo, resolver)
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: sessions.CookieName, Value: "secret"})
	auth.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		actor, err := auth.GetAuthentication(r.Context())
		require.NoError(t, err)
		assert.Equal(t, identity, actor.Identity)
		assert.Equal(t, session.ID, actor.SessionID)
		assert.Empty(t, actor.Username)
	})).ServeHTTP(httptest.NewRecorder(), r)
	repo.AssertExpectations(t)
}

func sessionCredentials(repo *repositoryMock, resolver *sessionResolverMock) domain.Identity {
	identity := domain.Identity{ID: uuid.NewV4(), Email: "Alice@example.com"}
	resolver.On("Resolve", mock.Anything, "secret").Return(domain.Session{ID: uuid.NewV4(), IdentityID: identity.ID}, identity, false, nil)
	repo.On("GetUsernameByIdentity", mock.Anything, nil, identity.ID).Return("retained-username", nil)
	return identity
}

type repositoryMock struct{ mock.Mock }

func (m *repositoryMock) HasIdentityCompetitor(ctx context.Context, tx domain.Transaction, id domain.IdentityID, competitorID domain.CompetitorID) (bool, error) {
	args := m.Called(ctx, tx, id, competitorID)
	return args.Bool(0), args.Error(1)
}
func (m *repositoryMock) GetUsernameByIdentity(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (string, error) {
	args := m.Called(ctx, tx, id)
	return args.String(0), args.Error(1)
}
func (m *repositoryMock) HasIdentityAdmin(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (bool, error) {
	args := m.Called(ctx, tx, id)
	return args.Bool(0), args.Error(1)
}
func (m *repositoryMock) HasIdentityOrganizer(ctx context.Context, tx domain.Transaction, id domain.IdentityID, organizerID domain.OrganizerID) (bool, error) {
	args := m.Called(ctx, tx, id, organizerID)
	return args.Bool(0), args.Error(1)
}

type sessionResolverMock struct{ mock.Mock }

func (m *sessionResolverMock) Resolve(ctx context.Context, secret string) (domain.Session, domain.Identity, bool, error) {
	args := m.Called(ctx, secret)
	return args.Get(0).(domain.Session), args.Get(1).(domain.Identity), args.Bool(2), args.Error(3)
}
