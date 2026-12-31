package usecases

import (
	"context"
	"strings"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/usecases/validators"
	"github.com/go-errors/errors"
)

type ticketUseCaseRepository interface {
	domain.Transactor
	GetTicketByCode(ctx context.Context, tx domain.Transaction, code string) (domain.Ticket, error)
	LockTicketByCode(ctx context.Context, tx domain.Transaction, code string) (domain.Ticket, error)
	LockTicketsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Ticket, error)
	GetTicketsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Ticket, error)
	GetCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) (domain.Competition, error)
	LockCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) error
	StoreTicket(ctx context.Context, tx domain.Transaction, ticket domain.Ticket) error
	GetCategory(ctx context.Context, tx domain.Transaction, categoryID domain.CategoryID) (domain.Category, error)
	StoreCompetitor(ctx context.Context, tx domain.Transaction, competitor domain.Competitor) (domain.Competitor, error)
}

type roleAssigner interface {
	Assign(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID, role domain.Role, resource domain.Resource) error
}

type TicketUseCase struct {
	Repo          ticketUseCaseRepository
	Authorizer    domain.Authorizer
	CodeGenerator domain.CodeGenerator
	EventBroker   domain.EventBroker
	Roles         roleAssigner
}

func (uc *TicketUseCase) GetTicketByCode(ctx context.Context, code string) (domain.Ticket, error) {
	if len(code) != registrationCodeLength {
		return domain.Ticket{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	ticket, err := uc.Repo.GetTicketByCode(ctx, nil, strings.ToUpper(code))
	if err != nil {
		return domain.Ticket{}, errors.Wrap(err, 0)
	}
	if ticket.CompetitorID != 0 || !ticket.ClaimedAt.IsZero() {
		return domain.Ticket{}, errors.Wrap(domain.ErrAlreadyRegistered, 0)
	}
	return ticket, nil
}

func (uc *TicketUseCase) GetTicketsByCompetition(ctx context.Context, competitionID domain.CompetitionID) ([]domain.Ticket, error) {
	competition, err := uc.Repo.GetCompetition(ctx, nil, competitionID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	if err := uc.Authorizer.Authorize(
		ctx,
		domain.ManageCompetition,
		competition,
	); err != nil {
		return nil, errors.Wrap(err, 0)
	}
	tickets, err := uc.Repo.GetTicketsByCompetition(ctx, nil, competitionID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	return tickets, nil
}

func (uc *TicketUseCase) CreateTickets(ctx context.Context, competitionID domain.CompetitionID, number int) ([]domain.Ticket, error) {
	if number < 1 || number > 500 {
		return nil, errors.Wrap(domain.ErrInvalidData, 0)
	}
	competition, err := uc.Repo.GetCompetition(ctx, nil, competitionID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	if err := uc.Authorizer.Authorize(
		ctx,
		domain.ManageCompetition,
		competition,
	); err != nil {
		return nil, errors.Wrap(err, 0)
	}
	tx, err := uc.Repo.Begin()
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	if err := uc.Repo.LockCompetition(ctx, tx, competitionID); err != nil {
		return nil, errors.Wrap(err, 0)
	}
	existing, err := uc.Repo.LockTicketsByCompetition(ctx, tx, competitionID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	if number > 500-len(existing) {
		return nil, errors.Wrap(domain.ErrLimitExceeded, 0)
	}
	var lastNumber int
	for _, ticket := range existing {
		lastNumber = max(lastNumber, ticket.Number)
	}
	tickets := make([]domain.Ticket, 0, number)
	for range number {
		lastNumber++
		ticket := domain.Ticket{
			ID:               uuid.New(),
			Number:           lastNumber,
			CompetitionID:    competitionID,
			RegistrationCode: "",
			CompetitorID:     0,
			CreatedAt:        time.Now(),
			ClaimedAt:        time.Time{},
		}
		for attempt := range 10 {
			ticket.RegistrationCode = uc.CodeGenerator.Generate(registrationCodeLength)
			err = uc.Repo.StoreTicket(ctx, tx, ticket)
			if !errors.Is(err, domain.ErrDuplicate) || attempt == 9 {
				break
			}
		}
		if err != nil {
			return nil, errors.Wrap(err, 0)
		}
		tickets = append(tickets, ticket)
	}
	if err := tx.Commit(); err != nil {
		return nil, errors.Wrap(err, 0)
	}
	return tickets, nil
}

func (uc *TicketUseCase) ClaimTicket(ctx context.Context, competitionID domain.CompetitionID, code string, request domain.CompetitorRegistrationRequest) (domain.Competitor, error) {
	if len(code) != registrationCodeLength {
		return domain.Competitor{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	authentication, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	if authentication.Identity.ID == (domain.IdentityID{}) ||
		authentication.SessionID == (domain.SessionID{}) {
		return domain.Competitor{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	tx, err := uc.Repo.Begin()
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	if err := uc.Repo.LockCompetition(ctx, tx, competitionID); err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	ticket, err := uc.Repo.LockTicketByCode(ctx, tx, strings.ToUpper(code))
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	if ticket.CompetitionID != competitionID {
		return domain.Competitor{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	if ticket.CompetitorID != 0 || !ticket.ClaimedAt.IsZero() {
		return domain.Competitor{}, errors.Wrap(domain.ErrAlreadyRegistered, 0)
	}
	competition, err := uc.Repo.GetCompetition(ctx, tx, competitionID)
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	category, err := uc.Repo.GetCategory(ctx, tx, request.CategoryID)
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	if category.CompetitionID != competitionID {
		return domain.Competitor{}, errors.Wrap(domain.ErrInvalidData, 0)
	}
	if time.Now().After(category.TimeEnd.Add(competition.GracePeriod)) {
		return domain.Competitor{}, errors.Wrap(domain.ErrCompetitionEnded, 0)
	}
	competitor := domain.Competitor{
		ID:                  0,
		Ownership:           competition.Ownership,
		CompetitionID:       competitionID,
		CategoryID:          request.CategoryID,
		Name:                strings.TrimSpace(request.Name),
		Entered:             time.Now(),
		WithdrawnFromFinals: request.WithdrawnFromFinals,
		Disqualified:        false,
		ScrubbedAt:          time.Time{},
		ScrubBefore:         category.TimeEnd.Add(competition.NameRetentionTime),
		Result:              nil,
	}
	if competitor.Name == "" {
		return domain.Competitor{}, errors.Errorf("%w: %w", domain.ErrInvalidData, domain.ErrEmptyName)
	}
	if err := (validators.CompetitorValidator{}).Validate(competitor); err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	competitor, err = uc.Repo.StoreCompetitor(ctx, tx, competitor)
	if err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	if err := uc.Roles.Assign(
		ctx,
		tx,
		authentication.Identity.ID,
		domain.CompetitorRole,
		competitor,
	); err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	ticket.CompetitorID, ticket.ClaimedAt = competitor.ID, competitor.Entered
	if err := uc.Repo.StoreTicket(ctx, tx, ticket); err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	if err := tx.Commit(); err != nil {
		return domain.Competitor{}, errors.Wrap(err, 0)
	}
	competitor.Ownership.CompetitorID = &competitor.ID
	uc.EventBroker.Dispatch(competitionID, domain.CompetitorEnteredEvent{
		CompetitorID: competitor.ID,
		CategoryID:   competitor.CategoryID,
	})
	if competitor.WithdrawnFromFinals {
		uc.EventBroker.Dispatch(
			competitionID,
			domain.CompetitorWithdrewFromFinalsEvent{CompetitorID: competitor.ID},
		)
	} else {
		uc.EventBroker.Dispatch(
			competitionID,
			domain.CompetitorReenteredFinalsEvent{CompetitorID: competitor.ID},
		)
	}
	uc.EventBroker.Dispatch(competitionID, domain.CompetitorPublicInfoUpdatedEvent{
		CompetitorID:        competitor.ID,
		CategoryID:          competitor.CategoryID,
		Name:                competitor.Name,
		WithdrawnFromFinals: competitor.WithdrawnFromFinals,
		Disqualified:        competitor.Disqualified,
		ScrubbedAt:          competitor.ScrubbedAt,
	})
	return competitor, nil
}
