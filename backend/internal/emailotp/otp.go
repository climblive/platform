package emailotp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

const Lifetime = 10 * time.Minute
const MaxFailedAttempts = 5
const RateWindow = time.Hour
const EmailIssueLimit = 5
const IPIssueLimit = 30
const EmailVerifyLimit = 25
const IPVerifyLimit = 100
const ResendInterval = time.Minute
const IPResendInterval = time.Second

type Hasher struct{ key [32]byte }

func New(encodedKey string) (*Hasher, error) {
	key, err := base64.StdEncoding.Strict().DecodeString(encodedKey)
	if err != nil || len(key) != 32 ||
		base64.StdEncoding.EncodeToString(key) != encodedKey {
		return nil, errors.Wrap(domain.ErrOTPConfiguration, 0)
	}
	return &Hasher{key: [32]byte(key)}, nil
}

func (h *Hasher) Hash(parts ...string) [32]byte {
	mac := hmac.New(sha256.New, h.key[:])
	for _, part := range parts {
		_, _ = fmt.Fprintf(mac, "%d:%s", len(part), part)
	}
	return [32]byte(mac.Sum(nil))
}

func Code() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		panic("cryptographic random source unavailable")
	}
	return fmt.Sprintf("%06d", n.Int64())
}

func Context() string {
	var random [32]byte
	_, _ = rand.Read(random[:])
	return base64.RawURLEncoding.EncodeToString(random[:])
}

func ContextHash(secret string) ([32]byte, error) {
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(secret)
	if err != nil || len(secret) != 43 || len(decoded) != 32 {
		return [32]byte{}, errors.Wrap(domain.ErrInvalidOTP, 0)
	}
	return sha256.Sum256([]byte(secret)), nil
}

func ValidCode(code string) bool {
	return len(code) == 6 && strings.IndexFunc(
		code,
		func(r rune) bool { return r < '0' || r > '9' },
	) == -1
}
