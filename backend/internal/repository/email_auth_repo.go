package repository

import (
	"context"
	"database/sql"
	"uuid"

	"github.com/climblive/platform/backend/internal/database"
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

func (d *Database) LockEmailAuthLimit(ctx context.Context, tx domain.Transaction, key [32]byte) (domain.EmailAuthLimit, error) {
	if tx == nil {
		return domain.EmailAuthLimit{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	q := d.WithTx(tx)
	if err := q.EnsureEmailAuthLimit(ctx, key[:]); err != nil {
		return domain.EmailAuthLimit{}, errors.Wrap(err, 0)
	}
	r, err := q.LockEmailAuthLimit(ctx, key[:])
	if err != nil {
		return domain.EmailAuthLimit{}, errors.Wrap(err, 0)
	}
	return domain.EmailAuthLimit{
		Key:          key,
		WindowStart:  r.WindowStart,
		Issued:       int(r.Issued),
		Verified:     int(r.Verified),
		LastIssuedAt: r.LastIssuedAt.Time,
	}, nil
}

func (d *Database) StoreEmailAuthLimit(ctx context.Context, tx domain.Transaction, limit domain.EmailAuthLimit) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	if err := d.WithTx(tx).StoreEmailAuthLimit(
		ctx,
		database.StoreEmailAuthLimitParams{
			RateKey:      limit.Key[:],
			WindowStart:  limit.WindowStart,
			Issued:       int32(limit.Issued),
			Verified:     int32(limit.Verified),
			LastIssuedAt: makeNullTime(limit.LastIssuedAt),
		},
	); err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}

func (d *Database) InsertEmailChallenge(ctx context.Context, tx domain.Transaction, c domain.EmailChallenge) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	if err := d.WithTx(tx).InsertEmailChallenge(
		ctx,
		database.InsertEmailChallengeParams{
			ID:          c.ID.String(),
			Email:       c.Email,
			CodeHash:    c.CodeHash[:],
			ContextHash: c.ContextHash[:],
			CreatedAt:   c.CreatedAt,
			ExpiresAt:   c.ExpiresAt,
		},
	); err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}

func (d *Database) GetEmailChallenge(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (domain.EmailChallenge, error) {
	if tx == nil {
		return domain.EmailChallenge{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	r, err := d.WithTx(tx).GetEmailChallenge(ctx, id.String())
	if errors.Is(err, sql.ErrNoRows) {
		return domain.EmailChallenge{}, errors.Wrap(domain.ErrNotFound, 0)
	}
	if err != nil {
		return domain.EmailChallenge{}, errors.Wrap(err, 0)
	}
	return domain.EmailChallenge{
		ID:             uuid.MustParse(r.ID),
		Email:          r.Email,
		CodeHash:       [32]byte(r.CodeHash),
		ContextHash:    [32]byte(r.ContextHash),
		CreatedAt:      r.CreatedAt,
		ExpiresAt:      r.ExpiresAt,
		FailedAttempts: int(r.FailedAttempts),
		ConsumedAt:     r.ConsumedAt.Time,
	}, nil
}

func (d *Database) UpdateEmailChallenge(ctx context.Context, tx domain.Transaction, c domain.EmailChallenge) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	if err := d.WithTx(tx).UpdateEmailChallenge(
		ctx,
		database.UpdateEmailChallengeParams{
			ID:             c.ID.String(),
			FailedAttempts: int32(c.FailedAttempts),
			ConsumedAt:     makeNullTime(c.ConsumedAt),
		},
	); err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}
