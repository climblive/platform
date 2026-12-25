package sessions

import (
	"net/http"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

const CookieName = "__Host-session"

func ReadCookie(r *http.Request) (string, error) {
	cookies := r.CookiesNamed(CookieName)
	if len(cookies) == 0 {
		return "", nil
	}
	if len(cookies) != 1 {
		return "", errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	return cookies[0].Value, nil
}

func SetCookie(w http.ResponseWriter, secret string, expiresAt time.Time) {
	maxAge := int(time.Until(expiresAt).Seconds())
	if maxAge < 1 {
		maxAge = 1
	}
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: secret, Path: "/", Domain: "", Expires: expiresAt,
		RawExpires: "", MaxAge: maxAge, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Partitioned: false, Raw: "", Unparsed: nil, Quoted: false,
	})
}

func ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: "", Path: "/", Domain: "", Expires: time.Unix(1, 0),
		RawExpires: "", MaxAge: -1, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Partitioned: false, Raw: "", Unparsed: nil, Quoted: false,
	})
}
