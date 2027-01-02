package sessions

import (
	"context"
	"net/http"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

const CookieName = "__Host-session"
const AdminCookieName = "__Secure-admin-session"

type adminScopeKey struct{}

func AdminScope(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), adminScopeKey{}, true)))
	})
}

func CookieScope(ctx context.Context) (string, string) {
	if admin, _ := ctx.Value(adminScopeKey{}).(bool); admin {
		return AdminCookieName, "/admin"
	}
	return CookieName, "/"
}

func ReadCookie(r *http.Request) (string, error) {
	name, _ := CookieScope(r.Context())
	cookies := r.CookiesNamed(name)
	if len(cookies) == 0 {
		return "", nil
	}
	if len(cookies) != 1 {
		return "", errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	return cookies[0].Value, nil
}

func SetCookie(ctx context.Context, w http.ResponseWriter, secret string, expiresAt time.Time) {
	name, path := CookieScope(ctx)
	maxAge := int(time.Until(expiresAt).Seconds())
	if maxAge < 1 {
		maxAge = 1
	}
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: secret, Path: path, Domain: "", Expires: expiresAt,
		RawExpires: "", MaxAge: maxAge, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Partitioned: false, Raw: "", Unparsed: nil, Quoted: false,
	})
}

func ClearCookie(ctx context.Context, w http.ResponseWriter) {
	name, path := CookieScope(ctx)
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: "", Path: path, Domain: "", Expires: time.Unix(1, 0),
		RawExpires: "", MaxAge: -1, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Partitioned: false, Raw: "", Unparsed: nil, Quoted: false,
	})
}
