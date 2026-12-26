package repository

import (
	"context"
	"database/sql"
	"uuid"

	"github.com/climblive/platform/backend/internal/database"
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

func identityToDomain(record database.Identity) domain.Identity {
	return domain.Identity{
		ID:        uuid.MustParse(record.ID),
		Email:     record.Email.String,
		CreatedAt: record.CreatedAt,
	}
}

func (d *Database) GetIdentity(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (domain.Identity, error) {
	record, err := d.WithTx(tx).GetIdentity(ctx, id.String())
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Identity{}, errors.Wrap(domain.ErrNotFound, 0)
	}
	if err != nil {
		return domain.Identity{}, errors.Wrap(err, 0)
	}
	return identityToDomain(record), nil
}

func (d *Database) GetCompetitorAssociations(ctx context.Context, tx domain.Transaction, competitorID domain.CompetitorID) ([]domain.CompetitorAssociation, error) {
	records, err := d.WithTx(tx).GetCompetitorAssociations(ctx, int32(competitorID))
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	associations := make([]domain.CompetitorAssociation, 0, len(records))
	for _, record := range records {
		associations = append(associations, domain.CompetitorAssociation{IdentityID: uuid.MustParse(record.ID), Email: record.Email.String})
	}
	return associations, nil
}

func (d *Database) RevokeCompetitorAssociation(ctx context.Context, tx domain.Transaction, competitorID domain.CompetitorID, identityID domain.IdentityID) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	if err := d.WithTx(tx).RevokeCompetitorAssociation(ctx, database.RevokeCompetitorAssociationParams{CompetitorID: int32(competitorID), IdentityID: identityID.String()}); err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}

func (d *Database) GetIdentityByEmail(ctx context.Context, tx domain.Transaction, email string) (domain.Identity, error) {
	email, err := domain.NormalizeEmail(email)
	if err != nil {
		return domain.Identity{}, errors.Wrap(err, 0)
	}
	record, err := d.WithTx(tx).GetIdentityByEmail(ctx, makeNullString(email))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Identity{}, errors.Wrap(domain.ErrNotFound, 0)
	}
	if err != nil {
		return domain.Identity{}, errors.Wrap(err, 0)
	}
	return identityToDomain(record), nil
}

func (d *Database) InsertIdentity(ctx context.Context, tx domain.Transaction, identity domain.Identity) error {
	if identity.ID == (domain.IdentityID{}) {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	if identity.Email != "" {
		email, err := domain.NormalizeEmail(identity.Email)
		if err != nil || email != identity.Email {
			return errors.Wrap(domain.ErrInvalidData, 0)
		}
	}
	if err := d.WithTx(tx).InsertIdentity(ctx, database.InsertIdentityParams{
		ID:        identity.ID.String(),
		Email:     makeNullString(identity.Email),
		CreatedAt: identity.CreatedAt,
	}); err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}

func (d *Database) GetIdentityByCognitoUsername(ctx context.Context, tx domain.Transaction, username string) (domain.CognitoIdentity, error) {
	if tx == nil {
		return domain.CognitoIdentity{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	record, err := d.WithTx(tx).GetIdentityByCognitoUsername(ctx, username)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.CognitoIdentity{}, errors.Wrap(domain.ErrNotFound, 0)
	}
	if err != nil {
		return domain.CognitoIdentity{}, errors.Wrap(err, 0)
	}
	return domain.CognitoIdentity{
		Identity: identityToDomain(record.Identity),
		Username: record.Username,
		Subject:  record.Subject.String,
	}, nil
}

func (d *Database) BindCognitoSubject(ctx context.Context, tx domain.Transaction, username, subject string) error {
	if tx == nil || subject == "" {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	count, err := d.WithTx(tx).BindCognitoSubject(ctx, database.BindCognitoSubjectParams{Username: username, Subject: makeNullString(subject)})
	if err != nil {
		return errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	if count != 1 {
		return errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	return nil
}

func (d *Database) GetUsernameByIdentity(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (string, error) {
	username, err := d.WithTx(tx).GetUsernameByIdentity(ctx, id.String())
	if errors.Is(err, sql.ErrNoRows) {
		return "", errors.Wrap(domain.ErrNotFound, 0)
	}
	if err != nil {
		return "", errors.Wrap(err, 0)
	}
	return username, nil
}

func (d *Database) HasIdentityAdmin(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (bool, error) {
	allowed, err := d.WithTx(tx).HasIdentityAdmin(ctx, id.String())
	if err != nil {
		return false, errors.Wrap(err, 0)
	}
	return allowed, nil
}

func (d *Database) HasIdentityOrganizer(ctx context.Context, tx domain.Transaction, id domain.IdentityID, organizerID domain.OrganizerID) (bool, error) {
	allowed, err := d.WithTx(tx).HasIdentityOrganizer(ctx, database.HasIdentityOrganizerParams{IdentityID: id.String(), OrganizerID: int32(organizerID)})
	if err != nil {
		return false, errors.Wrap(err, 0)
	}
	return allowed, nil
}

func (d *Database) HasIdentityCompetitor(ctx context.Context, tx domain.Transaction, id domain.IdentityID, competitorID domain.CompetitorID) (bool, error) {
	allowed, err := d.WithTx(tx).HasIdentityCompetitor(ctx, database.HasIdentityCompetitorParams{IdentityID: id.String(), CompetitorID: int32(competitorID)})
	if err != nil {
		return false, errors.Wrap(err, 0)
	}
	return allowed, nil
}

func (d *Database) GetIdentityCompetitorsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.IdentityCompetitor, error) {
	if tx == nil {
		return nil, errors.Wrap(domain.ErrInvalidData, 0)
	}
	records, err := d.WithTx(tx).GetIdentityCompetitorsByCompetition(ctx, competitionID.String())
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	associations := make([]domain.IdentityCompetitor, 0, len(records))
	for _, record := range records {
		associations = append(associations, domain.IdentityCompetitor{IdentityID: uuid.MustParse(record.IdentityID), CompetitionID: uuid.MustParse(record.CompetitionID), CompetitorID: domain.CompetitorID(record.CompetitorID)})
	}
	return associations, nil
}

func (d *Database) AssignIdentityCompetitor(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID, competitionID domain.CompetitionID, competitorID domain.CompetitorID) error {
	if tx == nil {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	err := d.WithTx(tx).AssignIdentityCompetitor(ctx, database.AssignIdentityCompetitorParams{
		IdentityID:    identityID.String(),
		CompetitionID: competitionID.String(),
		CompetitorID:  int32(competitorID),
	})
	if err != nil {
		return errors.Wrap(err, 0)
	}
	existing, err := d.WithTx(tx).GetIdentityCompetitor(ctx, database.GetIdentityCompetitorParams{
		IdentityID:    identityID.String(),
		CompetitionID: competitionID.String(),
	})
	if err != nil {
		return errors.Wrap(err, 0)
	}
	if existing != int32(competitorID) {
		return errors.Wrap(domain.ErrAlreadyRegistered, 0)
	}
	return nil
}

func (d *Database) AssignIdentityOrganizer(ctx context.Context, tx domain.Transaction, identity domain.Identity, organizerID domain.OrganizerID) error {
	if tx == nil || identity.Email == "" {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	if err := d.WithTx(tx).AssignIdentityOrganizer(ctx, database.AssignIdentityOrganizerParams{
		IdentityID:    identity.ID.String(),
		OrganizerID:   int32(organizerID),
		VerifiedEmail: identity.Email,
	}); err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}

func (d *Database) AssignIdentityAdmin(ctx context.Context, tx domain.Transaction, identity domain.Identity) error {
	if tx == nil || identity.Email == "" {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	if err := d.WithTx(tx).AssignIdentityAdmin(ctx, database.AssignIdentityAdminParams{
		IdentityID:    identity.ID.String(),
		VerifiedEmail: identity.Email,
	}); err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}
