package cognito

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json/v2"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-jose/go-jose/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func signedToken(t *testing.T, key any, algorithm jose.SignatureAlgorithm, claims domain.CognitoClaims) string {
	t.Helper()
	signer, err := jose.NewSigner(
		jose.SigningKey{
			Algorithm: algorithm,
			Key:       key,
		},
		(&jose.SignerOptions{}).WithHeader(
			"kid",
			"test-key",
		),
	)
	require.NoError(t, err)
	payload, err := json.Marshal(claims)
	require.NoError(t, err)
	object, err := signer.Sign(payload)
	require.NoError(t, err)
	token, err := object.CompactSerialize()
	require.NoError(t, err)
	return token
}

func TestCognitoAccessTokenValidation(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	decoder := &StandardJWTDecoder{
		keys: jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{
			Key:   &key.PublicKey,
			KeyID: "test-key",
		}}},
		issuer:   Issuer,
		clientID: ClientID,
	}
	valid := domain.CognitoClaims{
		Username:   "retained-username",
		Subject:    uuid.NewV4().String(),
		Issuer:     Issuer,
		ClientID:   ClientID,
		TokenUse:   "access",
		Expiration: time.Now().Add(time.Hour).Unix(),
	}
	claims, err := decoder.Decode(signedToken(t, key, jose.RS256, valid))
	require.NoError(t, err)
	assert.Equal(t, valid, claims)
	for _, test := range []struct {
		name   string
		change func(*domain.CognitoClaims)
	}{
		{"wrong issuer", func(c *domain.CognitoClaims) { c.Issuer = "https://different.example" }},
		{"missing issuer", func(c *domain.CognitoClaims) { c.Issuer = "" }},
		{"wrong client", func(c *domain.CognitoClaims) { c.ClientID = "other-client" }},
		{"missing client", func(c *domain.CognitoClaims) { c.ClientID = "" }},
		{"id token", func(c *domain.CognitoClaims) { c.TokenUse = "id" }},
		{"missing token use", func(c *domain.CognitoClaims) { c.TokenUse = "" }},
		{"missing expiration", func(c *domain.CognitoClaims) { c.Expiration = 0 }},
		{"missing subject", func(c *domain.CognitoClaims) { c.Subject = "" }},
		{"invalid subject", func(c *domain.CognitoClaims) { c.Subject = "not-a-cognito-subject" }},
		{"missing username", func(c *domain.CognitoClaims) { c.Username = "" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			invalid := valid
			test.change(&invalid)
			_, err := decoder.Decode(signedToken(t, key, jose.RS256, invalid))
			require.Error(t, err)
		})
	}
	t.Run("wrong algorithm", func(t *testing.T) {
		_, err := decoder.Decode(signedToken(t, key, jose.PS256, valid))
		require.Error(t, err)
	})
	t.Run("bad signature", func(t *testing.T) {
		other, err := rsa.GenerateKey(rand.Reader, 2048)
		require.NoError(t, err)
		_, err = decoder.Decode(signedToken(t, other, jose.RS256, valid))
		assert.ErrorIs(t, err, ErrBadSignature)
	})
	t.Run("expiration boundary", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			claims := valid
			claims.Expiration = time.Now().Add(time.Second).Unix()
			token := signedToken(t, key, jose.RS256, claims)
			time.Sleep(time.Second + time.Nanosecond)
			_, err := decoder.Decode(token)
			assert.ErrorIs(t, err, ErrExpiredCredentials)
		})
	})
}
