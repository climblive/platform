package usecases

import (
	"context"
	"strings"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/usecases/validators"
	"github.com/climblive/platform/backend/internal/utils"
	"github.com/go-errors/errors"
	"github.com/microcosm-cc/bluemonday"
)

const maxCompetitionsPerWeek = 10

type competitionUseCaseRepository interface {
	domain.Transactor

	GetCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) (domain.Competition, error)
	GetAllCompetitions(ctx context.Context, tx domain.Transaction) ([]domain.Competition, error)
	GetCompetitionsByIdentity(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID) ([]domain.Competition, error)
	GetIdentityProfile(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID) (domain.IdentityProfile, error)
	GetCompetitorsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Competitor, error)
	GetCompetitionsByOrganizer(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) ([]domain.Competition, error)
	GetOrganizer(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) (domain.Organizer, error)
	StoreCompetition(ctx context.Context, tx domain.Transaction, competition domain.Competition) (domain.Competition, error)
	GetCategoriesByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Category, error)
	StoreCategory(ctx context.Context, tx domain.Transaction, category domain.Category) (domain.Category, error)
	GetProblemsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Problem, error)
	StoreProblem(ctx context.Context, tx domain.Transaction, problem domain.Problem) (domain.Problem, error)
	DeleteCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) error
	DeleteProblem(ctx context.Context, tx domain.Transaction, problemID domain.ProblemID) error
	DeleteCategory(ctx context.Context, tx domain.Transaction, categoryID domain.CategoryID) error
	DeleteCompetitor(ctx context.Context, tx domain.Transaction, competitorID domain.CompetitorID) error
	StoreCompetitor(ctx context.Context, tx domain.Transaction, competitor domain.Competitor) (domain.Competitor, error)
	GetRafflesByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Raffle, error)
	DeleteRaffle(ctx context.Context, tx domain.Transaction, raffleID domain.RaffleID) error
	StoreRaffle(ctx context.Context, tx domain.Transaction, raffle domain.Raffle) (domain.Raffle, error)
	GetRaffleWinners(ctx context.Context, tx domain.Transaction, raffleID domain.RaffleID) ([]domain.RaffleWinner, error)
	DeleteRaffleWinner(ctx context.Context, tx domain.Transaction, raffleWinnerID domain.RaffleWinnerID) error
	StoreRaffleWinner(ctx context.Context, tx domain.Transaction, winner domain.RaffleWinner) (domain.RaffleWinner, error)
	GetTicksByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Tick, error)
	DeleteTick(ctx context.Context, tx domain.Transaction, tickID domain.TickID) error
	StoreTick(ctx context.Context, tx domain.Transaction, tick domain.Tick) (domain.Tick, error)
	StoreResult(ctx context.Context, tx domain.Transaction, result domain.Result) error
	LockCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) error
	LockTicketsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Ticket, error)
	DeleteTicketsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) error
	StoreTicket(ctx context.Context, tx domain.Transaction, ticket domain.Ticket) error
	GetIdentityCompetitorsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.IdentityCompetitor, error)
	AssignIdentityCompetitor(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID, competitionID domain.CompetitionID, competitorID domain.CompetitorID) error
	GetRegistrationGranters(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.IdentityRegistrationGranter, error)
	AssignIdentityRegistrationGranter(ctx context.Context, tx domain.Transaction, association domain.IdentityRegistrationGranter) error
}

type CompetitionUseCase struct {
	Authorizer         domain.Authorizer
	Repo               competitionUseCaseRepository
	ResultKeeper       domain.ResultKeeper
	ScoreEngineManager scoreEngineManager
	EventBroker        domain.EventBroker
	UUIDGenerator      domain.UUIDGenerator
}

var sanitizationPolicy = bluemonday.UGCPolicy()

func (uc *CompetitionUseCase) GetCompetition(ctx context.Context, competitionID domain.CompetitionID) (domain.Competition, error) {
	competition, err := uc.Repo.GetCompetition(ctx, nil, competitionID)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	return competition, nil
}

func (uc *CompetitionUseCase) GetCompetitionsByIdentity(ctx context.Context, identityID domain.IdentityID) ([]domain.Competition, error) {
	authentication, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}

	if authentication.Identity.ID == (domain.IdentityID{}) || authentication.Identity.Email == "" {
		return nil, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}

	profile, err := uc.Repo.GetIdentityProfile(ctx, nil, authentication.Identity.ID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}

	if profile.ID != identityID {
		return nil, errors.Wrap(domain.ErrNotAuthorized, 0)
	}

	var competitions []domain.Competition
	if profile.Admin {
		competitions, err = uc.Repo.GetAllCompetitions(ctx, nil)
	} else {
		competitions, err = uc.Repo.GetCompetitionsByIdentity(ctx, nil, identityID)
	}
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}

	return competitions, nil
}

func (uc *CompetitionUseCase) GetScoreboard(ctx context.Context, competitionID domain.CompetitionID) ([]domain.ScoreboardEntry, error) {
	competitors, err := uc.Repo.GetCompetitorsByCompetition(ctx, nil, competitionID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}

	entries := make([]domain.ScoreboardEntry, 0)

	for _, competitor := range competitors {
		if competitor.CategoryID == 0 {
			continue
		}

		entry := domain.ScoreboardEntry{
			CompetitorID:        competitor.ID,
			CategoryID:          competitor.CategoryID,
			Name:                competitor.Name,
			WithdrawnFromFinals: competitor.WithdrawnFromFinals,
			Disqualified:        competitor.Disqualified,
			ScrubbedAt:          competitor.ScrubbedAt,
			Result:              competitor.Result,
		}

		if result, err := uc.ResultKeeper.GetResult(competitor.ID); err == nil {
			entry.Result = &result
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func (uc *CompetitionUseCase) PatchCompetition(ctx context.Context, competitionID domain.CompetitionID, patch domain.CompetitionPatch) (domain.Competition, error) {
	var mty domain.Competition

	competition, err := uc.Repo.GetCompetition(ctx, nil, competitionID)
	if err != nil {
		return mty, errors.Wrap(err, 0)
	}

	err = uc.Authorizer.Authorize(ctx, domain.ManageCompetition, competition)
	if err != nil {
		return mty, errors.Wrap(err, 0)
	}

	if !competition.ArchivedAt.IsZero() {
		return mty, errors.Wrap(domain.ErrArchived, 0)
	}

	rulesUpdateEventBaseline := domain.RulesUpdatedEvent{
		CompetitionID:      competition.ID,
		QualifyingProblems: competition.QualifyingProblems,
		Finalists:          competition.Finalists,
		UsePoints:          competition.UsePoints,
		PooledPoints:       competition.PooledPoints,
		MaxAttempts:        competition.MaxAttempts,
		PointDeduction:     competition.PointDeduction,
	}

	if patch.Location.Present {
		competition.Location = strings.TrimSpace(patch.Location.Value)
	}

	if patch.Country.Present {
		competition.Country = strings.TrimSpace(patch.Country.Value)
	}

	if patch.Name.Present {
		competition.Name = strings.TrimSpace(patch.Name.Value)
	}

	if patch.Description.Present {
		competition.Description = strings.TrimSpace(patch.Description.Value)
	}

	if patch.QualifyingProblems.Present {
		competition.QualifyingProblems = patch.QualifyingProblems.Value
	}

	if patch.Finalists.Present {
		competition.Finalists = patch.Finalists.Value
	}

	if patch.UsePoints.Present {
		competition.UsePoints = patch.UsePoints.Value
	}

	if patch.PooledPoints.Present {
		competition.PooledPoints = patch.PooledPoints.Value
	}

	if patch.MaxAttempts.Present {
		competition.MaxAttempts = patch.MaxAttempts.Value
	}

	if patch.PointDeduction.Present {
		competition.PointDeduction = patch.PointDeduction.Value
	}

	if patch.Info.Present {
		competition.Info = sanitizationPolicy.Sanitize(patch.Info.Value)
	}

	if patch.GracePeriod.Present {
		competition.GracePeriod = patch.GracePeriod.Value
	}

	if err := (validators.CompetitionValidator{}).Validate(competition); err != nil {
		return mty, errors.Wrap(err, 0)
	}

	if _, err = uc.Repo.StoreCompetition(ctx, nil, competition); err != nil {
		return mty, errors.Wrap(err, 0)
	}

	event := domain.RulesUpdatedEvent{
		CompetitionID:      competition.ID,
		QualifyingProblems: competition.QualifyingProblems,
		Finalists:          competition.Finalists,
		UsePoints:          competition.UsePoints,
		PooledPoints:       competition.PooledPoints,
		MaxAttempts:        competition.MaxAttempts,
		PointDeduction:     competition.PointDeduction,
	}

	if event != rulesUpdateEventBaseline {
		uc.EventBroker.Dispatch(competitionID, event)
	}

	return competition, nil
}

func (uc *CompetitionUseCase) ArchiveCompetition(ctx context.Context, competitionID domain.CompetitionID) (domain.Competition, error) {
	competition, err := uc.Repo.GetCompetition(ctx, nil, competitionID)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	if err = uc.Authorizer.Authorize(
		ctx,
		domain.ManageCompetition,
		competition,
	); err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	competition.ArchivedAt = time.Now()

	engines, err := uc.ScoreEngineManager.ListScoreEnginesByCompetition(ctx, competitionID)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	for _, engine := range engines {
		if err = uc.ScoreEngineManager.StopScoreEngine(ctx, engine.InstanceID); err != nil {
			return domain.Competition{}, errors.Wrap(err, 0)
		}
	}

	competition, err = uc.Repo.StoreCompetition(ctx, nil, competition)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	return competition, nil
}

func (uc *CompetitionUseCase) RestoreCompetition(ctx context.Context, competitionID domain.CompetitionID) (domain.Competition, error) {
	competition, err := uc.Repo.GetCompetition(ctx, nil, competitionID)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	if err = uc.Authorizer.Authorize(
		ctx,
		domain.ManageCompetition,
		competition,
	); err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	competition.ArchivedAt = time.Time{}

	competition, err = uc.Repo.StoreCompetition(ctx, nil, competition)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	return competition, nil
}

func (uc *CompetitionUseCase) CreateCompetition(ctx context.Context, organizerID domain.OrganizerID, tmpl domain.CompetitionTemplate) (domain.Competition, error) {
	organizer, err := uc.Repo.GetOrganizer(ctx, nil, organizerID)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	if err := uc.Authorizer.Authorize(
		ctx,
		domain.ManageOrganizer,
		organizer,
	); err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	if err := uc.checkCreationQuota(ctx, organizerID); err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	createdBy, err := uc.getCreatorIdentityID(ctx)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	competition := domain.Competition{
		ID: uc.UUIDGenerator.Generate(),
		Ownership: domain.OwnershipData{
			OrganizerID:  organizerID,
			CompetitorID: nil,
		},
		ArchivedAt:            time.Time{},
		TimeBegin:             time.Time{},
		TimeEnd:               time.Time{},
		RegisteredCompetitors: 0,
		Location:              strings.TrimSpace(tmpl.Location),
		Country:               strings.TrimSpace(tmpl.Country),
		Name:                  strings.TrimSpace(tmpl.Name),
		Description:           strings.TrimSpace(tmpl.Description),
		QualifyingProblems:    tmpl.QualifyingProblems,
		Finalists:             tmpl.Finalists,
		UsePoints:             tmpl.UsePoints,
		PooledPoints:          tmpl.PooledPoints,
		MaxAttempts:           tmpl.MaxAttempts,
		PointDeduction:        tmpl.PointDeduction,
		Info:                  sanitizationPolicy.Sanitize(tmpl.Info),
		GracePeriod:           tmpl.GracePeriod,
		NameRetentionTime:     tmpl.NameRetentionTime,
		Created:               time.Now(),
		CreatedBy:             createdBy,
		DuplicatedFrom:        domain.CompetitionID{},
	}

	if err := (validators.CompetitionValidator{}).Validate(competition); err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	competition, err = uc.Repo.StoreCompetition(ctx, nil, competition)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	return competition, nil
}

func (uc *CompetitionUseCase) DuplicateCompetition(ctx context.Context, competitionID domain.CompetitionID, request domain.CompetitionDuplicationRequest) (domain.Competition, error) {
	competition, err := uc.Repo.GetCompetition(ctx, nil, competitionID)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	if err := uc.Authorizer.Authorize(
		ctx,
		domain.ManageCompetition,
		competition,
	); err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	if !competition.ArchivedAt.IsZero() {
		return domain.Competition{}, errors.Wrap(domain.ErrArchived, 0)
	}

	if err := uc.checkCreationQuota(ctx, competition.Ownership.OrganizerID); err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	createdBy, err := uc.getCreatorIdentityID(ctx)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	duplicatedCompetition := competition
	duplicatedCompetition.ID = uc.UUIDGenerator.Generate()
	const suffix = " (Copy)"
	duplicatedCompetition.Name = utils.TruncateString(competition.Name, 64-len(suffix)) + suffix
	duplicatedCompetition.Created = time.Now()
	duplicatedCompetition.CreatedBy = createdBy
	duplicatedCompetition.DuplicatedFrom = competitionID
	duplicatedCompetition.NameRetentionTime = request.NameRetentionTime

	if err := (validators.CompetitionValidator{}).Validate(duplicatedCompetition); err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	var categories []domain.Category
	if request.IncludeCategories {
		categories, err = uc.Repo.GetCategoriesByCompetition(ctx, nil, competitionID)
		if err != nil {
			return domain.Competition{}, errors.Wrap(err, 0)
		}
	}

	var problems []domain.Problem
	if request.IncludeProblems {
		problems, err = uc.Repo.GetProblemsByCompetition(ctx, nil, competitionID)
		if err != nil {
			return domain.Competition{}, errors.Wrap(err, 0)
		}
	}

	tx, err := uc.Repo.Begin()
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	duplicate := func() (domain.Competition, error) {
		createdCompetition, err := uc.Repo.StoreCompetition(ctx, tx, duplicatedCompetition)
		if err != nil {
			return domain.Competition{}, err
		}

		for _, category := range categories {
			category.ID = 0
			category.CompetitionID = createdCompetition.ID

			_, err = uc.Repo.StoreCategory(ctx, tx, category)
			if err != nil {
				return domain.Competition{}, err
			}
		}

		for _, problem := range problems {
			problem.ID = 0
			problem.CompetitionID = createdCompetition.ID

			_, err = uc.Repo.StoreProblem(ctx, tx, problem)
			if err != nil {
				return domain.Competition{}, err
			}
		}

		return createdCompetition, nil
	}

	createdCompetition, err := duplicate()
	if err != nil {
		tx.Rollback()
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	err = tx.Commit()
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	return createdCompetition, nil
}

func (uc *CompetitionUseCase) getCreatorIdentityID(ctx context.Context) (domain.IdentityID, error) {
	authentication, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return domain.IdentityID{}, errors.Wrap(err, 0)
	}

	if authentication.Identity.ID == (domain.IdentityID{}) || authentication.Identity.Email == "" {
		return domain.IdentityID{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}

	profile, err := uc.Repo.GetIdentityProfile(ctx, nil, authentication.Identity.ID)
	if err != nil {
		return domain.IdentityID{}, errors.Wrap(err, 0)
	}

	return profile.ID, nil
}

func (uc *CompetitionUseCase) checkCreationQuota(ctx context.Context, organizerID domain.OrganizerID) error {
	if uc.Authorizer.Authorize(ctx, domain.ManagePlatform, domain.PlatformResource{}) == nil {
		return nil
	}

	competitions, err := uc.Repo.GetCompetitionsByOrganizer(ctx, nil, organizerID)
	if err != nil {
		return errors.Wrap(err, 0)
	}

	oneWeekAgo := time.Now().Add(-7 * 24 * time.Hour)
	recentCount := 0
	for _, competition := range competitions {
		if competition.ArchivedAt.IsZero() && competition.Created.After(oneWeekAgo) {
			recentCount++
		}
	}

	if recentCount >= maxCompetitionsPerWeek {
		return errors.Wrap(domain.ErrLimitExceeded, 0)
	}

	return nil
}

func (uc *CompetitionUseCase) TransferCompetition(ctx context.Context, competitionID domain.CompetitionID, newOrganizerID domain.OrganizerID) (domain.Competition, error) {
	competition, err := uc.Repo.GetCompetition(ctx, nil, competitionID)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	if !competition.ArchivedAt.IsZero() {
		return domain.Competition{}, errors.Wrap(domain.ErrArchived, 0)
	}

	if err := uc.Authorizer.Authorize(
		ctx,
		domain.ManageCompetition,
		competition,
	); err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	newOrganizer, err := uc.Repo.GetOrganizer(ctx, nil, newOrganizerID)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	if err := uc.Authorizer.Authorize(
		ctx,
		domain.ManageOrganizer,
		newOrganizer,
	); err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	categories, err := uc.Repo.GetCategoriesByCompetition(ctx, nil, competitionID)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	problems, err := uc.Repo.GetProblemsByCompetition(ctx, nil, competitionID)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	raffles, err := uc.Repo.GetRafflesByCompetition(ctx, nil, competitionID)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	allRaffleWinners := make([]domain.RaffleWinner, 0)

	for _, raffle := range raffles {
		winners, err := uc.Repo.GetRaffleWinners(ctx, nil, raffle.ID)
		if err != nil {
			return domain.Competition{}, errors.Wrap(err, 0)
		}

		allRaffleWinners = append(allRaffleWinners, winners...)
	}

	ticks, err := uc.Repo.GetTicksByCompetition(ctx, nil, competitionID)
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	tx, err := uc.Repo.Begin()
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	if err := uc.Repo.LockCompetition(ctx, tx, competitionID); err != nil {
		tx.Rollback()
		return domain.Competition{}, errors.Wrap(err, 0)
	}
	competitors, err := uc.Repo.GetCompetitorsByCompetition(ctx, tx, competitionID)
	if err != nil {
		tx.Rollback()
		return domain.Competition{}, errors.Wrap(err, 0)
	}
	associations, err := uc.Repo.GetIdentityCompetitorsByCompetition(ctx, tx, competitionID)
	if err != nil {
		tx.Rollback()
		return domain.Competition{}, errors.Wrap(err, 0)
	}
	tickets, err := uc.Repo.LockTicketsByCompetition(ctx, tx, competitionID)
	if err != nil {
		tx.Rollback()
		return domain.Competition{}, errors.Wrap(err, 0)
	}
	granters, err := uc.Repo.GetRegistrationGranters(ctx, tx, competitionID)
	if err != nil {
		tx.Rollback()
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	purge := func() error {
		if err := uc.Repo.DeleteTicketsByCompetition(ctx, tx, competitionID); err != nil {
			return err
		}
		for _, tick := range ticks {
			err = uc.Repo.DeleteTick(ctx, tx, tick.ID)
			if err != nil {
				return err
			}
		}

		for _, winner := range allRaffleWinners {
			err = uc.Repo.DeleteRaffleWinner(ctx, tx, winner.ID)
			if err != nil {
				return err
			}
		}

		for _, raffle := range raffles {
			err = uc.Repo.DeleteRaffle(ctx, tx, raffle.ID)
			if err != nil {
				return err
			}
		}

		for _, competitor := range competitors {
			err = uc.Repo.DeleteCompetitor(ctx, tx, competitor.ID)
			if err != nil {
				return err
			}
		}

		for _, problem := range problems {
			err = uc.Repo.DeleteProblem(ctx, tx, problem.ID)
			if err != nil {
				return err
			}
		}

		for _, category := range categories {
			err = uc.Repo.DeleteCategory(ctx, tx, category.ID)
			if err != nil {
				return err
			}
		}

		err := uc.Repo.DeleteCompetition(ctx, tx, competitionID)
		if err != nil {
			return err
		}

		return nil
	}

	recreate := func() error {
		_, err := uc.Repo.StoreCompetition(ctx, tx, competition)
		if err != nil {
			return err
		}
		for _, association := range granters {
			if err := uc.Repo.AssignIdentityRegistrationGranter(ctx, tx, association); err != nil {
				return err
			}
		}

		for _, category := range categories {
			_, err = uc.Repo.StoreCategory(ctx, tx, category)
			if err != nil {
				return err
			}
		}

		for _, problem := range problems {
			_, err = uc.Repo.StoreProblem(ctx, tx, problem)
			if err != nil {
				return err
			}
		}

		for _, competitor := range competitors {
			_, err = uc.Repo.StoreCompetitor(ctx, tx, competitor)
			if err != nil {
				return err
			}

			result := competitor.Result
			if result == nil {
				continue
			}

			err := uc.Repo.StoreResult(ctx, tx, *result)
			if err != nil {
				return err
			}
		}

		for _, ticket := range tickets {
			if err := uc.Repo.StoreTicket(ctx, tx, ticket); err != nil {
				return err
			}
		}
		for _, association := range associations {
			if err := uc.Repo.AssignIdentityCompetitor(
				ctx,
				tx,
				association.IdentityID,
				association.CompetitionID,
				association.CompetitorID,
			); err != nil {
				return err
			}
		}

		for _, raffle := range raffles {
			_, err = uc.Repo.StoreRaffle(ctx, tx, raffle)
			if err != nil {
				return err
			}
		}

		for _, winner := range allRaffleWinners {
			_, err = uc.Repo.StoreRaffleWinner(ctx, tx, winner)
			if err != nil {
				return err
			}
		}

		for _, tick := range ticks {
			tick.Revision++
			_, err = uc.Repo.StoreTick(ctx, tx, tick)
			if err != nil {
				return err
			}
		}

		return nil
	}

	err = purge()
	if err != nil {
		tx.Rollback()
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	competition.Ownership.OrganizerID = newOrganizerID

	for index := range categories {
		categories[index].Ownership.OrganizerID = newOrganizerID
	}

	for index := range problems {
		problems[index].Ownership.OrganizerID = newOrganizerID
	}

	for index := range competitors {
		competitors[index].Ownership.OrganizerID = newOrganizerID
	}

	for index := range raffles {
		raffles[index].Ownership.OrganizerID = newOrganizerID
	}

	for index := range allRaffleWinners {
		allRaffleWinners[index].Ownership.OrganizerID = newOrganizerID
	}

	for index := range ticks {
		ticks[index].Ownership.OrganizerID = newOrganizerID
	}

	err = recreate()
	if err != nil {
		tx.Rollback()
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	err = tx.Commit()
	if err != nil {
		return domain.Competition{}, errors.Wrap(err, 0)
	}

	return competition, nil
}
