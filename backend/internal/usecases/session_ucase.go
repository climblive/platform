package usecases

import (
	"context"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

type CognitoDecoder interface {
	Decode(token string) (domain.CognitoClaims, error)
}

type sessionUseCaseRepository interface {
	domain.Transactor
	GetIdentityByCognitoUsername(ctx context.Context, tx domain.Transaction, username string) (domain.CognitoIdentity, error)
	BindCognitoSubject(ctx context.Context, tx domain.Transaction, username, subject string) error
}

type sessionIssuer interface {
	Establish(ctx context.Context, tx domain.Transaction, identity domain.Identity, previousSecret string) (domain.Session, string, error)
}

type SessionUseCase struct {
	Repo     sessionUseCaseRepository
	Decoder  CognitoDecoder
	Sessions sessionIssuer
}

func (uc *SessionUseCase) SignInCognito(ctx context.Context, token, previousSecret string) (domain.Session, string, error) {
	claims, err := uc.Decoder.Decode(token)
	if err != nil || claims.Username == "" || claims.Subject == "" {
		return domain.Session{}, "", errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	tx, err := uc.Repo.Begin()
	if err != nil {
		return domain.Session{}, "", errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	mapping, err := uc.Repo.GetIdentityByCognitoUsername(ctx, tx, claims.Username)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Session{}, "", errors.Wrap(domain.ErrIdentityImportRequired, 0)
	}
	if err != nil {
		return domain.Session{}, "", errors.Wrap(err, 0)
	}
	if mapping.Username != claims.Username ||
		(mapping.Subject != "" && mapping.Subject != claims.Subject) {
		return domain.Session{}, "", errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	if mapping.Identity.Email == "" {
		return domain.Session{}, "", errors.Wrap(domain.ErrIdentityImportRequired, 0)
	}
	if email, err := domain.NormalizeEmail(mapping.Identity.Email); err != nil || email != mapping.Identity.Email {
		return domain.Session{}, "", errors.Wrap(domain.ErrIdentityImportRequired, 0)
	}
	if mapping.Subject == "" {
		if err := uc.Repo.BindCognitoSubject(ctx, tx, claims.Username, claims.Subject); err != nil {
			return domain.Session{}, "", errors.Wrap(err, 0)
		}
	}
	session, secret, err := uc.Sessions.Establish(ctx, tx, mapping.Identity, previousSecret)
	if err != nil {
		return domain.Session{}, "", errors.Wrap(err, 0)
	}
	if err := tx.Commit(); err != nil {
		return domain.Session{}, "", errors.Wrap(err, 0)
	}
	return session, secret, nil
}
