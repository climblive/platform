package repository

import (
	"context"
	"database/sql"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/database"
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/roles"
	"github.com/go-errors/errors"
)

func (d *Database) StoreIdentityProfile(ctx context.Context, tx domain.Transaction, profile domain.IdentityProfile) (domain.IdentityProfile, error) {
	if tx == nil {
		tx, err := d.Begin()
		if err != nil {
			return domain.IdentityProfile{}, errors.Wrap(err, 0)
		}
		defer tx.Rollback()
		profile, err = d.StoreIdentityProfile(ctx, tx, profile)
		if err != nil {
			return domain.IdentityProfile{}, errors.Wrap(err, 0)
		}
		if err := tx.Commit(); err != nil {
			return domain.IdentityProfile{}, errors.Wrap(err, 0)
		}
		return profile, nil
	}
	err := d.WithTx(tx).UpsertIdentityProfile(ctx, database.UpsertIdentityProfileParams{
		ID:        uuid.NewV4().String(),
		Username:  makeNullString(profile.Username),
		CreatedAt: time.Now(),
	})
	if err != nil {
		return domain.IdentityProfile{}, errors.Wrap(err, 0)
	}
	return d.GetIdentityProfileByUsername(ctx, tx, profile.Username)
}

func (d *Database) AddIdentityToOrganizer(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID, organizerID domain.OrganizerID) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	assigner := roles.Assigner{Repo: d}
	return assigner.Assign(
		ctx,
		tx,
		identityID,
		domain.OrganizerRole,
		domain.OrganizerResource(organizerID),
	)
}

func (d *Database) GetIdentityProfileByUsername(ctx context.Context, tx domain.Transaction, username string) (domain.IdentityProfile, error) {
	record, err := d.WithTx(tx).GetIdentityProfileByUsername(ctx, makeNullString(username))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.IdentityProfile{}, errors.Wrap(domain.ErrNotFound, 0)
	}
	if err != nil {
		return domain.IdentityProfile{}, errors.Wrap(err, 0)
	}
	organizers, err := d.WithTx(tx).GetOrganizersByIdentity(ctx, record.ID)
	if err != nil {
		return domain.IdentityProfile{}, errors.Wrap(err, 0)
	}
	profile := domain.IdentityProfile{
		ID:         uuid.MustParse(record.ID),
		Username:   record.Username,
		Admin:      record.Admin,
		Organizers: make([]domain.Organizer, 0, len(organizers)),
	}
	for _, organizer := range organizers {
		profile.Organizers = append(profile.Organizers, organizerToDomain(organizer))
	}
	return profile, nil
}

func (d *Database) GetIdentityProfilesByOrganizer(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) ([]domain.IdentityProfile, error) {
	records, err := d.WithTx(tx).GetIdentityProfilesByOrganizer(ctx, int32(organizerID))
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	profiles := make([]domain.IdentityProfile, 0, len(records))
	for _, record := range records {
		profiles = append(profiles, domain.IdentityProfile{
			ID:         uuid.MustParse(record.ID),
			Username:   record.Username,
			Admin:      record.Admin,
			Organizers: make([]domain.Organizer, 0),
		})
	}
	return profiles, nil
}
