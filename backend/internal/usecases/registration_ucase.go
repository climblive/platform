package usecases

import (
	"context"
	"strings"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/usecases/validators"
	"github.com/go-errors/errors"
)

const registeredCompetitorLimit = 500
const RegistrationRotationInterval = 5 * time.Second
const RegistrationStreamLifetime = 5 * time.Minute

type competitorCreationRepository interface {
	GetCategory(context.Context, domain.Transaction, domain.CategoryID) (domain.Category, error)
	StoreCompetitor(context.Context, domain.Transaction, domain.Competitor) (domain.Competitor, error)
}

func createRegisteredCompetitor(ctx context.Context, tx domain.Transaction, repo competitorCreationRepository, roles roleAssigner, competition domain.Competition, identityID domain.IdentityID, request domain.CompetitorRegistrationRequest) (domain.Competitor, error) {
	if competition.RegisteredCompetitors >= registeredCompetitorLimit {
		return domain.Competitor{}, errors.Wrap(domain.ErrCompetitionFull, 0)
	}
	if !competition.ArchivedAt.IsZero() {
		return domain.Competitor{}, errors.Wrap(domain.ErrArchived, 0)
	}
	if request.CategoryID <= 0 {
		return domain.Competitor{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	category, err := repo.GetCategory(ctx, tx, request.CategoryID)
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	if category.CompetitionID != competition.ID {
		return domain.Competitor{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	if time.Now().After(category.TimeEnd.Add(competition.GracePeriod)) {
		return domain.Competitor{}, errors.Wrap(domain.ErrCompetitionEnded, 0)
	}
	competitor := domain.Competitor{
		ID: 0, Disqualified: false, ScrubbedAt: time.Time{}, Result: nil,
		Ownership: competition.Ownership, CompetitionID: competition.ID, CategoryID: request.CategoryID,
		Name: strings.TrimSpace(request.Name), Entered: time.Now(), WithdrawnFromFinals: request.WithdrawnFromFinals,
		ScrubBefore: category.TimeEnd.Add(competition.NameRetentionTime),
	}
	if competitor.Name == "" {
		return domain.Competitor{}, errors.Errorf("%w: %w", domain.ErrInvalidData, domain.ErrEmptyName)
	}
	if err := (validators.CompetitorValidator{}).Validate(competitor); err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	competitor, err = repo.StoreCompetitor(ctx, tx, competitor)
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	if err := roles.Assign(ctx, tx, identityID, domain.CompetitorRole, competitor); err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	return competitor, nil
}

type registrationRepository interface {
	domain.Transactor
	BeginContext(context.Context) (domain.Transaction, error)
	competitorCreationRepository
	GetCompetition(context.Context, domain.Transaction, domain.CompetitionID) (domain.Competition, error)
	LockCompetition(context.Context, domain.Transaction, domain.CompetitionID) error
	GetSessionByID(context.Context, domain.Transaction, domain.SessionID) (domain.Session, error)
}

type registrationGrants interface {
	IssueRegistration(domain.CompetitionID) (domain.SignedToken, error)
	ReadRegistration(string) (domain.RegistrationGrant, error)
	ExchangeRegistration(domain.RegistrationGrant, domain.SessionID) (domain.SignedToken, error)
	ReadRegistrationCompletion(string) (domain.RegistrationCompletion, error)
}

type RegistrationUseCase struct {
	Repo        registrationRepository
	Authorizer  domain.Authorizer
	Grants      registrationGrants
	Sessions    anonymousSessions
	Roles       roleAssigner
	EventBroker domain.EventBroker
}

func (uc *RegistrationUseCase) Issue(ctx context.Context, competitionID domain.CompetitionID) (domain.SignedToken, error) {
	auth, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	if auth.Identity.ID == (domain.IdentityID{}) ||
		auth.SessionID == (domain.SessionID{}) {
		return domain.SignedToken{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	tx, err := uc.Repo.BeginContext(ctx)
	if err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	session, err := uc.Repo.GetSessionByID(ctx, tx, auth.SessionID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.SignedToken{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	if err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	if session.IdentityID != auth.Identity.ID || !session.RevokedAt.IsZero() ||
		!time.Now().Before(session.ExpiresAt) {
		return domain.SignedToken{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	competition, err := uc.Repo.GetCompetition(ctx, nil, competitionID)
	if err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	if err := uc.Authorizer.Authorize(
		ctx,
		domain.GrantRegistration,
		competition,
	); err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	if !time.Now().Before(session.ExpiresAt) {
		return domain.SignedToken{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	if err := ctx.Err(); err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	grant, err := uc.Grants.IssueRegistration(competition.ID)
	if err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	if err := tx.Commit(); err != nil {
		return domain.SignedToken{}, errors.Wrap(err, 0)
	}
	return grant, nil
}

func (uc *RegistrationUseCase) Stream(ctx context.Context, competitionID domain.CompetitionID, send func(domain.SignedToken) error) error {
	ctx, cancel := context.WithTimeout(ctx, RegistrationStreamLifetime)
	defer cancel()
	deadline, _ := ctx.Deadline()
	ticker := time.NewTicker(RegistrationRotationInterval)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !time.Now().Before(deadline) {
			return context.DeadlineExceeded
		}
		grant, err := uc.Issue(ctx, competitionID)
		if err != nil {
			return err
		}
		if err := send(grant); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (uc *RegistrationUseCase) Exchange(ctx context.Context, token, previousSecret string) (domain.RegistrationConfirmation, domain.Session, string, error) {
	grant, err := uc.Grants.ReadRegistration(token)
	if err != nil {
		return domain.RegistrationConfirmation{}, domain.Session{}, "", errors.Wrap(err, 0)
	}
	competition, err := uc.Repo.GetCompetition(ctx, nil, grant.CompetitionID)
	if err != nil {
		return domain.RegistrationConfirmation{}, domain.Session{}, "", errors.Wrap(err, 0)
	}
	session, identity, secret, err := uc.Sessions.Anonymous(ctx, previousSecret)
	if err != nil {
		return domain.RegistrationConfirmation{}, domain.Session{}, "", errors.Wrap(err, 0)
	}
	completion, err := uc.Grants.ExchangeRegistration(grant, session.ID)
	if err != nil {
		return domain.RegistrationConfirmation{}, domain.Session{}, "", errors.Wrap(err, 0)
	}
	return domain.RegistrationConfirmation{
		Completion:      completion,
		CompetitionID:   competition.ID,
		CompetitionName: competition.Name,
		Identity:        identity,
	}, session, secret, nil
}

func (uc *RegistrationUseCase) Complete(ctx context.Context, token string, request domain.CompetitorRegistrationRequest) (domain.Competitor, error) {
	completion, err := uc.Grants.ReadRegistrationCompletion(token)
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
	tx, err := uc.Repo.Begin()
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	if err := uc.Repo.LockCompetition(ctx, tx, completion.CompetitionID); err != nil {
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
	competition, err := uc.Repo.GetCompetition(ctx, tx, completion.CompetitionID)
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	competitor, err := createRegisteredCompetitor(
		ctx,
		tx,
		uc.Repo,
		uc.Roles,
		competition,
		auth.Identity.ID,
		request,
	)
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	if !time.Now().Before(session.ExpiresAt) {
		return domain.Competitor{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	if !time.Now().Before(completion.ExpiresAt) {
		return domain.Competitor{}, errors.Wrap(domain.ErrInvalidGrant, 0)
	}
	if err := tx.Commit(); err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	competitor.Ownership.CompetitorID = &competitor.ID
	dispatchRegistration(uc.EventBroker, competitor)
	return competitor, nil
}
