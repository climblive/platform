package rest_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/climblive/platform/backend/internal/handlers/rest"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExactOriginProtection(t *testing.T) {
	security, err := rest.RequestSecurity("https://climblive.app")
	require.NoError(t, err)
	for _, test := range []struct {
		name, method, origin, site string
		status                     int
	}{
		{"same origin", "POST", "https://climblive.app", "same-origin", 204},
		{"nonbrowser explicit origin", "DELETE", "https://climblive.app", "", 204},
		{"labs is not production", "PATCH", "https://labs.climblive.app", "same-site", 403},
		{"foreign", "PUT", "https://evil.example", "cross-site", 403},
		{"missing origin", "POST", "", "same-origin", 403},
		{"null origin", "POST", "null", "cross-site", 403},
		{"wrong scheme", "POST", "http://climblive.app", "same-origin", 403},
		{"wrong port", "POST", "https://climblive.app:444", "same-origin", 403},
		{"trailing slash", "POST", "https://climblive.app/", "same-origin", 403},
		{"conflicting metadata", "POST", "https://climblive.app", "same-site", 403},
		{"external navigation stays read only", "GET", "", "cross-site", 204},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := httptest.NewRequest(test.method, "https://climblive.app/api/resource", nil)
			if test.origin != "" {
				r.Header.Set("Origin", test.origin)
			}
			r.Header.Set("Sec-Fetch-Site", test.site)
			w := httptest.NewRecorder()
			security(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })).ServeHTTP(
				w,
				r,
			)
			assert.Equal(t, test.status, w.Code)
		})
	}
}

func TestRequestSecurityConfiguration(t *testing.T) {
	for _, origin := range []string{
		"https://labs.climblive.app",
		"http://localhost:5173",
		"http://host.docker.internal:8090",
		"http://127.0.0.1:8090",
		"https://localhost:5173",
	} {
		_, err := rest.RequestSecurity(origin)
		require.NoError(t, err)
	}
	for _, origin := range []string{
		"",
		"*",
		"http://climblive.app",
		"https://climblive.app/",
		"https://climblive.app?query",
		"https://user@climblive.app",
	} {
		_, err := rest.RequestSecurity(origin)
		require.Error(t, err)
	}
}

func TestCrossOriginCookieReadsCannotRenewSessions(t *testing.T) {
	security, err := rest.RequestSecurity("https://climblive.app")
	require.NoError(t, err)
	for _, test := range []struct {
		origin, site string
		status       int
	}{
		{"", "same-origin", 204},
		{"https://climblive.app", "", 204},
		{"https://labs.climblive.app", "same-site", 403},
		{"", "same-site", 403},
		{"https://evil.example", "cross-site", 403},
		{"", "", 403},
	} {
		r := httptest.NewRequest(http.MethodGet, "https://climblive.app/api/auth/identity", nil)
		r.AddCookie(&http.Cookie{Name: sessions.CookieName, Value: "secret"})
		if test.origin != "" {
			r.Header.Set("Origin", test.origin)
		}
		r.Header.Set("Sec-Fetch-Site", test.site)
		w := httptest.NewRecorder()
		security(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })).ServeHTTP(
			w,
			r,
		)
		assert.Equal(t, test.status, w.Code)
		r.Header.Set("Cookie", sessions.AdminCookieName+"=admin-secret")
		w = httptest.NewRecorder()
		sessions.AdminScope(security(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}))).ServeHTTP(w, r)
		assert.Equal(t, test.status, w.Code)
	}
}
