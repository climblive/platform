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

func deviceError(err error) error {
	if err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}

func pairingToDomain(r database.DevicePairing, err error) (domain.DevicePairing, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.DevicePairing{}, errors.Wrap(domain.ErrNotFound, 0)
	}
	if err != nil {
		return domain.DevicePairing{}, errors.Wrap(err, 0)
	}
	return domain.DevicePairing{
		SessionID:  uuid.MustParse(r.SessionID),
		CodeHash:   [32]byte(r.CodeHash),
		CreatedAt:  r.CreatedAt,
		ExpiresAt:  r.ExpiresAt,
		ConsumedAt: r.ConsumedAt.Time,
		Name:       r.Name,
	}, nil
}

func (d *Database) GetDevicePairing(ctx context.Context, tx domain.Transaction, id domain.SessionID) (domain.DevicePairing, error) {
	if tx != nil {
		return pairingToDomain(d.WithTx(tx).LockDevicePairing(ctx, id.String()))
	}
	return pairingToDomain(d.WithTx(tx).GetDevicePairing(ctx, id.String()))
}

func (d *Database) FindDevicePairing(ctx context.Context, tx domain.Transaction, hash [32]byte) (domain.DevicePairing, error) {
	if tx == nil {
		return domain.DevicePairing{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	return pairingToDomain(d.WithTx(tx).FindDevicePairing(ctx, hash[:]))
}

func (d *Database) InsertDevicePairing(ctx context.Context, tx domain.Transaction, p domain.DevicePairing) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	return deviceError(d.WithTx(tx).InsertDevicePairing(
		ctx,
		database.InsertDevicePairingParams{
			SessionID: p.SessionID.String(),
			CodeHash:  p.CodeHash[:],
			CreatedAt: p.CreatedAt,
			ExpiresAt: p.ExpiresAt,
		},
	))
}

func (d *Database) UpdateDevicePairing(ctx context.Context, tx domain.Transaction, p domain.DevicePairing) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	return deviceError(d.WithTx(tx).UpdateDevicePairing(
		ctx,
		database.UpdateDevicePairingParams{
			SessionID:  p.SessionID.String(),
			CodeHash:   p.CodeHash[:],
			ExpiresAt:  p.ExpiresAt,
			ConsumedAt: makeNullTime(p.ConsumedAt),
			Name:       p.Name,
		},
	))
}

func (d *Database) HasPersonalAccess(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (bool, error) {
	allowed, err := d.WithTx(tx).HasPersonalAccess(
		ctx,
		database.HasPersonalAccessParams{IdentityID: id.String()},
	)
	return allowed.Bool, deviceError(err)
}

func (d *Database) HasIdentityRegistrationGranter(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID, competitionID domain.CompetitionID) (bool, error) {
	allowed, err := d.WithTx(tx).HasIdentityRegistrationGranter(
		ctx,
		database.HasIdentityRegistrationGranterParams{
			IdentityID:    identityID.String(),
			CompetitionID: competitionID.String(),
			Now:           time.Now().UTC(),
		},
	)
	return allowed, deviceError(err)
}

func (d *Database) AssignIdentityRegistrationGranter(ctx context.Context, tx domain.Transaction, a domain.IdentityRegistrationGranter) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	return deviceError(d.WithTx(tx).AssignIdentityRegistrationGranter(
		ctx,
		database.AssignIdentityRegistrationGranterParams{
			IdentityID:    a.IdentityID.String(),
			CompetitionID: a.CompetitionID.String(),
			CreatedAt:     a.CreatedAt,
			ExpiresAt:     a.ExpiresAt,
			RevokedAt:     makeNullTime(a.RevokedAt),
		},
	))
}

func (d *Database) GetRegistrationGranters(ctx context.Context, tx domain.Transaction, id domain.CompetitionID) ([]domain.IdentityRegistrationGranter, error) {
	records, err := d.WithTx(tx).GetRegistrationGranters(ctx, id.String())
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	result := make([]domain.IdentityRegistrationGranter, 0, len(records))
	for _, r := range records {
		result = append(
			result,
			domain.IdentityRegistrationGranter{
				IdentityID:    uuid.MustParse(r.IdentityID),
				CompetitionID: uuid.MustParse(r.CompetitionID),
				CreatedAt:     r.CreatedAt,
				ExpiresAt:     r.ExpiresAt,
				RevokedAt:     r.RevokedAt.Time,
			},
		)
	}
	return result, nil
}

func (d *Database) GetRegistrationDevices(ctx context.Context, tx domain.Transaction, id domain.CompetitionID) ([]domain.RegistrationDevice, error) {
	records, err := d.WithTx(tx).GetRegistrationDevices(ctx, id.String())
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	result := make([]domain.RegistrationDevice, 0, len(records))
	for _, r := range records {
		result = append(
			result,
			domain.RegistrationDevice{
				IdentityID:      uuid.MustParse(r.IdentityID),
				CompetitionID:   uuid.MustParse(r.CompetitionID),
				CompetitionName: "",
				Name:            r.Name,
				CreatedAt:       r.CreatedAt,
				ExpiresAt:       r.ExpiresAt,
				RevokedAt:       r.RevokedAt.Time,
				Active:          !r.SessionRevokedAt.Valid && time.Now().Before(r.SessionExpiresAt),
			},
		)
	}
	return result, nil
}

func (d *Database) GetSessionRegistrationDevices(ctx context.Context, tx domain.Transaction, id domain.SessionID) ([]domain.RegistrationDevice, error) {
	records, err := d.WithTx(tx).GetSessionRegistrationDevices(ctx, id.String())
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	result := make([]domain.RegistrationDevice, 0, len(records))
	for _, r := range records {
		result = append(
			result,
			domain.RegistrationDevice{
				IdentityID:      uuid.MustParse(r.IdentityID),
				CompetitionID:   uuid.MustParse(r.CompetitionID),
				CompetitionName: "",
				Name:            r.Name,
				CreatedAt:       r.CreatedAt,
				ExpiresAt:       r.ExpiresAt,
				RevokedAt:       r.RevokedAt.Time,
				Active:          !r.SessionRevokedAt.Valid && time.Now().Before(r.SessionExpiresAt),
			},
		)
	}
	return result, nil
}

func (d *Database) RenameRegistrationDevice(ctx context.Context, tx domain.Transaction, id domain.IdentityID, name string) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	return deviceError(d.WithTx(tx).RenameRegistrationDevice(
		ctx,
		database.RenameRegistrationDeviceParams{
			Name:       name,
			IdentityID: id.String(),
		},
	))
}

func (d *Database) RevokeRegistrationDevice(ctx context.Context, tx domain.Transaction, id domain.IdentityID, competitionID domain.CompetitionID) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	return deviceError(d.WithTx(tx).RevokeRegistrationDevice(
		ctx,
		database.RevokeRegistrationDeviceParams{
			IdentityID:    id.String(),
			CompetitionID: competitionID.String(),
			RevokedAt:     makeNullTime(time.Now().UTC()),
		},
	))
}
