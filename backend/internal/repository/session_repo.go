package repository

import (
	"context"
	"database/sql"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/database"
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

func (d *Database) GetSessionByHash(ctx context.Context, tx domain.Transaction, hash [32]byte) (domain.Session, error) {
	if tx == nil {
		return domain.Session{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	record, err := d.WithTx(tx).GetSessionByHash(ctx, hash[:])
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Session{}, errors.Wrap(domain.ErrNotFound, 0)
	}
	if err != nil {
		return domain.Session{}, errors.Wrap(err, 0)
	}
	return domain.Session{
		ID: uuid.MustParse(record.ID), IdentityID: uuid.MustParse(record.IdentityID), SecretHash: [32]byte(record.SecretHash),
		CreatedAt: record.CreatedAt, LastSeenAt: record.LastSeenAt, ExpiresAt: record.ExpiresAt, RevokedAt: record.RevokedAt.Time,
	}, nil
}

func (d *Database) InsertSession(ctx context.Context, tx domain.Transaction, session domain.Session) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	err := d.WithTx(tx).InsertSession(ctx, database.InsertSessionParams{
		ID: session.ID.String(), IdentityID: session.IdentityID.String(), SecretHash: session.SecretHash[:],
		CreatedAt: session.CreatedAt, LastSeenAt: session.LastSeenAt, ExpiresAt: session.ExpiresAt,
	})
	if err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}

func (d *Database) GetSessionByID(ctx context.Context, tx domain.Transaction, id domain.SessionID) (domain.Session, error) {
	if tx == nil {
		return domain.Session{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	record, err := d.WithTx(tx).GetSessionByID(ctx, id.String())
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Session{}, errors.Wrap(domain.ErrNotFound, 0)
	}
	if err != nil {
		return domain.Session{}, errors.Wrap(err, 0)
	}
	return domain.Session{
		ID: uuid.MustParse(record.ID), IdentityID: uuid.MustParse(record.IdentityID), SecretHash: [32]byte(record.SecretHash),
		CreatedAt: record.CreatedAt, LastSeenAt: record.LastSeenAt, ExpiresAt: record.ExpiresAt, RevokedAt: record.RevokedAt.Time,
	}, nil
}

func (d *Database) RenewSession(ctx context.Context, tx domain.Transaction, session domain.Session) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	err := d.WithTx(tx).RenewSession(
		ctx,
		database.RenewSessionParams{
			ID:         session.ID.String(),
			LastSeenAt: session.LastSeenAt,
			ExpiresAt:  session.ExpiresAt,
		},
	)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}

func (d *Database) RevokeSession(ctx context.Context, tx domain.Transaction, id domain.SessionID, now time.Time) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	err := d.WithTx(tx).RevokeSession(
		ctx,
		database.RevokeSessionParams{
			ID: id.String(),
			RevokedAt: sql.NullTime{
				Time:  now,
				Valid: true,
			},
		},
	)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}
