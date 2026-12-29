package domain

import (
	"net/mail"
	"strings"
	"unicode"

	"github.com/go-errors/errors"
)

func NormalizeEmail(email string) (string, error) {
	email = strings.TrimSpace(email)
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || address.Name != "" || len(email) > 320 {
		return "", errors.Wrap(ErrInvalidData, 0)
	}
	for _, char := range email {
		if char > unicode.MaxASCII || unicode.IsControl(char) {
			return "", errors.Wrap(ErrInvalidData, 0)
		}
	}
	at := strings.LastIndexByte(email, '@')
	if at <= 0 || at > 64 || !strings.Contains(email[at+1:], ".") {
		return "", errors.Wrap(ErrInvalidData, 0)
	}
	return email[:at+1] + strings.ToLower(email[at+1:]), nil
}
