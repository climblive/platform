package rest

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/emailotp"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/go-errors/errors"
)

const otpContextCookie = "__Host-email-context"

type emailAuthUseCase interface {
	RequestCode(context.Context, string, string, netip.Addr) (domain.EmailChallenge, error)
	VerifyCode(context.Context, string, domain.IdentityID, string, string, string, netip.Addr) (domain.Session, string, error)
}

func clientIP(r *http.Request) netip.Addr {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	ip, _ := netip.ParseAddr(host)
	return ip.Unmap()
}

func readOTPContext(r *http.Request) string {
	cookies := r.CookiesNamed(otpContextCookie)
	if len(cookies) != 1 {
		return ""
	}
	return cookies[0].Value
}

func setOTPContext(w http.ResponseWriter, secret string, clear bool) {
	maxAge, expires := int(emailotp.Lifetime.Seconds()), time.Now().Add(emailotp.Lifetime)
	if clear {
		maxAge, expires = -1, time.Unix(1, 0)
	}
	http.SetCookie(
		w,
		&http.Cookie{
			Name:        otpContextCookie,
			Value:       secret,
			Path:        "/",
			Domain:      "",
			Secure:      true,
			HttpOnly:    true,
			SameSite:    http.SameSiteStrictMode,
			MaxAge:      maxAge,
			Expires:     expires,
			Quoted:      false,
			RawExpires:  "",
			Partitioned: false,
			Raw:         "",
			Unparsed:    nil,
		},
	)
}

func emailAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidOTP):
		writeResponse(w, http.StatusUnauthorized, struct {
			Code string `json:"code"`
		}{Code: "invalid_code"})
	case errors.Is(err, domain.ErrAuthRateLimited):
		w.Header().Set("Retry-After", "60")
		writeResponse(w, http.StatusTooManyRequests, struct {
			Code string `json:"code"`
		}{Code: "rate_limited"})
	case errors.Is(err, domain.ErrEmailDelivery):
		writeResponse(w, http.StatusServiceUnavailable, struct {
			Code string `json:"code"`
		}{Code: "delivery_unavailable"})
	default:
		handleError(w, err)
	}
}

func InstallEmailAuthHandler(mux *Mux, uc emailAuthUseCase) {
	mux.HandleFunc(http.MethodPost, "/auth/email/code", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var body struct {
			Email string `json:"email"`
		}
		if !readJSON(w, r, &body) {
			return
		}
		secret := readOTPContext(r)
		if _, err := emailotp.ContextHash(secret); err != nil {
			secret = emailotp.Context()
		}
		challenge, err := uc.RequestCode(r.Context(), body.Email, secret, clientIP(r))
		if err != nil {
			emailAuthError(w, err)
			return
		}
		setOTPContext(w, secret, false)
		writeResponse(
			w,
			http.StatusOK,
			domain.EmailSignInChallenge{
				ID:        challenge.ID,
				Email:     strings.TrimSpace(body.Email),
				ExpiresAt: challenge.ExpiresAt,
				ResendAt:  challenge.CreatedAt.Add(emailotp.ResendInterval),
			},
		)
	})
	mux.HandleFunc(http.MethodPost, "/auth/email/verify", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var body struct {
			Email string `json:"email"`
			ID    string `json:"id"`
			Code  string `json:"code"`
		}
		if !readJSON(w, r, &body) {
			return
		}
		previous, err := sessions.ReadCookie(r)
		if err != nil || r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		id, _ := uuid.Parse(body.ID)
		session, secret, err := uc.VerifyCode(
			r.Context(),
			body.Email,
			id,
			body.Code,
			readOTPContext(r),
			previous,
			clientIP(r),
		)
		if err != nil {
			emailAuthError(w, err)
			return
		}
		sessions.SetCookie(w, secret, session.ExpiresAt)
		setOTPContext(w, "", true)
		writeResponse(w, http.StatusNoContent, nil)
	})
}
