package emailotp_test

import (
	"encoding/base64"
	"testing"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/emailotp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKeyedHashAndRandomCredentials(t *testing.T) {
	h, err := emailotp.New(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	other, err := emailotp.New(base64.StdEncoding.EncodeToString(make([]byte, 32, 32)))
	require.NoError(t, err)
	assert.Equal(
		t,
		h.Hash(
			"code",
			"challenge",
			"email",
			"000001",
		),
		other.Hash(
			"code",
			"challenge",
			"email",
			"000001",
		),
	)
	assert.NotEqual(
		t,
		h.Hash(
			"code",
			"challenge",
			"email",
			"000001",
		),
		h.Hash(
			"code",
			"other",
			"email",
			"000001",
		),
	)
	assert.NotEqual(t, h.Hash("ab", "c"), h.Hash("a", "bc"))
	assert.NotEqual(t, h.Hash("email-limit", "same"), h.Hash("ip-limit", "same"))
	key := make([]byte, 32)
	key[0] = 1
	other, err = emailotp.New(base64.StdEncoding.EncodeToString(key))
	require.NoError(t, err)
	assert.NotEqual(
		t,
		h.Hash(
			"code",
			"challenge",
			"email",
			"000001",
		),
		other.Hash(
			"code",
			"challenge",
			"email",
			"000001",
		),
	)
	for range 100 {
		assert.Regexp(t, `^[0-9]{6}$`, emailotp.Code())
	}
	assert.True(t, emailotp.ValidCode("000001"))
	assert.False(t, emailotp.ValidCode("１２３４５６"))
	assert.False(t, emailotp.ValidCode("12345"))
	context := emailotp.Context()
	_, err = emailotp.ContextHash(context)
	require.NoError(t, err)
	assert.NotEqual(t, context, emailotp.Context())
	_, err = emailotp.ContextHash("copied-challenge-is-not-context")
	assert.ErrorIs(t, err, domain.ErrInvalidOTP)
	_, err = emailotp.New("missing")
	assert.ErrorIs(t, err, domain.ErrOTPConfiguration)
}
