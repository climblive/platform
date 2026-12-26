package grantjwt

import (
	"crypto/ed25519"
	"encoding/base64"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/grants"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testCodec(t *testing.T) *Codec {
	t.Helper()
	codec, err := New("https://climblive.app", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	return codec
}

func TestRoleGrantAndIndependentCompletions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		codec := testCodec(t)
		service := &grants.Service{Codec: codec}
		issuer := uuid.NewV4()
		original, err := service.IssueRole(domain.CompetitorRole, 123, issuer)
		require.NoError(t, err)
		assert.Equal(t, time.Now().UTC().Add(2*time.Minute), original.ExpiresAt)
		grant, err := service.ReadRole(original.Token)
		require.NoError(t, err)
		assert.Equal(t, issuer, grant.IssuedBy)
		assert.Equal(t, domain.CompetitorID(123), grant.ResourceID)
		firstSession, secondSession := uuid.NewV4(), uuid.NewV4()
		first, err := service.ExchangeRole(grant, firstSession)
		require.NoError(t, err)
		second, err := service.ExchangeRole(grant, secondSession)
		require.NoError(t, err)
		again, err := service.ExchangeRole(grant, firstSession)
		require.NoError(t, err)
		assert.NotEqual(t, first.Token, second.Token)
		assert.NotEqual(t, first.Token, again.Token)
		assert.Equal(t, time.Now().UTC().Add(5*time.Minute), first.ExpiresAt)
		completion, err := service.ReadCompletion(first.Token)
		require.NoError(t, err)
		assert.Equal(t, firstSession, completion.SessionID)
		assert.Equal(t, issuer, completion.IssuedBy)
		_, err = service.ReadRole(first.Token)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		_, err = service.ReadCompletion(original.Token)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		time.Sleep(2*time.Minute + time.Nanosecond)
		_, err = service.ReadRole(original.Token)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		_, err = service.ReadCompletion(first.Token)
		require.NoError(t, err)
		time.Sleep(3 * time.Minute)
		_, err = service.ReadCompletion(first.Token)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
	})
}

func TestRejectInvalidClaims(t *testing.T) {
	codec := testCodec(t)
	valid := claims{
		Claims: jwt.Claims{Issuer: codec.issuer, Audience: jwt.Audience{grantAudience}, IssuedAt: jwt.NewNumericDate(time.Now()), Expiry: jwt.NewNumericDate(time.Now().Add(time.Minute)), ID: uuid.NewV4().String()},
		Type:   "role", Role: domain.CompetitorRole, ResourceID: 123, IssuedBy: uuid.NewV4().String(),
	}
	tests := []struct {
		name   string
		change func(*claims)
	}{
		{"issuer", func(c *claims) { c.Issuer = "https://labs.climblive.app" }},
		{"audience", func(c *claims) { c.Audience = jwt.Audience{completionAudience} }},
		{"multiple audiences", func(c *claims) { c.Audience = append(c.Audience, completionAudience) }},
		{"missing audience", func(c *claims) { c.Audience = nil }},
		{"kind", func(c *claims) { c.Type = "registration" }},
		{"missing kind", func(c *claims) { c.Type = "" }},
		{"admin role", func(c *claims) { c.Role = domain.AdminRole }},
		{"organizer role", func(c *claims) { c.Role = domain.OrganizerRole }},
		{"missing role", func(c *claims) { c.Role = "" }},
		{"scope", func(c *claims) { c.ResourceID = 0 }},
		{"negative scope", func(c *claims) { c.ResourceID = -1 }},
		{"missing attribution", func(c *claims) { c.IssuedBy = "" }},
		{"zero attribution", func(c *claims) { c.IssuedBy = (domain.IdentityID{}).String() }},
		{"missing expiry", func(c *claims) { c.Expiry = nil }},
		{"expired", func(c *claims) { c.Expiry = jwt.NewNumericDate(time.Now().Add(-time.Second)) }},
		{"missing issued at", func(c *claims) { c.IssuedAt = nil }},
		{"future issued at", func(c *claims) { c.IssuedAt = jwt.NewNumericDate(time.Now().Add(time.Hour)) }},
		{"missing id", func(c *claims) { c.ID = "" }},
		{"session on original", func(c *claims) { c.SessionID = uuid.NewV4().String() }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			payload := valid
			test.change(&payload)
			signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.EdDSA, Key: codec.key}, (&jose.SignerOptions{}).WithType(grantAudience+"+jwt"))
			require.NoError(t, err)
			token, err := jwt.Signed(signer).Claims(payload).Serialize()
			require.NoError(t, err)
			_, err = codec.DecodeRole(token)
			assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		})
	}
}

func TestRejectWrongAlgorithmKeyHeaderAndCompletionSession(t *testing.T) {
	codec := testCodec(t)
	grant := domain.RoleGrant{Role: domain.CompetitorRole, ResourceID: 123, IssuedBy: uuid.NewV4(), IssuedAt: time.Now(), ExpiresAt: time.Now().Add(time.Minute), ID: uuid.NewV4().String()}
	seed := make([]byte, 32)
	seed[0] = 1
	wrongKey := ed25519.NewKeyFromSeed(seed)
	other := &Codec{key: wrongKey, issuer: codec.issuer}
	token, err := other.EncodeRole(grant)
	require.NoError(t, err)
	_, err = codec.DecodeRole(token)
	assert.ErrorIs(t, err, domain.ErrInvalidGrant)
	token, err = codec.EncodeCompletion(domain.RoleCompletion{RoleGrant: grant})
	require.NoError(t, err)
	_, err = codec.DecodeCompletion(token)
	assert.ErrorIs(t, err, domain.ErrInvalidGrant)
	for _, algorithm := range []jose.SignatureAlgorithm{jose.HS256, jose.EdDSA} {
		var key any = make([]byte, 32)
		if algorithm == jose.EdDSA {
			key = codec.key
		}
		signer, err := jose.NewSigner(jose.SigningKey{Algorithm: algorithm, Key: key}, (&jose.SignerOptions{}).WithType("JWT"))
		require.NoError(t, err)
		token, err := jwt.Signed(signer).Claims(jwt.Claims{Issuer: codec.issuer}).Serialize()
		require.NoError(t, err)
		_, err = codec.DecodeRole(token)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
	}
	_, err = codec.DecodeRole("eyJhbGciOiJub25lIn0.e30.")
	assert.ErrorIs(t, err, domain.ErrInvalidGrant)
}

func TestSigningConfigurationRequired(t *testing.T) {
	_, err := New("https://climblive.app", "")
	assert.Error(t, err)
	_, err = New("", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	assert.Error(t, err)
}
