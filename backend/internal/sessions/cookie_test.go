package sessions_test

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHostSessionCookieAttributesAndClearing(t *testing.T) {
	w := httptest.NewRecorder()
	sessions.SetCookie(w, "opaque-secret", time.Now().Add(sessions.NamedLifetime))
	require.Len(t, w.Result().Cookies(), 1)
	cookie := w.Result().Cookies()[0]
	assert.Equal(t, "__Host-session", cookie.Name)
	assert.Equal(t, "opaque-secret", cookie.Value)
	assert.Empty(t, cookie.Domain)
	assert.Equal(t, "/", cookie.Path)
	assert.True(t, cookie.Secure)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, http.SameSiteStrictMode, cookie.SameSite)
	assert.Positive(t, cookie.MaxAge)
	assert.LessOrEqual(t, cookie.MaxAge, int(sessions.NamedLifetime.Seconds()))
	w = httptest.NewRecorder()
	sessions.ClearCookie(w)
	cleared := w.Result().Cookies()[0]
	assert.Equal(t, cookie.Name, cleared.Name)
	assert.Equal(t, cookie.Path, cleared.Path)
	assert.Equal(t, cookie.Domain, cleared.Domain)
	assert.Equal(t, cookie.Secure, cleared.Secure)
	assert.Equal(t, cookie.HttpOnly, cleared.HttpOnly)
	assert.Equal(t, cookie.SameSite, cleared.SameSite)
	assert.Equal(t, -1, cleared.MaxAge)
	assert.Empty(t, cleared.Value)
}

func TestDuplicateSessionCookiesAreRejected(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "https://climblive.app/", nil)
	r.Header.Set("Cookie", "__Host-session=one; __Host-session=two")
	_, err := sessions.ReadCookie(r)
	assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
}

func TestProductionAndLabsCookiesAreHostIsolated(t *testing.T) {
	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	production, err := url.Parse("https://climblive.app/")
	require.NoError(t, err)
	labs, err := url.Parse("https://labs.climblive.app/")
	require.NoError(t, err)
	w := httptest.NewRecorder()
	sessions.SetCookie(w, "production-secret", time.Now().Add(sessions.NamedLifetime))
	jar.SetCookies(production, w.Result().Cookies())
	assert.Empty(t, jar.Cookies(labs))
	w = httptest.NewRecorder()
	sessions.SetCookie(w, "labs-secret", time.Now().Add(sessions.NamedLifetime))
	jar.SetCookies(labs, w.Result().Cookies())
	require.Len(t, jar.Cookies(production), 1)
	require.Len(t, jar.Cookies(labs), 1)
	assert.Equal(t, "production-secret", jar.Cookies(production)[0].Value)
	assert.Equal(t, "labs-secret", jar.Cookies(labs)[0].Value)
}
