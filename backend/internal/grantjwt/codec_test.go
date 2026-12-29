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
		original, err := service.IssueRole(123)
		require.NoError(t, err)
		assert.Equal(t, time.Now().UTC().Add(2*time.Minute), original.ExpiresAt)
		grant, err := service.ReadRole(original.Token)
		require.NoError(t, err)
		assert.Equal(t, domain.CompetitorID(123), grant.ResourceID)
		firstSession, secondSession := uuid.NewV4(), uuid.NewV4()
		first, err := service.ExchangeRole(grant, firstSession)
		require.NoError(t, err)
		second, err := service.ExchangeRole(grant, secondSession)
		require.NoError(t, err)
		again, err := service.ExchangeRole(grant, firstSession)
		require.NoError(t, err)
		assert.NotEqual(t, first.Token, second.Token)
		assert.Equal(t, first.Token, again.Token)
		assert.Equal(t, time.Now().UTC().Add(5*time.Minute), first.ExpiresAt)
		completion, err := service.ReadCompletion(first.Token)
		require.NoError(t, err)
		assert.Equal(t, firstSession, completion.SessionID)
		for _, token := range []string{original.Token, first.Token} {
			parsed, err := jwt.ParseSigned(token, []jose.SignatureAlgorithm{jose.EdDSA})
			require.NoError(t, err)
			var fields map[string]any
			require.NoError(t, parsed.Claims(codec.key.Public(), &fields))
			for _, name := range []string{"jti", "issued_by", "role", "iat"} {
				assert.NotContains(t, fields, name)
			}
		}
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
		Claims: jwt.Claims{
			Issuer:   codec.issuer,
			Audience: jwt.Audience{grantAudience},
			Expiry:   jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
		Type: "role", ResourceID: 123,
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
		{"scope", func(c *claims) { c.ResourceID = 0 }},
		{"negative scope", func(c *claims) { c.ResourceID = -1 }},
		{"missing expiry", func(c *claims) { c.Expiry = nil }},
		{"expired", func(c *claims) { c.Expiry = jwt.NewNumericDate(time.Now().Add(-time.Second)) }},
		{
			"future issued at",
			func(c *claims) { c.IssuedAt = jwt.NewNumericDate(time.Now().Add(time.Hour)) },
		},
		{"session on original", func(c *claims) { c.SessionID = uuid.NewV4().String() }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			payload := valid
			test.change(&payload)
			signer, err := jose.NewSigner(
				jose.SigningKey{
					Algorithm: jose.EdDSA,
					Key:       codec.key,
				},
				(&jose.SignerOptions{}).WithType(grantAudience+"+jwt"),
			)
			require.NoError(t, err)
			token, err := jwt.Signed(signer).Claims(payload).Serialize()
			require.NoError(t, err)
			_, err = codec.DecodeRole(token)
			assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		})
	}
	for _, role := range []any{domain.CompetitorRole, domain.AdminRole, domain.OrganizerRole, "", nil} {
		signer, err := jose.NewSigner(
			jose.SigningKey{Algorithm: jose.EdDSA, Key: codec.key},
			(&jose.SignerOptions{}).WithType(grantAudience+"+jwt"),
		)
		require.NoError(t, err)
		token, err := jwt.Signed(signer).Claims(valid).Claims(map[string]any{
			"role": role, "issued_by": uuid.NewV4().String(), "jti": uuid.NewV4().String(),
			"iat": time.Now().Add(-time.Second).Unix(),
		}).Serialize()
		require.NoError(t, err)
		grant, err := codec.DecodeRole(token)
		if role == domain.CompetitorRole {
			require.NoError(t, err)
			assert.Equal(t, domain.CompetitorID(123), grant.ResourceID)
		} else {
			assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		}
	}
}

func TestRejectWrongAlgorithmKeyHeaderAndCompletionSession(t *testing.T) {
	codec := testCodec(t)
	grant := domain.RoleGrant{
		ResourceID: 123,
		ExpiresAt:  time.Now().Add(time.Minute),
	}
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
		signer, err := jose.NewSigner(
			jose.SigningKey{
				Algorithm: algorithm,
				Key:       key,
			},
			(&jose.SignerOptions{}).WithType("JWT"),
		)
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

func TestRegistrationGrantAndIndependentCompletions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		codec := testCodec(t)
		service := &grants.Service{Codec: codec}
		competitionID := uuid.NewV4()
		original, err := service.IssueRegistration(competitionID)
		require.NoError(t, err)
		assert.Equal(t, time.Now().UTC().Add(30*time.Second), original.ExpiresAt)
		grant, err := service.ReadRegistration(original.Token)
		require.NoError(t, err)
		assert.Equal(t, competitionID, grant.CompetitionID)
		firstSession, secondSession := uuid.NewV4(), uuid.NewV4()
		first, err := service.ExchangeRegistration(grant, firstSession)
		require.NoError(t, err)
		second, err := service.ExchangeRegistration(grant, secondSession)
		require.NoError(t, err)
		assert.NotEqual(t, first.Token, second.Token)
		assert.Equal(t, time.Now().UTC().Add(15*time.Minute), first.ExpiresAt)
		completion, err := service.ReadRegistrationCompletion(first.Token)
		require.NoError(t, err)
		assert.Equal(t, firstSession, completion.SessionID)
		assert.Equal(t, competitionID, completion.CompetitionID)
		for _, token := range []string{original.Token, first.Token} {
			parsed, err := jwt.ParseSigned(token, []jose.SignatureAlgorithm{jose.EdDSA})
			require.NoError(t, err)
			var fields map[string]any
			require.NoError(t, parsed.Claims(codec.key.Public(), &fields))
			for _, name := range []string{"jti", "issued_by", "role", "iat"} {
				assert.NotContains(t, fields, name)
			}
		}
		_, err = service.ReadRegistration(first.Token)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		_, err = service.ReadRegistrationCompletion(original.Token)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		_, err = service.ReadRole(original.Token)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		_, err = service.ReadCompletion(first.Token)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		time.Sleep(30*time.Second + time.Nanosecond)
		_, err = service.ReadRegistration(original.Token)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		_, err = service.ReadRegistrationCompletion(first.Token)
		require.NoError(t, err)
		time.Sleep(14*time.Minute + 30*time.Second)
		_, err = service.ReadRegistrationCompletion(first.Token)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
	})
}

func TestRegistrationRejectsMixedOperationsAndInvalidClaims(t *testing.T) {
	codec := testCodec(t)
	valid := claims{
		Claims: jwt.Claims{
			Issuer:   codec.issuer,
			Audience: jwt.Audience{grantAudience},
			Expiry:   jwt.NewNumericDate(time.Now().Add(30 * time.Second)),
		},
		Type: "registration", CompetitionID: uuid.NewV4().String(),
	}
	tests := []struct {
		name   string
		change func(*claims)
	}{
		{"role operation", func(c *claims) { c.Type = "role" }},
		{"resource claim", func(c *claims) { c.ResourceID = 123 }},
		{"missing competition", func(c *claims) { c.CompetitionID = "" }},
		{"malformed competition", func(c *claims) { c.CompetitionID = "123" }},
		{"zero competition", func(c *claims) { c.CompetitionID = (domain.CompetitionID{}).String() }},
		{"issuer", func(c *claims) { c.Issuer = "https://labs.climblive.app" }},
		{"completion audience", func(c *claims) { c.Audience = jwt.Audience{completionAudience} }},
		{"multiple audiences", func(c *claims) { c.Audience = append(c.Audience, completionAudience) }},
		{"session on original", func(c *claims) { c.SessionID = uuid.NewV4().String() }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			payload := valid
			test.change(&payload)
			token, err := codec.encodeClaims(payload, grantAudience)
			require.NoError(t, err)
			_, err = codec.DecodeRegistration(token)
			assert.ErrorIs(t, err, domain.ErrInvalidGrant)
		})
	}
	for _, extra := range []map[string]any{
		{"role": domain.CompetitorRole},
		{"role": ""},
		{"resource_id": 0},
		{"session_id": ""},
		{"role": nil},
	} {
		signer, err := jose.NewSigner(
			jose.SigningKey{
				Algorithm: jose.EdDSA,
				Key:       codec.key,
			},
			(&jose.SignerOptions{}).WithType(grantAudience+"+jwt"),
		)
		require.NoError(t, err)
		token, err := jwt.Signed(signer).Claims(valid).Claims(extra).Serialize()
		require.NoError(t, err)
		_, err = codec.DecodeRegistration(token)
		assert.ErrorIs(t, err, domain.ErrInvalidGrant)
	}
	payload := valid
	payload.Type, payload.ResourceID = "role", 123
	token, err := codec.encodeClaims(payload, grantAudience)
	require.NoError(t, err)
	_, err = codec.DecodeRole(token)
	assert.ErrorIs(t, err, domain.ErrInvalidGrant)
	grant := domain.RegistrationGrant{
		CompetitionID: uuid.NewV4(),
		ExpiresAt:     time.Now().Add(time.Minute),
	}
	token, err = codec.EncodeRegistrationCompletion(domain.RegistrationCompletion{RegistrationGrant: grant})
	require.NoError(t, err)
	_, err = codec.DecodeRegistrationCompletion(token)
	assert.ErrorIs(t, err, domain.ErrInvalidGrant)
	role, err := codec.EncodeRole(domain.RoleGrant{
		ResourceID: 123,
		ExpiresAt:  grant.ExpiresAt,
	})
	require.NoError(t, err)
	_, err = codec.DecodeRegistration(role)
	assert.ErrorIs(t, err, domain.ErrInvalidGrant)
}
