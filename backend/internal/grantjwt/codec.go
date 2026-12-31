package grantjwt

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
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
	Type          string              `json:"type"`
	ResourceID    domain.CompetitorID `json:"resource_id,omitempty"`
	CompetitionID string              `json:"competition_id,omitempty"`
	SessionID     string              `json:"session_id,omitempty"`
}

func (c *Codec) encodeClaims(payload claims, audience string) (string, error) {
	signer, err := jose.NewSigner(
		jose.SigningKey{
			Algorithm: jose.EdDSA,
			Key:       c.key,
		},
		(&jose.SignerOptions{}).WithType(jose.ContentType(audience+"+jwt")),
	)
	if err != nil {
		return "", errors.Wrap(err, 0)
	}
	return jwt.Signed(signer).Claims(payload).Serialize()
}

func (c *Codec) encode(grant domain.RoleGrant, sessionID string, audience string) (string, error) {
	return c.encodeClaims(claims{
		Claims: jwt.Claims{
			Issuer:    c.issuer,
			Subject:   "",
			Audience:  jwt.Audience{audience},
			NotBefore: nil,
			IssuedAt:  nil,
			Expiry:    jwt.NewNumericDate(grant.ExpiresAt),
			ID:        "",
		},
		Type: "role", ResourceID: grant.ResourceID, CompetitionID: "", SessionID: sessionID,
	}, audience)
}

func (c *Codec) decodeClaims(token, audience, operation string) (claims, error) {
	invalid := func() (claims, error) {
		return claims{}, errors.Wrap(domain.ErrInvalidGrant, 0)
	}
	if len(token) > 4096 {
		return invalid()
	}
	parsed, err := jwt.ParseSigned(token, []jose.SignatureAlgorithm{jose.EdDSA})
	if err != nil || len(parsed.Headers) != 1 ||
		parsed.Headers[0].ExtraHeaders[jose.HeaderType] != audience+"+jwt" {
		return invalid()
	}
	var payload claims
	var fields map[string]json.RawMessage
	if err := parsed.Claims(c.key.Public(), &payload, &fields); err != nil {
		return invalid()
	}
	now := time.Now()
	if payload.Expiry == nil ||
		len(payload.Audience) != 1 ||
		payload.Audience[0] != audience ||
		payload.Type != operation {
		return invalid()
	}
	switch operation {
	case "role":
		if payload.ResourceID <= 0 ||
			fields["competition_id"] != nil {
			return invalid()
		}
		if role, present := fields["role"]; present {
			var legacyRole domain.Role
			if json.Unmarshal(role, &legacyRole) != nil || legacyRole != domain.CompetitorRole {
				return invalid()
			}
		}
	case "registration":
		id, err := uuid.Parse(payload.CompetitionID)
		if err != nil || id == (domain.CompetitionID{}) || fields["role"] != nil ||
			fields["resource_id"] != nil {
			return invalid()
		}
	default:
		return invalid()
	}
	if err := payload.ValidateWithLeeway(
		jwt.Expected{
			Issuer:      c.issuer,
			Subject:     "",
			AnyAudience: nil,
			ID:          "",
			Time:        now,
		},
		0,
	); err != nil || !now.Before(payload.Expiry.Time()) {
		return invalid()
	}
	if audience == completionAudience {
		sessionID, err := uuid.Parse(payload.SessionID)
		if err != nil || sessionID == (domain.SessionID{}) {
			return invalid()
		}
	} else if fields["session_id"] != nil {
		return invalid()
	}
	return payload, nil
}

func (c *Codec) decode(token, audience string) (domain.RoleCompletion, error) {
	payload, err := c.decodeClaims(token, audience, "role")
	if err != nil {
		return domain.RoleCompletion{}, err
	}
	sessionID, _ := uuid.Parse(payload.SessionID)
	return domain.RoleCompletion{
		RoleGrant: domain.RoleGrant{
			ResourceID: payload.ResourceID,
			ExpiresAt:  payload.Expiry.Time(),
		},
		SessionID: sessionID,
	}, nil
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

func (c *Codec) encodeRegistration(grant domain.RegistrationGrant, sessionID, audience string) (string, error) {
	return c.encodeClaims(claims{
		Claims: jwt.Claims{
			Issuer:    c.issuer,
			Subject:   "",
			Audience:  jwt.Audience{audience},
			NotBefore: nil,
			IssuedAt:  nil,
			Expiry:    jwt.NewNumericDate(grant.ExpiresAt),
			ID:        "",
		},
		Type: "registration", ResourceID: 0, CompetitionID: grant.CompetitionID.String(), SessionID: sessionID,
	}, audience)
}

func (c *Codec) decodeRegistration(token, audience string) (domain.RegistrationCompletion, error) {
	payload, err := c.decodeClaims(token, audience, "registration")
	if err != nil {
		return domain.RegistrationCompletion{}, err
	}
	competitionID, _ := uuid.Parse(payload.CompetitionID)
	sessionID, _ := uuid.Parse(payload.SessionID)
	return domain.RegistrationCompletion{
		RegistrationGrant: domain.RegistrationGrant{
			CompetitionID: competitionID,
			ExpiresAt:     payload.Expiry.Time(),
		},
		SessionID: sessionID,
	}, nil
}

func (c *Codec) EncodeRegistration(grant domain.RegistrationGrant) (string, error) {
	return c.encodeRegistration(grant, "", grantAudience)
}

func (c *Codec) DecodeRegistration(token string) (domain.RegistrationGrant, error) {
	completion, err := c.decodeRegistration(token, grantAudience)
	return completion.RegistrationGrant, err
}

func (c *Codec) EncodeRegistrationCompletion(completion domain.RegistrationCompletion) (string, error) {
	return c.encodeRegistration(
		completion.RegistrationGrant,
		completion.SessionID.String(),
		completionAudience,
	)
}

func (c *Codec) DecodeRegistrationCompletion(token string) (domain.RegistrationCompletion, error) {
	return c.decodeRegistration(token, completionAudience)
}
