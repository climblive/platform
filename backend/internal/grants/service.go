package grants

import (
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

const RecoveryLifetime = 2 * time.Minute
const RoleCompletionLifetime = 5 * time.Minute
const RegistrationLifetime = 30 * time.Second
const RegistrationCompletionLifetime = 15 * time.Minute

type Codec interface {
	EncodeRole(domain.RoleGrant) (string, error)
	DecodeRole(string) (domain.RoleGrant, error)
	EncodeCompletion(domain.RoleCompletion) (string, error)
	DecodeCompletion(string) (domain.RoleCompletion, error)
	EncodeRegistration(domain.RegistrationGrant) (string, error)
	DecodeRegistration(string) (domain.RegistrationGrant, error)
	EncodeRegistrationCompletion(domain.RegistrationCompletion) (string, error)
	DecodeRegistrationCompletion(string) (domain.RegistrationCompletion, error)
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

func (s *Service) IssueRegistration(competitionID domain.CompetitionID) (domain.SignedToken, error) {
	if competitionID == (domain.CompetitionID{}) {
		return domain.SignedToken{}, errors.Wrap(domain.ErrInvalidGrant, 0)
	}
	now := time.Now().UTC().Truncate(time.Second)
	grant := domain.RegistrationGrant{
		CompetitionID: competitionID,
		ExpiresAt:     now.Add(RegistrationLifetime),
	}
	token, err := s.Codec.EncodeRegistration(grant)
	if err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	return domain.SignedToken{Token: token, ExpiresAt: grant.ExpiresAt}, nil
}

func (s *Service) ReadRegistration(token string) (domain.RegistrationGrant, error) {
	return s.Codec.DecodeRegistration(token)
}

func (s *Service) ExchangeRegistration(grant domain.RegistrationGrant, sessionID domain.SessionID) (domain.SignedToken, error) {
	if grant.CompetitionID == (domain.CompetitionID{}) ||
		!time.Now().Before(grant.ExpiresAt) ||
		sessionID == (domain.SessionID{}) {
		return domain.SignedToken{}, errors.Wrap(domain.ErrInvalidGrant, 0)
	}
	now := time.Now().UTC().Truncate(time.Second)
	grant.ExpiresAt = now.Add(RegistrationCompletionLifetime)
	token, err := s.Codec.EncodeRegistrationCompletion(domain.RegistrationCompletion{
		RegistrationGrant: grant,
		SessionID:         sessionID,
	})
	if err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	return domain.SignedToken{Token: token, ExpiresAt: grant.ExpiresAt}, nil
}

func (s *Service) ReadRegistrationCompletion(token string) (domain.RegistrationCompletion, error) {
	return s.Codec.DecodeRegistrationCompletion(token)
}
