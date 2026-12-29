package grants

import (
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

const RecoveryLifetime = 2 * time.Minute
const RoleCompletionLifetime = 5 * time.Minute

type Codec interface {
	EncodeRole(domain.RoleGrant) (string, error)
	DecodeRole(string) (domain.RoleGrant, error)
	EncodeCompletion(domain.RoleCompletion) (string, error)
	DecodeCompletion(string) (domain.RoleCompletion, error)
}

type Service struct {
	Codec Codec
}

func (s *Service) IssueRole(resourceID domain.CompetitorID) (domain.SignedToken, error) {
	if resourceID <= 0 {
		return domain.SignedToken{}, errors.Wrap(domain.ErrInvalidGrant, 0)
	}
	now := time.Now().UTC().Truncate(time.Second)
	grant := domain.RoleGrant{
		ResourceID: resourceID,
		ExpiresAt:  now.Add(RecoveryLifetime),
	}
	token, err := s.Codec.EncodeRole(grant)
	if err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	return domain.SignedToken{Token: token, ExpiresAt: grant.ExpiresAt}, nil
}

func (s *Service) ReadRole(token string) (domain.RoleGrant, error) {
	return s.Codec.DecodeRole(token)
}

func (s *Service) ExchangeRole(grant domain.RoleGrant, sessionID domain.SessionID) (domain.SignedToken, error) {
	if grant.ResourceID <= 0 ||
		!time.Now().Before(grant.ExpiresAt) ||
		sessionID == (domain.SessionID{}) {
		return domain.SignedToken{}, errors.Wrap(domain.ErrInvalidGrant, 0)
	}
	now := time.Now().UTC().Truncate(time.Second)
	grant.ExpiresAt = now.Add(RoleCompletionLifetime)
	token, err := s.Codec.EncodeCompletion(domain.RoleCompletion{
		RoleGrant: grant,
		SessionID: sessionID,
	})
	if err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	return domain.SignedToken{Token: token, ExpiresAt: grant.ExpiresAt}, nil
}

func (s *Service) ReadCompletion(token string) (domain.RoleCompletion, error) {
	return s.Codec.DecodeCompletion(token)
}
