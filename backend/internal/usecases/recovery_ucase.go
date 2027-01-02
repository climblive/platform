package usecases

import (
	"context"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

type recoveryRepository interface {
	domain.Transactor
	GetCompetitor(context.Context, domain.Transaction, domain.CompetitorID) (domain.Competitor, error)
	GetCompetition(context.Context, domain.Transaction, domain.CompetitionID) (domain.Competition, error)
	LockCompetition(context.Context, domain.Transaction, domain.CompetitionID) error
	GetSessionByID(context.Context, domain.Transaction, domain.SessionID) (domain.Session, error)
	GetCompetitorAssociations(context.Context, domain.Transaction, domain.CompetitorID) ([]domain.CompetitorAssociation, error)
	RevokeCompetitorAssociation(context.Context, domain.Transaction, domain.CompetitorID, domain.IdentityID) error
}

type roleGrants interface {
	IssueRole(domain.CompetitorID) (domain.SignedToken, error)
	ReadRole(string) (domain.RoleGrant, error)
	ExchangeRole(domain.RoleGrant, domain.SessionID) (domain.SignedToken, error)
	ReadCompletion(string) (domain.RoleCompletion, error)
}

type anonymousSessions interface {
	Anonymous(context.Context, string) (domain.Session, domain.Identity, string, error)
}

type RecoveryUseCase struct {
	Repo        recoveryRepository
	Authorizer  domain.Authorizer
	Grants      roleGrants
	Sessions    anonymousSessions
	Roles       roleAssigner
	EventBroker domain.EventBroker
}

func (uc *RecoveryUseCase) Issue(ctx context.Context, competitorID domain.CompetitorID) (domain.SignedToken, error) {
	competitor, err := uc.Repo.GetCompetitor(ctx, nil, competitorID)
	if err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	if err := uc.Authorizer.Authorize(
		ctx,
		domain.ManageCompetition,
		competitor,
	); err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	auth, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	if auth.Identity.ID == (domain.IdentityID{}) ||
		auth.SessionID == (domain.SessionID{}) {
		return domain.SignedToken{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	return uc.Grants.IssueRole(competitor.ID)
}

func (uc *RecoveryUseCase) Exchange(ctx context.Context, token, previousSecret string) (domain.RecoveryConfirmation, domain.Session, string, error) {
	grant, err := uc.Grants.ReadRole(token)
	if err != nil {
		return domain.RecoveryConfirmation{}, domain.Session{}, "", errors.Wrap(err, 0)
	}
	competitor, err := uc.Repo.GetCompetitor(ctx, nil, grant.ResourceID)
	if err != nil {
		return domain.RecoveryConfirmation{}, domain.Session{}, "", errors.Wrap(err, 0)
	}
	competition, err := uc.Repo.GetCompetition(ctx, nil, competitor.CompetitionID)
	if err != nil {
		return domain.RecoveryConfirmation{}, domain.Session{}, "", errors.Wrap(err, 0)
	}
	session, identity, secret, err := uc.Sessions.Anonymous(ctx, previousSecret)
	if err != nil {
		return domain.RecoveryConfirmation{}, domain.Session{}, "", errors.Wrap(err, 0)
	}
	completion, err := uc.Grants.ExchangeRole(grant, session.ID)
	if err != nil {
		return domain.RecoveryConfirmation{}, domain.Session{}, "", errors.Wrap(err, 0)
	}
	return domain.RecoveryConfirmation{
		Completion: completion, CompetitorID: competitor.ID, CompetitorName: competitor.Name,
		CompetitionID: competition.ID, CompetitionName: competition.Name, Identity: identity,
	}, session, secret, nil
}

func (uc *RecoveryUseCase) Complete(ctx context.Context, token string, confirmed bool) (domain.Competitor, error) {
	if !confirmed {
		return domain.Competitor{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	completion, err := uc.Grants.ReadCompletion(token)
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	auth, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	if auth.Identity.ID == (domain.IdentityID{}) ||
		auth.SessionID == (domain.SessionID{}) ||
		completion.SessionID != auth.SessionID {
		return domain.Competitor{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	competitor, err := uc.Repo.GetCompetitor(ctx, nil, completion.ResourceID)
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	tx, err := uc.Repo.Begin()
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	if err := uc.Repo.LockCompetition(ctx, tx, competitor.CompetitionID); err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	competitor, err = uc.Repo.GetCompetitor(ctx, tx, completion.ResourceID)
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	session, err := uc.Repo.GetSessionByID(ctx, tx, auth.SessionID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Competitor{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	if session.IdentityID != auth.Identity.ID || !session.RevokedAt.IsZero() ||
		!time.Now().Before(session.ExpiresAt) {
		return domain.Competitor{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	if !time.Now().Before(completion.ExpiresAt) {
		return domain.Competitor{}, errors.Wrap(domain.ErrInvalidGrant, 0)
	}
	if err := uc.Roles.Assign(ctx, tx, auth.Identity.ID, domain.CompetitorRole, competitor); err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	if err := tx.Commit(); err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	uc.EventBroker.Dispatch(competitor.CompetitionID, domain.CompetitorAccessUpdatedEvent{CompetitorID: competitor.ID, Granted: true})
	return competitor, nil
}

func (uc *RecoveryUseCase) ListAssociations(ctx context.Context, competitorID domain.CompetitorID) ([]domain.CompetitorAssociation, error) {
	competitor, err := uc.Repo.GetCompetitor(ctx, nil, competitorID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	if err := uc.Authorizer.Authorize(
		ctx,
		domain.ManageCompetition,
		competitor,
	); err != nil {
		return nil, errors.Wrap(err, 0)
	}
	return uc.Repo.GetCompetitorAssociations(ctx, nil, competitor.ID)
}

func (uc *RecoveryUseCase) RevokeAssociation(ctx context.Context, competitorID domain.CompetitorID, identityID domain.IdentityID) error {
	competitor, err := uc.Repo.GetCompetitor(ctx, nil, competitorID)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	if err := uc.Authorizer.Authorize(
		ctx,
		domain.ManageCompetition,
		competitor,
	); err != nil {
		return errors.Wrap(err, 0)
	}
	tx, err := uc.Repo.Begin()
	if err != nil {
		return errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	if err := uc.Repo.LockCompetition(ctx, tx, competitor.CompetitionID); err != nil {
		return errors.Wrap(err, 0)
	}
	if err := uc.Repo.RevokeCompetitorAssociation(ctx, tx, competitor.ID, identityID); err != nil {
		return errors.Wrap(err, 0)
	}
	if err := tx.Commit(); err != nil {
		return errors.Wrap(err, 0)
	}
	uc.EventBroker.Dispatch(competitor.CompetitionID, domain.CompetitorAccessUpdatedEvent{CompetitorID: competitor.ID, Granted: false})
	return nil
}
