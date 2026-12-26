package grantjwt

import (
	"crypto/ed25519"
	"encoding/base64"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const grantAudience = "climblive-grant"
const completionAudience = "climblive-completion"

type Codec struct {
	key    ed25519.PrivateKey
	issuer string
}

func New(issuer, encodedSeed string) (*Codec, error) {
	seed, err := base64.StdEncoding.Strict().DecodeString(encodedSeed)
	if err != nil || len(seed) != ed25519.SeedSize || issuer == "" {
		return nil, errors.New("GRANT_SIGNING_KEY must be a base64-encoded 32-byte Ed25519 seed and issuer must be set")
	}
	return &Codec{key: ed25519.NewKeyFromSeed(seed), issuer: issuer}, nil
}

type claims struct {
	jwt.Claims
	Type       string              `json:"type"`
	Role       domain.Role         `json:"role"`
	ResourceID domain.CompetitorID `json:"resource_id"`
	IssuedBy   string              `json:"issued_by"`
	SessionID  string              `json:"session_id,omitempty"`
}

func (c *Codec) encode(grant domain.RoleGrant, sessionID string, audience string) (string, error) {
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.EdDSA, Key: c.key}, (&jose.SignerOptions{}).WithType(jose.ContentType(audience+"+jwt")))
	if err != nil {
		return "", errors.Wrap(err, 0)
	}
	return jwt.Signed(signer).Claims(claims{
		Claims: jwt.Claims{Issuer: c.issuer, Subject: "", Audience: jwt.Audience{audience}, NotBefore: nil, IssuedAt: jwt.NewNumericDate(grant.IssuedAt), Expiry: jwt.NewNumericDate(grant.ExpiresAt), ID: grant.ID},
		Type:   "role", Role: grant.Role, ResourceID: grant.ResourceID, IssuedBy: grant.IssuedBy.String(), SessionID: sessionID,
	}).Serialize()
}

func (c *Codec) decode(token, audience string) (domain.RoleCompletion, error) {
	invalid := func() (domain.RoleCompletion, error) {
		return domain.RoleCompletion{}, errors.Wrap(domain.ErrInvalidGrant, 0)
	}
	if len(token) > 4096 {
		return invalid()
	}
	parsed, err := jwt.ParseSigned(token, []jose.SignatureAlgorithm{jose.EdDSA})
	if err != nil || len(parsed.Headers) != 1 || parsed.Headers[0].ExtraHeaders[jose.HeaderType] != audience+"+jwt" {
		return invalid()
	}
	var payload claims
	if err := parsed.Claims(c.key.Public(), &payload); err != nil {
		return invalid()
	}
	now := time.Now()
	if payload.IssuedAt == nil || payload.Expiry == nil || payload.ID == "" || len(payload.Audience) != 1 || payload.Audience[0] != audience || payload.Type != "role" || payload.Role != domain.CompetitorRole || payload.ResourceID <= 0 {
		return invalid()
	}
	if err := payload.ValidateWithLeeway(jwt.Expected{Issuer: c.issuer, Subject: "", AnyAudience: nil, ID: "", Time: now}, 0); err != nil || !now.Before(payload.Expiry.Time()) || !payload.Expiry.Time().After(payload.IssuedAt.Time()) {
		return invalid()
	}
	issuer, err := uuid.Parse(payload.IssuedBy)
	if err != nil || issuer == (domain.IdentityID{}) {
		return invalid()
	}
	var sessionID domain.SessionID
	if audience == completionAudience {
		sessionID, err = uuid.Parse(payload.SessionID)
		if err != nil || sessionID == (domain.SessionID{}) {
			return invalid()
		}
	} else if payload.SessionID != "" {
		return invalid()
	}
	return domain.RoleCompletion{RoleGrant: domain.RoleGrant{Role: payload.Role, ResourceID: payload.ResourceID, IssuedBy: issuer, IssuedAt: payload.IssuedAt.Time(), ExpiresAt: payload.Expiry.Time(), ID: payload.ID}, SessionID: sessionID}, nil
}

func (c *Codec) EncodeRole(grant domain.RoleGrant) (string, error) {
	return c.encode(grant, "", grantAudience)
}

func (c *Codec) DecodeRole(token string) (domain.RoleGrant, error) {
	completion, err := c.decode(token, grantAudience)
	return completion.RoleGrant, err
}

func (c *Codec) EncodeCompletion(completion domain.RoleCompletion) (string, error) {
	return c.encode(completion.RoleGrant, completion.SessionID.String(), completionAudience)
}

func (c *Codec) DecodeCompletion(token string) (domain.RoleCompletion, error) {
	return c.decode(token, completionAudience)
}
