package usecases

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/usecases/validators"
	"github.com/go-errors/errors"
)

type organizerUseCaseRepository interface {
	domain.Transactor

	GetOrganizer(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) (domain.Organizer, error)
	StoreOrganizer(ctx context.Context, tx domain.Transaction, organizer domain.Organizer) (domain.Organizer, error)
	GetOrganizerInvitesByOrganizer(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) ([]domain.OrganizerInvite, error)
	GetOrganizerInvite(ctx context.Context, tx domain.Transaction, inviteID domain.OrganizerInviteID) (domain.OrganizerInvite, error)
	StoreOrganizerInvite(ctx context.Context, tx domain.Transaction, invite domain.OrganizerInvite) error
	DeleteOrganizerInvite(ctx context.Context, tx domain.Transaction, inviteID domain.OrganizerInviteID) error
	AddUserToOrganizer(ctx context.Context, tx domain.Transaction, userID domain.UserID, organizerID domain.OrganizerID) error
	GetOrganizerMemberIDsForUpdate(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) ([]domain.UserID, error)
	RemoveUserFromOrganizer(ctx context.Context, tx domain.Transaction, userID domain.UserID, organizerID domain.OrganizerID) error
	GetUserByUsername(ctx context.Context, tx domain.Transaction, username string) (domain.User, error)
}

type OrganizerUseCase struct {
	Authorizer    domain.Authorizer
	Repo          organizerUseCaseRepository
	UUIDGenerator domain.UUIDGenerator
}

func (uc *OrganizerUseCase) CreateOrganizer(ctx context.Context, template domain.OrganizerTemplate) (domain.Organizer, error) {
	organizer := domain.Organizer{
		ID:        0,
		Ownership: domain.OwnershipData{},
		Name:      strings.TrimSpace(template.Name),
	}
	if err := (validators.OrganizerValidator{}).Validate(organizer); err != nil {
		return domain.Organizer{}, errors.Wrap(err, 0)
	}

	authentication, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return domain.Organizer{}, errors.Wrap(err, 0)
	}

	if authentication.Username == "" {
		return domain.Organizer{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}

	user, err := uc.Repo.GetUserByUsername(ctx, nil, authentication.Username)
	if err != nil {
		return domain.Organizer{}, errors.Wrap(err, 0)
	}

	tx, err := uc.Repo.Begin()
	if err != nil {
		return domain.Organizer{}, errors.Wrap(err, 0)
	}

	organizer, err = uc.Repo.StoreOrganizer(ctx, tx, organizer)
	if err != nil {
		tx.Rollback()
		return domain.Organizer{}, errors.Wrap(err, 0)
	}

	err = uc.Repo.AddUserToOrganizer(ctx, tx, user.ID, organizer.ID)
	if err != nil {
		tx.Rollback()
		return domain.Organizer{}, errors.Wrap(err, 0)
	}

	err = tx.Commit()
	if err != nil {
		return domain.Organizer{}, errors.Wrap(err, 0)
	}

	return organizer, nil
}

func (uc *OrganizerUseCase) GetOrganizer(ctx context.Context, organizerID domain.OrganizerID) (domain.Organizer, error) {
	organizer, err := uc.Repo.GetOrganizer(ctx, nil, organizerID)
	if err != nil {
		return domain.Organizer{}, errors.Wrap(err, 0)
	}

	if _, err := uc.Authorizer.HasOwnership(ctx, organizer.Ownership); err != nil {
		return domain.Organizer{}, errors.Wrap(err, 0)
	}

	return organizer, nil
}

func (uc *OrganizerUseCase) PatchOrganizer(ctx context.Context, organizerID domain.OrganizerID, patch domain.OrganizerPatch) (domain.Organizer, error) {
	organizer, err := uc.Repo.GetOrganizer(ctx, nil, organizerID)
	if err != nil {
		return domain.Organizer{}, errors.Wrap(err, 0)
	}

	if _, err := uc.Authorizer.HasOwnership(ctx, organizer.Ownership); err != nil {
		return domain.Organizer{}, errors.Wrap(err, 0)
	}

	if patch.Name.Present {
		organizer.Name = strings.TrimSpace(patch.Name.Value)
	}

	if err := (validators.OrganizerValidator{}).Validate(organizer); err != nil {
		return domain.Organizer{}, errors.Wrap(err, 0)
	}

	organizer, err = uc.Repo.StoreOrganizer(ctx, nil, organizer)
	if err != nil {
		return domain.Organizer{}, errors.Wrap(err, 0)
	}

	return organizer, nil
}

func (uc *OrganizerUseCase) LeaveOrganizer(ctx context.Context, organizerID domain.OrganizerID) error {
	authentication, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	if authentication.Username == "" {
		return errors.Wrap(domain.ErrNotAuthenticated, 0)
	}

	user, err := uc.Repo.GetUserByUsername(ctx, nil, authentication.Username)
	if err != nil {
		return errors.Wrap(err, 0)
	}

	tx, err := uc.Repo.Begin()
	if err != nil {
		return errors.Wrap(err, 0)
	}
	defer tx.Rollback()

	memberIDs, err := uc.Repo.GetOrganizerMemberIDsForUpdate(ctx, tx, organizerID)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	if !slices.Contains(memberIDs, user.ID) {
		return errors.Wrap(domain.ErrNoOwnership, 0)
	}
	if len(memberIDs) == 1 {
		return errors.Wrap(domain.ErrLastOrganizerMember, 0)
	}

	if err := uc.Repo.RemoveUserFromOrganizer(ctx, tx, user.ID, organizerID); err != nil {
		return errors.Wrap(err, 0)
	}
	if err := tx.Commit(); err != nil {
		return errors.Wrap(err, 0)
	}

	return nil
}

func (uc *OrganizerUseCase) GetOrganizerInvitesByOrganizer(ctx context.Context, organizerID domain.OrganizerID) ([]domain.OrganizerInvite, error) {
	organizer, err := uc.Repo.GetOrganizer(ctx, nil, organizerID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}

	if _, err := uc.Authorizer.HasOwnership(ctx, organizer.Ownership); err != nil {
		return nil, errors.Wrap(err, 0)
	}

	invites, err := uc.Repo.GetOrganizerInvitesByOrganizer(ctx, nil, organizerID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}

	return invites, nil
}

func (uc *OrganizerUseCase) GetOrganizerInvite(ctx context.Context, inviteID domain.OrganizerInviteID) (domain.OrganizerInvite, error) {
	invite, err := uc.Repo.GetOrganizerInvite(ctx, nil, inviteID)
	if err != nil {
		return domain.OrganizerInvite{}, errors.Wrap(err, 0)
	}

	return invite, nil
}

func (uc *OrganizerUseCase) CreateOrganizerInvite(ctx context.Context, organizerID domain.OrganizerID) (domain.OrganizerInvite, error) {
	organizer, err := uc.Repo.GetOrganizer(ctx, nil, organizerID)
	if err != nil {
		return domain.OrganizerInvite{}, errors.Wrap(err, 0)
	}

	if _, err := uc.Authorizer.HasOwnership(ctx, organizer.Ownership); err != nil {
		return domain.OrganizerInvite{}, errors.Wrap(err, 0)
	}

	invite := domain.OrganizerInvite{
		ID:            domain.OrganizerInviteID(uc.UUIDGenerator.Generate()),
		OrganizerID:   organizerID,
		OrganizerName: "",
		ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
	}

	if err := uc.Repo.StoreOrganizerInvite(ctx, nil, invite); err != nil {
		return domain.OrganizerInvite{}, errors.Wrap(err, 0)
	}

	return invite, nil
}

func (uc *OrganizerUseCase) DeleteOrganizerInvite(ctx context.Context, inviteID domain.OrganizerInviteID) error {
	_, err := uc.Repo.GetOrganizerInvite(ctx, nil, inviteID)
	if err != nil {
		return errors.Wrap(err, 0)
	}

	err = uc.Repo.DeleteOrganizerInvite(ctx, nil, inviteID)
	if err != nil {
		return errors.Wrap(err, 0)
	}

	return nil
}

func (uc *OrganizerUseCase) AcceptOrganizerInvite(ctx context.Context, inviteID domain.OrganizerInviteID) error {
	invite, err := uc.Repo.GetOrganizerInvite(ctx, nil, inviteID)
	if err != nil {
		return errors.Wrap(err, 0)
	}

	now := time.Now()

	if now.Equal(invite.ExpiresAt) || now.After(invite.ExpiresAt) {
		return errors.Wrap(domain.ErrExpired, 0)
	}

	authentication, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return errors.Wrap(err, 0)
	}

	user, err := uc.Repo.GetUserByUsername(ctx, nil, authentication.Username)
	if err != nil {
		return errors.Wrap(err, 0)
	}

	tx, err := uc.Repo.Begin()
	if err != nil {
		return errors.Wrap(err, 0)
	}

	err = uc.Repo.AddUserToOrganizer(ctx, tx, user.ID, invite.OrganizerID)
	if err != nil {
		tx.Rollback()
		return errors.Wrap(err, 0)
	}

	err = uc.Repo.DeleteOrganizerInvite(ctx, tx, inviteID)
	if err != nil {
		tx.Rollback()
		return errors.Wrap(err, 0)
	}

	err = tx.Commit()
	if err != nil {
		return errors.Wrap(err, 0)
	}

	return nil
}
