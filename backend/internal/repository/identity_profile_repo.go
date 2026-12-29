package repository

import (
	"context"
	"database/sql"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/roles"
	"github.com/go-errors/errors"
)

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

func (d *Database) GetIdentityProfile(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID) (domain.IdentityProfile, error) {
	record, err := d.WithTx(tx).GetIdentityProfile(ctx, identityID.String())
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
		Email:      record.Email.String,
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
			Email:      record.Email.String,
			Admin:      record.Admin,
			Organizers: make([]domain.Organizer, 0),
		})
	}
	return profiles, nil
}
