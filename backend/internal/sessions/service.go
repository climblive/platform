package sessions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

const NamedLifetime = 7 * 24 * time.Hour
const AnonymousLifetime = 365 * 24 * time.Hour
const RenewalInterval = 24 * time.Hour

type Repository interface {
	domain.Transactor
	GetSessionByHash(ctx context.Context, tx domain.Transaction, hash [32]byte) (domain.Session, error)
	InsertSession(ctx context.Context, tx domain.Transaction, session domain.Session) error
	RenewSession(ctx context.Context, tx domain.Transaction, session domain.Session) error
	RevokeSession(ctx context.Context, tx domain.Transaction, id domain.SessionID, now time.Time) error
	GetIdentity(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (domain.Identity, error)
	InsertIdentity(ctx context.Context, tx domain.Transaction, identity domain.Identity) error
}

type Service struct {
	Repo Repository
}

func (s *Service) Anonymous(ctx context.Context, previousSecret string) (domain.Session, domain.Identity, string, error) {
	if previousSecret != "" {
		session, identity, _, err := s.Resolve(ctx, previousSecret)
		if err == nil {
			return session, identity, previousSecret, nil
		}
		if !errors.Is(err, domain.ErrNotAuthenticated) {
			return domain.Session{}, domain.Identity{}, "", err
		}
	}
	tx, err := s.Repo.Begin()
	if err != nil {
		return domain.Session{}, domain.Identity{}, "", errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	identity := domain.Identity{
		ID:        uuid.NewV4(),
		Email:     "",
		CreatedAt: time.Now().UTC().Truncate(time.Second),
	}
	if err := s.Repo.InsertIdentity(ctx, tx, identity); err != nil {
		return domain.Session{}, domain.Identity{}, "", errors.Wrap(err, 0)
	}
	session, secret, err := s.Establish(ctx, tx, identity, previousSecret)
	if err != nil {
		return domain.Session{}, domain.Identity{}, "", err
	}
	if err := tx.Commit(); err != nil {
		return domain.Session{}, domain.Identity{}, "", errors.Wrap(err, 0)
	}
	return session, identity, secret, nil
}

func Hash(secret string) ([32]byte, error) {
	if len(secret) != 43 {
		return [32]byte{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(secret)
	if err != nil || len(decoded) != 32 {
		return [32]byte{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	return sha256.Sum256([]byte(secret)), nil
}

func lifetime(identity domain.Identity) time.Duration {
	if identity.Email != "" {
		return NamedLifetime
	}
	return AnonymousLifetime
}

func (s *Service) Resolve(ctx context.Context, secret string) (domain.Session, domain.Identity, bool, error) {
	hash, err := Hash(secret)
	if err != nil {
		return domain.Session{}, domain.Identity{}, false, err
	}
	tx, err := s.Repo.Begin()
	if err != nil {
		return domain.Session{}, domain.Identity{}, false, errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	session, err := s.Repo.GetSessionByHash(ctx, tx, hash)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Session{}, domain.Identity{}, false, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	if err != nil {
		return domain.Session{}, domain.Identity{}, false, errors.Wrap(err, 0)
	}
	now := time.Now()
	if !session.RevokedAt.IsZero() || !now.Before(session.ExpiresAt) {
		return domain.Session{}, domain.Identity{}, false, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	identity, err := s.Repo.GetIdentity(ctx, tx, session.IdentityID)
	if err != nil {
		return domain.Session{}, domain.Identity{}, false, errors.Wrap(err, 0)
	}
	renew := !now.Before(session.LastSeenAt.Add(RenewalInterval))
	if renew {
		session.LastSeenAt = now.UTC().Truncate(time.Second)
		session.ExpiresAt = session.LastSeenAt.Add(lifetime(identity))
		if err := s.Repo.RenewSession(ctx, tx, session); err != nil {
			return domain.Session{}, domain.Identity{}, false, errors.Wrap(err, 0)
		}
	}
	if err := tx.Commit(); err != nil {
		return domain.Session{}, domain.Identity{}, false, errors.Wrap(err, 0)
	}
	return session, identity, renew, nil
}

func (s *Service) Establish(ctx context.Context, tx domain.Transaction, identity domain.Identity, previousSecret string) (domain.Session, string, error) {
	if tx == nil || identity.ID == (domain.IdentityID{}) {
		return domain.Session{}, "", errors.Wrap(domain.ErrInvalidData, 0)
	}
	if err := s.revoke(ctx, tx, previousSecret); err != nil {
		return domain.Session{}, "", err
	}
	var random [32]byte
	_, _ = rand.Read(random[:])
	secret := base64.RawURLEncoding.EncodeToString(random[:])
	now := time.Now().UTC().Truncate(time.Second)
	session := domain.Session{
		ID: uuid.NewV4(), IdentityID: identity.ID, SecretHash: sha256.Sum256([]byte(secret)),
		CreatedAt: now, LastSeenAt: now, ExpiresAt: now.Add(lifetime(identity)), RevokedAt: time.Time{},
	}
	if err := s.Repo.InsertSession(ctx, tx, session); err != nil {
		return domain.Session{}, "", errors.Wrap(err, 0)
	}
	return session, secret, nil
}

func (s *Service) revoke(ctx context.Context, tx domain.Transaction, secret string) error {
	hash, err := Hash(secret)
	if err != nil {
		return nil
	}
	session, err := s.Repo.GetSessionByHash(ctx, tx, hash)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return errors.Wrap(err, 0)
	}
	if err := s.Repo.RevokeSession(ctx, tx, session.ID, time.Now()); err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}

func (s *Service) Logout(ctx context.Context, secret string) error {
	tx, err := s.Repo.Begin()
	if err != nil {
		return errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	if err := s.revoke(ctx, tx, secret); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}
