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

func (d *Database) StoreUser(ctx context.Context, tx domain.Transaction, user domain.User) (domain.User, error) {
	if tx == nil {
		tx, err := d.Begin()
		if err != nil {
			return domain.User{}, errors.Wrap(err, 0)
		}
		defer tx.Rollback()
		user, err = d.StoreUser(ctx, tx, user)
		if err != nil {
			return domain.User{}, errors.Wrap(err, 0)
		}
		if err := tx.Commit(); err != nil {
			return domain.User{}, errors.Wrap(err, 0)
		}
		return user, nil
	}
	params := database.UpsertUserParams{
		ID:       int32(user.ID),
		Username: user.Username,
		Admin:    user.Admin,
	}

	insertID, err := d.WithTx(tx).UpsertUser(ctx, params)
	if err != nil {
		return domain.User{}, errors.Wrap(err, 0)
	}

	user.ID = domain.UserID(insertID)
	_, err = d.WithTx(tx).GetLegacyIdentity(ctx, int32(user.ID))
	switch {
	case errors.Is(err, sql.ErrNoRows):
		identity := domain.Identity{ID: uuid.NewV4(), Email: "", CreatedAt: time.Now()}
		if err := d.InsertIdentity(ctx, tx, identity); err != nil {
			return domain.User{}, errors.Wrap(err, 0)
		}
		if err := d.WithTx(tx).BindLegacyIdentity(ctx, database.BindLegacyIdentityParams{UserID: int32(user.ID), IdentityID: identity.ID.String()}); err != nil {
			return domain.User{}, errors.Wrap(err, 0)
		}
		if err := d.WithTx(tx).BindCognitoIdentity(ctx, database.BindCognitoIdentityParams{IdentityID: identity.ID.String(), Username: user.Username}); err != nil {
			return domain.User{}, errors.Wrap(err, 0)
		}
	case err != nil:
		return domain.User{}, errors.Wrap(err, 0)
	}

	return user, nil
}

func (d *Database) AddUserToOrganizer(ctx context.Context, tx domain.Transaction, userID domain.UserID, organizerID domain.OrganizerID) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	identityID, err := d.WithTx(tx).GetLegacyIdentity(ctx, int32(userID))
	if err != nil {
		return errors.Wrap(err, 0)
	}
	assigner := roles.Assigner{Repo: d}
	if err := assigner.Assign(ctx, tx, uuid.MustParse(identityID), domain.OrganizerRole, domain.OrganizerResource(organizerID)); err != nil {
		return errors.Wrap(err, 0)
	}
	params := database.AddUserToOrganizerParams{
		UserID:      int32(userID),
		OrganizerID: int32(organizerID),
	}

	err = d.WithTx(tx).AddUserToOrganizer(ctx, params)

	if err != nil {
		return errors.Wrap(err, 0)
	}

	return nil
}

func (d *Database) GetUserByUsername(ctx context.Context, tx domain.Transaction, username string) (domain.User, error) {
	record, err := d.WithTx(tx).GetUserByUsername(ctx, username)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, errors.Wrap(domain.ErrNotFound, 0)
	}
	if err != nil {
		return domain.User{}, errors.Wrap(err, 0)
	}

	organizers, err := d.WithTx(tx).GetOrganizersByIdentity(ctx, record.IdentityID)
	if err != nil {
		return domain.User{}, errors.Wrap(err, 0)
	}
	user := domain.User{
		ID:         domain.UserID(record.ID),
		Username:   record.Username,
		Admin:      record.Admin,
		Organizers: make([]domain.Organizer, 0, len(organizers)),
	}
	for _, organizer := range organizers {
		user.Organizers = append(user.Organizers, organizerToDomain(organizer))
	}
	return user, nil
}

func (d *Database) GetUsersByOrganizer(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) ([]domain.User, error) {
	records, err := d.WithTx(tx).GetUsersByOrganizer(ctx, int32(organizerID))
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}

	users := make([]domain.User, 0)

	for _, record := range records {
		users = append(users, domain.User{
			ID:         domain.UserID(record.ID),
			Username:   record.Username,
			Admin:      record.Admin,
			Organizers: make([]domain.Organizer, 0),
		})
	}

	return users, nil
}
