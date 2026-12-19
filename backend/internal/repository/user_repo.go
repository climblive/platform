package repository

import (
	"context"
	"database/sql"

	"github.com/climblive/platform/backend/internal/database"
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

func (d *Database) StoreUser(ctx context.Context, tx domain.Transaction, user domain.User) (domain.User, error) {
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

	return user, nil
}

func (d *Database) AddUserToOrganizer(ctx context.Context, tx domain.Transaction, userID domain.UserID, organizerID domain.OrganizerID) error {
	params := database.AddUserToOrganizerParams{
		UserID:      int32(userID),
		OrganizerID: int32(organizerID),
	}

	err := d.WithTx(tx).AddUserToOrganizer(ctx, params)

	if err != nil {
		return errors.Wrap(err, 0)
	}

	return nil
}

func (d *Database) GetUserByUsername(ctx context.Context, tx domain.Transaction, username string) (domain.User, error) {
	record, err := d.WithTx(tx).GetUserByUsername(ctx, username)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return domain.User{}, errors.Wrap(domain.ErrNotFound, 0)
	case err != nil:
		return domain.User{}, errors.Wrap(err, 0)
	}

	organizers, err := d.WithTx(tx).GetOrganizersByUser(ctx, record.ID)
	if err != nil {
		return domain.User{}, errors.Wrap(err, 0)
	}

	user := userToDomain(record)
	for _, organizer := range organizers {
		user.Organizers = append(user.Organizers, organizerToDomain(organizer))
	}

	return user, nil
}

func (d *Database) GetOrganizerMemberIDsForUpdate(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) ([]domain.UserID, error) {
	records, err := d.WithTx(tx).GetOrganizerMemberIDsForUpdate(ctx, int32(organizerID))
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}

	memberIDs := make([]domain.UserID, 0, len(records))
	for _, id := range records {
		memberIDs = append(memberIDs, domain.UserID(id))
	}

	return memberIDs, nil
}

func (d *Database) RemoveUserFromOrganizer(ctx context.Context, tx domain.Transaction, userID domain.UserID, organizerID domain.OrganizerID) error {
	params := database.RemoveUserFromOrganizerParams{
		UserID:      int32(userID),
		OrganizerID: int32(organizerID),
	}

	if err := d.WithTx(tx).RemoveUserFromOrganizer(ctx, params); err != nil {
		return errors.Wrap(err, 0)
	}

	return nil
}

func (d *Database) GetUsersByOrganizer(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) ([]domain.User, error) {
	records, err := d.WithTx(tx).GetUsersByOrganizer(ctx, int32(organizerID))
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}

	users := make([]domain.User, 0)

	for _, record := range records {
		users = append(users, userToDomain(record))
	}

	return users, nil
}
