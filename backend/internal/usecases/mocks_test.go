package usecases_test

import (
	"context"
	"time"

	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
	"github.com/stretchr/testify/mock"
)

var errMock = errors.New("mock error")

type transactionMock struct {
	mock.Mock
}

func (m *transactionMock) Commit() error {
	args := m.Called()
	return args.Error(0)
}

func (m *transactionMock) Rollback() {
	m.Called()
}

type codeGeneratorMock struct {
	mock.Mock
}

func (m *codeGeneratorMock) Generate(length int) string {
	args := m.Called(length)
	return args.Get(0).(string)
}

type repositoryMock struct {
	mock.Mock
}

func (m *repositoryMock) GetRegistrationGranters(ctx context.Context, tx domain.Transaction, id domain.CompetitionID) ([]domain.IdentityRegistrationGranter, error) {
	args := m.Called(ctx, tx, id)
	return args.Get(0).([]domain.IdentityRegistrationGranter), args.Error(1)
}

func (m *repositoryMock) AssignIdentityRegistrationGranter(ctx context.Context, tx domain.Transaction, association domain.IdentityRegistrationGranter) error {
	return m.Called(ctx, tx, association).Error(0)
}

func (m *repositoryMock) GetCompetitorsByIdentity(ctx context.Context, tx domain.Transaction, id domain.IdentityID) ([]domain.Competitor, error) {
	args := m.Called(ctx, tx, id)
	return args.Get(0).([]domain.Competitor), args.Error(1)
}

func (m *repositoryMock) GetIdentityCompetitorsByCompetition(ctx context.Context, tx domain.Transaction, id domain.CompetitionID) ([]domain.IdentityCompetitor, error) {
	args := m.Called(ctx, tx, id)
	return args.Get(0).([]domain.IdentityCompetitor), args.Error(1)
}

func (m *repositoryMock) AssignIdentityCompetitor(ctx context.Context, tx domain.Transaction, id domain.IdentityID, competitionID domain.CompetitionID, competitorID domain.CompetitorID) error {
	return m.Called(ctx, tx, id, competitionID, competitorID).Error(0)
}

func (m *repositoryMock) LockCompetition(ctx context.Context, tx domain.Transaction, id domain.CompetitionID) error {
	return m.Called(ctx, tx, id).Error(0)
}

func (m *repositoryMock) LockTicketsByCompetition(ctx context.Context, tx domain.Transaction, id domain.CompetitionID) ([]domain.Ticket, error) {
	args := m.Called(ctx, tx, id)
	return args.Get(0).([]domain.Ticket), args.Error(1)
}

func (m *repositoryMock) DeleteTicketsByCompetition(ctx context.Context, tx domain.Transaction, id domain.CompetitionID) error {
	return m.Called(ctx, tx, id).Error(0)
}

func (m *repositoryMock) StoreTicket(ctx context.Context, tx domain.Transaction, ticket domain.Ticket) error {
	return m.Called(ctx, tx, ticket).Error(0)
}

func (m *repositoryMock) Begin() (domain.Transaction, error) {
	args := m.Called()
	return args.Get(0).(domain.Transaction), args.Error(1)
}

func (m *repositoryMock) GetCompetitor(ctx context.Context, tx domain.Transaction, competitorID domain.CompetitorID) (domain.Competitor, error) {
	args := m.Called(ctx, tx, competitorID)
	return args.Get(0).(domain.Competitor), args.Error(1)
}

func (m *repositoryMock) GetCompetitorsByCategory(ctx context.Context, tx domain.Transaction, categoryID domain.CategoryID) ([]domain.Competitor, error) {
	args := m.Called(ctx, tx, categoryID)
	return args.Get(0).([]domain.Competitor), args.Error(1)
}

func (m *repositoryMock) GetCompetitorsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Competitor, error) {
	args := m.Called(ctx, tx, competitionID)
	return args.Get(0).([]domain.Competitor), args.Error(1)
}

func (m *repositoryMock) StoreCompetitor(ctx context.Context, tx domain.Transaction, competitor domain.Competitor) (domain.Competitor, error) {
	args := m.Called(ctx, tx, competitor)
	return args.Get(0).(domain.Competitor), args.Error(1)
}

func (m *repositoryMock) DeleteCompetitor(ctx context.Context, tx domain.Transaction, competitorID domain.CompetitorID) error {
	args := m.Called(ctx, tx, competitorID)
	return args.Error(0)
}

func (m *repositoryMock) GetScrubEligibleCompetitors(ctx context.Context, deadline time.Time) ([]domain.Competitor, error) {
	args := m.Called(ctx, deadline)
	return args.Get(0).([]domain.Competitor), args.Error(1)
}

func (m *repositoryMock) GetCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) (domain.Competition, error) {
	args := m.Called(ctx, tx, competitionID)
	return args.Get(0).(domain.Competition), args.Error(1)
}

func (m *repositoryMock) GetAllCompetitions(ctx context.Context, tx domain.Transaction) ([]domain.Competition, error) {
	args := m.Called(ctx, tx)
	return args.Get(0).([]domain.Competition), args.Error(1)
}

func (m *repositoryMock) StoreCompetition(ctx context.Context, tx domain.Transaction, competition domain.Competition) (domain.Competition, error) {
	args := m.Called(ctx, tx, competition)
	return args.Get(0).(domain.Competition), args.Error(1)
}

func (m *repositoryMock) DeleteCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) error {
	args := m.Called(ctx, tx, competitionID)
	return args.Error(0)
}

func (m *repositoryMock) GetCompetitionsByOrganizer(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) ([]domain.Competition, error) {
	args := m.Called(ctx, tx, organizerID)
	return args.Get(0).([]domain.Competition), args.Error(1)
}

func (m *repositoryMock) GetCompetitionsByIdentity(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID) ([]domain.Competition, error) {
	args := m.Called(ctx, tx, identityID)
	return args.Get(0).([]domain.Competition), args.Error(1)
}

func (m *repositoryMock) GetCategory(ctx context.Context, tx domain.Transaction, categoryID domain.CategoryID) (domain.Category, error) {
	args := m.Called(ctx, tx, categoryID)
	return args.Get(0).(domain.Category), args.Error(1)
}

func (m *repositoryMock) GetCategoriesByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Category, error) {
	args := m.Called(ctx, tx, competitionID)
	return args.Get(0).([]domain.Category), args.Error(1)
}

func (m *repositoryMock) DeleteCategory(ctx context.Context, tx domain.Transaction, categoryID domain.CategoryID) error {
	args := m.Called(ctx, tx, categoryID)
	return args.Error(0)
}

func (m *repositoryMock) StoreCategory(ctx context.Context, tx domain.Transaction, category domain.Category) (domain.Category, error) {
	args := m.Called(ctx, tx, category)
	return args.Get(0).(domain.Category), args.Error(1)
}

func (m *repositoryMock) GetNumberOfCompetitors(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) (int, error) {
	args := m.Called(ctx, tx, competitionID)
	return args.Get(0).(int), args.Error(1)
}

func (m *repositoryMock) GetProblemsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Problem, error) {
	args := m.Called(ctx, tx, competitionID)
	return args.Get(0).([]domain.Problem), args.Error(1)
}

func (m *repositoryMock) GetTicksByCompetitor(ctx context.Context, tx domain.Transaction, competitorID domain.CompetitorID) ([]domain.Tick, error) {
	args := m.Called(ctx, tx, competitorID)
	return args.Get(0).([]domain.Tick), args.Error(1)
}

func (m *repositoryMock) GetTicksByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Tick, error) {
	args := m.Called(ctx, tx, competitionID)
	return args.Get(0).([]domain.Tick), args.Error(1)
}

func (m *repositoryMock) DeleteTick(ctx context.Context, tx domain.Transaction, tickID domain.TickID) error {
	args := m.Called(ctx, tx, tickID)
	return args.Error(0)
}

func (m *repositoryMock) GetTick(ctx context.Context, tx domain.Transaction, tickID domain.TickID) (domain.Tick, error) {
	args := m.Called(ctx, tx, tickID)
	return args.Get(0).(domain.Tick), args.Error(1)
}

func (m *repositoryMock) GetTickByCompetitorAndProblem(ctx context.Context, tx domain.Transaction, competitorID domain.CompetitorID, problemID domain.ProblemID) (domain.Tick, error) {
	args := m.Called(ctx, tx, competitorID, problemID)
	return args.Get(0).(domain.Tick), args.Error(1)
}

func (m *repositoryMock) StoreTick(ctx context.Context, tx domain.Transaction, tick domain.Tick) (domain.Tick, error) {
	args := m.Called(ctx, tx, tick)
	return args.Get(0).(domain.Tick), args.Error(1)
}

func (m *repositoryMock) GetTicksByProblem(ctx context.Context, tx domain.Transaction, problemID domain.ProblemID) ([]domain.Tick, error) {
	args := m.Called(ctx, tx, problemID)
	return args.Get(0).([]domain.Tick), args.Error(1)
}

func (m *repositoryMock) GetProblem(ctx context.Context, tx domain.Transaction, problemID domain.ProblemID) (domain.Problem, error) {
	args := m.Called(ctx, tx, problemID)
	return args.Get(0).(domain.Problem), args.Error(1)
}

func (m *repositoryMock) GetProblemByLabel(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID, problemLabel string) (domain.Problem, error) {
	args := m.Called(ctx, tx, competitionID, problemLabel)
	return args.Get(0).(domain.Problem), args.Error(1)
}

func (m *repositoryMock) StoreProblem(ctx context.Context, tx domain.Transaction, problem domain.Problem) (domain.Problem, error) {
	args := m.Called(ctx, tx, problem)
	return args.Get(0).(domain.Problem), args.Error(1)
}

func (m *repositoryMock) DeleteProblem(ctx context.Context, tx domain.Transaction, problemID domain.ProblemID) error {
	args := m.Called(ctx, tx, problemID)
	return args.Error(0)
}

func (m *repositoryMock) GetOrganizer(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) (domain.Organizer, error) {
	args := m.Called(ctx, tx, organizerID)
	return args.Get(0).(domain.Organizer), args.Error(1)
}

func (m *repositoryMock) StoreOrganizer(ctx context.Context, tx domain.Transaction, organizer domain.Organizer) (domain.Organizer, error) {
	args := m.Called(ctx, tx, organizer)
	return args.Get(0).(domain.Organizer), args.Error(1)
}

func (m *repositoryMock) GetRaffle(ctx context.Context, tx domain.Transaction, raffleID domain.RaffleID) (domain.Raffle, error) {
	args := m.Called(ctx, tx, raffleID)
	return args.Get(0).(domain.Raffle), args.Error(1)
}

func (m *repositoryMock) GetRafflesByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Raffle, error) {
	args := m.Called(ctx, tx, competitionID)
	return args.Get(0).([]domain.Raffle), args.Error(1)
}

func (m *repositoryMock) StoreRaffle(ctx context.Context, tx domain.Transaction, raffle domain.Raffle) (domain.Raffle, error) {
	args := m.Called(ctx, tx, raffle)
	return args.Get(0).(domain.Raffle), args.Error(1)
}

func (m *repositoryMock) DeleteRaffle(ctx context.Context, tx domain.Transaction, raffleID domain.RaffleID) error {
	args := m.Called(ctx, tx, raffleID)
	return args.Error(0)
}

func (m *repositoryMock) GetRaffleWinners(ctx context.Context, tx domain.Transaction, raffleID domain.RaffleID) ([]domain.RaffleWinner, error) {
	args := m.Called(ctx, tx, raffleID)
	return args.Get(0).([]domain.RaffleWinner), args.Error(1)
}

func (m *repositoryMock) StoreRaffleWinner(ctx context.Context, tx domain.Transaction, winner domain.RaffleWinner) (domain.RaffleWinner, error) {
	args := m.Called(ctx, tx, winner)
	return args.Get(0).(domain.RaffleWinner), args.Error(1)
}

func (m *repositoryMock) DeleteRaffleWinner(ctx context.Context, tx domain.Transaction, raffleWinnerID domain.RaffleWinnerID) error {
	args := m.Called(ctx, tx, raffleWinnerID)
	return args.Error(0)
}

func (m *repositoryMock) GetIdentityProfile(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID) (domain.IdentityProfile, error) {
	args := m.Called(ctx, tx, identityID)
	return args.Get(0).(domain.IdentityProfile), args.Error(1)
}

func (m *repositoryMock) GetIdentityProfilesByOrganizer(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) ([]domain.IdentityProfile, error) {
	args := m.Called(ctx, tx, organizerID)
	return args.Get(0).([]domain.IdentityProfile), args.Error(1)
}

func (m *repositoryMock) GetAllOrganizers(ctx context.Context, tx domain.Transaction) ([]domain.Organizer, error) {
	args := m.Called(ctx, tx)
	return args.Get(0).([]domain.Organizer), args.Error(1)
}

func (m *repositoryMock) AddIdentityToOrganizer(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID, organizerID domain.OrganizerID) error {
	args := m.Called(ctx, tx, identityID, organizerID)
	return args.Error(0)
}

func (m *repositoryMock) DeleteOrganizerInvite(ctx context.Context, tx domain.Transaction, inviteID domain.OrganizerInviteID) error {
	args := m.Called(ctx, tx, inviteID)
	return args.Error(0)
}

func (m *repositoryMock) GetOrganizerInvite(ctx context.Context, tx domain.Transaction, inviteID domain.OrganizerInviteID) (domain.OrganizerInvite, error) {
	args := m.Called(ctx, tx, inviteID)
	return args.Get(0).(domain.OrganizerInvite), args.Error(1)
}

func (m *repositoryMock) GetOrganizerInvitesByOrganizer(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) ([]domain.OrganizerInvite, error) {
	args := m.Called(ctx, tx, organizerID)
	return args.Get(0).([]domain.OrganizerInvite), args.Error(1)
}

func (m *repositoryMock) StoreOrganizerInvite(ctx context.Context, tx domain.Transaction, invite domain.OrganizerInvite) error {
	args := m.Called(ctx, tx, invite)
	return args.Error(0)
}

func (m *repositoryMock) StoreResult(ctx context.Context, tx domain.Transaction, result domain.Result) error {
	args := m.Called(ctx, tx, result)
	return args.Error(0)
}

type authorizerMock struct {
	mock.Mock
}

func (m *authorizerMock) Authorize(ctx context.Context, permission domain.Permission, resource domain.Resource) error {
	for _, call := range m.ExpectedCalls {
		if call.Method == "Authorize" {
			return m.MethodCalled("Authorize", ctx, permission, resource).Error(0)
		}
	}
	scope := resource.Scope()
	if !domain.PermissionApplies(permission, scope) {
		return domain.ErrNotAuthorized
	}
	ownership := scope.Ownership()
	if permission == domain.ManagePlatform {
		found := false
		for _, call := range m.ExpectedCalls {
			if call.Method == "HasOwnership" {
				_, differences := call.Arguments.Diff([]any{ctx, ownership})
				if differences == 0 {
					found = true
				}
			}
		}
		if !found {
			return domain.ErrNotAuthorized
		}
	}
	role, err := m.HasOwnership(ctx, ownership)
	if err != nil {
		return err
	}
	if !domain.RoleAllows(role, permission) {
		return errors.Errorf("%w: %w", domain.ErrNotAuthorized, domain.ErrInsufficientRole)
	}
	return nil
}

func (m *authorizerMock) HasOwnership(ctx context.Context, resourceOwnership domain.OwnershipData) (domain.AuthRole, error) {
	args := m.Called(ctx, resourceOwnership)
	return args.Get(0).(domain.AuthRole), args.Error(1)
}

func (m *authorizerMock) GetAuthentication(ctx context.Context) (domain.Authentication, error) {
	args := m.Called(ctx)
	return args.Get(0).(domain.Authentication), args.Error(1)
}

type resultKeeperMock struct {
	mock.Mock
}

func (m *resultKeeperMock) GetResult(competitorID domain.CompetitorID) (domain.Result, error) {
	args := m.Called(competitorID)
	return args.Get(0).(domain.Result), args.Error(1)
}

type eventBrokerMock struct {
	mock.Mock
}

func (m *eventBrokerMock) Dispatch(competitionID domain.CompetitionID, event any) {
	m.Called(competitionID, event)
}

func (m *eventBrokerMock) Subscribe(filters []domain.EventFilter, bufferCapacity int) (domain.SubscriptionID, domain.EventReader) {
	args := m.Called(filters, bufferCapacity)
	return args.Get(0).(domain.SubscriptionID), args.Get(1).(domain.EventReader)
}

func (m *eventBrokerMock) Unsubscribe(subscriptionID domain.SubscriptionID) {
	m.Called(subscriptionID)
}

type uuidGeneratorMock struct {
	mock.Mock
}

func (m *uuidGeneratorMock) Generate() uuid.UUID {
	args := m.Called()
	return args.Get(0).(uuid.UUID)
}

type pointValueKeeperMock struct {
	mock.Mock
}

func (m *pointValueKeeperMock) GetPointValues(competitorID domain.CompetitorID) []domain.PointValue {
	args := m.Called(competitorID)
	return args.Get(0).([]domain.PointValue)
}
