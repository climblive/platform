package usecases_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/testutils"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRegisterCompetitor(t *testing.T) {
	fakedCompetitorID := testutils.RandomResourceID[domain.CompetitorID]()
	fakedCompetitionID := testutils.RandomResourceID[domain.CompetitionID]()
	fakedCategoryID := testutils.RandomResourceID[domain.CategoryID]()
	fakedOwnership := domain.OwnershipData{
		OrganizerID:  testutils.RandomResourceID[domain.OrganizerID](),
		CompetitorID: &fakedCompetitorID,
	}
	fakedCompetitor := domain.Competitor{
		ID:               fakedCompetitorID,
		Ownership:        fakedOwnership,
		CompetitionID:    fakedCompetitionID,
		RegistrationCode: "ABCD1234",
	}
	fakedCompetition := domain.Competition{
		ID:                fakedCompetitionID,
		GracePeriod:       15 * time.Minute,
		NameRetentionTime: 14 * 24 * time.Hour,
	}
	request := domain.CompetitorRegistrationRequest{
		CategoryID: fakedCategoryID,
		Name:       " John Doe ",
	}

	makeMocks := func(competitor domain.Competitor, role domain.AuthRole, authErr error) (*repositoryMock, *authorizerMock) {
		mockedRepo := new(repositoryMock)
		mockedAuthorizer := new(authorizerMock)
		mockedRepo.
			On("GetCompetitor", mock.Anything, nil, fakedCompetitorID).
			Return(competitor, nil)
		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(role, authErr)
		return mockedRepo, mockedAuthorizer
	}

	for _, tc := range []struct {
		name                string
		role                domain.AuthRole
		categoryEndOffset   time.Duration
		withdrawnFromFinals bool
		wantError           error
	}{
		{name: "HappyPath", role: domain.CompetitorRole, categoryEndOffset: time.Hour},
		{name: "OptOutOfFinals", role: domain.CompetitorRole, categoryEndOffset: time.Hour, withdrawnFromFinals: true},
		{name: "WithinGracePeriod", role: domain.CompetitorRole, categoryEndOffset: -10 * time.Minute},
		{name: "AtGracePeriodEnd", role: domain.CompetitorRole, categoryEndOffset: -15 * time.Minute},
		{name: "AfterGracePeriod", role: domain.CompetitorRole, categoryEndOffset: -15*time.Minute - time.Nanosecond, wantError: domain.ErrCompetitionEnded},
		{name: "OrganizerAfterGracePeriod", role: domain.OrganizerRole, categoryEndOffset: -time.Hour},
		{name: "AdminAfterGracePeriod", role: domain.AdminRole, categoryEndOffset: -time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				mockedRepo, mockedAuthorizer := makeMocks(fakedCompetitor, tc.role, nil)
				mockedResultKeeper := new(resultKeeperMock)
				mockedEventBroker := new(eventBrokerMock)
				category := domain.Category{
					ID:            fakedCategoryID,
					CompetitionID: fakedCompetitionID,
					TimeEnd:       time.Now().Add(tc.categoryEndOffset),
				}
				mockedRepo.
					On("GetCompetition", mock.Anything, nil, fakedCompetitionID).
					Return(fakedCompetition, nil)
				mockedRepo.
					On("GetCategory", mock.Anything, nil, fakedCategoryID).
					Return(category, nil)

				registration := request
				registration.WithdrawnFromFinals = tc.withdrawnFromFinals
				registeredCompetitor := fakedCompetitor
				registeredCompetitor.CategoryID = fakedCategoryID
				registeredCompetitor.Name = "John Doe"
				registeredCompetitor.Entered = time.Now()
				registeredCompetitor.ScrubBefore = category.TimeEnd.Add(fakedCompetition.NameRetentionTime)
				registeredCompetitor.WithdrawnFromFinals = tc.withdrawnFromFinals

				if tc.wantError == nil {
					mockedRepo.
						On("StoreCompetitor", mock.Anything, nil, registeredCompetitor).
						Return(registeredCompetitor, nil)
					mockedResultKeeper.
						On("GetResult", fakedCompetitorID).
						Return(domain.Result{}, errMock)
					mockedEventBroker.
						On("Dispatch", fakedCompetitionID, domain.CompetitorEnteredEvent{
							CompetitorID: fakedCompetitorID,
							CategoryID:   fakedCategoryID,
						}).Return().Once()
					if tc.withdrawnFromFinals {
						mockedEventBroker.
							On("Dispatch", fakedCompetitionID, domain.CompetitorWithdrewFromFinalsEvent{
								CompetitorID: fakedCompetitorID,
							}).Return().Once()
					}
					mockedEventBroker.
						On("Dispatch", fakedCompetitionID, domain.CompetitorPublicInfoUpdatedEvent{
							CompetitorID:        fakedCompetitorID,
							CategoryID:          fakedCategoryID,
							Name:                "John Doe",
							WithdrawnFromFinals: tc.withdrawnFromFinals,
						}).Return().Once()
				}

				ucase := usecases.CompetitorUseCase{
					Repo:         mockedRepo,
					Authorizer:   mockedAuthorizer,
					ResultKeeper: mockedResultKeeper,
					EventBroker:  mockedEventBroker,
				}
				competitor, err := ucase.RegisterCompetitor(context.Background(), fakedCompetitorID, registration)
				if tc.wantError != nil {
					require.ErrorIs(t, err, tc.wantError)
					assert.Empty(t, competitor)
				} else {
					require.NoError(t, err)
					assert.Equal(t, registeredCompetitor, competitor)
					assert.Equal(t, domain.CompetitorEnteredEvent{
						CompetitorID: fakedCompetitorID,
						CategoryID:   fakedCategoryID,
					}, mockedEventBroker.Calls[0].Arguments.Get(1))
				}
				mockedRepo.AssertExpectations(t)
				mockedAuthorizer.AssertExpectations(t)
				mockedResultKeeper.AssertExpectations(t)
				mockedEventBroker.AssertExpectations(t)
			})
		})
	}

	for _, tc := range []struct {
		name             string
		modifyCompetitor func(*domain.Competitor)
		modifyRequest    func(*domain.CompetitorRegistrationRequest)
		authError        error
		category         *domain.Category
		categoryError    error
		wantError        error
	}{
		{name: "BadCredentials", authError: domain.ErrNoOwnership, wantError: domain.ErrNoOwnership},
		{
			name: "AlreadyRegistered",
			modifyCompetitor: func(competitor *domain.Competitor) {
				competitor.CategoryID = fakedCategoryID
			},
			wantError: domain.ErrDuplicate,
		},
		{
			name: "AlreadyEntered",
			modifyCompetitor: func(competitor *domain.Competitor) {
				competitor.Entered = time.Unix(1, 0)
			},
			wantError: domain.ErrDuplicate,
		},
		{
			name: "ScrubbedCompetitor",
			modifyCompetitor: func(competitor *domain.Competitor) {
				competitor.ScrubbedAt = time.Unix(1, 0)
			},
			wantError: domain.ErrNotAllowed,
		},
		{
			name: "EmptyName",
			modifyRequest: func(request *domain.CompetitorRegistrationRequest) {
				request.Name = ""
			},
			wantError: domain.ErrEmptyName,
		},
		{
			name: "WhitespaceName",
			modifyRequest: func(request *domain.CompetitorRegistrationRequest) {
				request.Name = string(whitespaceCharacters)
			},
			wantError: domain.ErrEmptyName,
		},
		{
			name: "MissingCategory",
			modifyRequest: func(request *domain.CompetitorRegistrationRequest) {
				request.CategoryID = 0
			},
			wantError: domain.ErrInvalidData,
		},
		{
			name: "CategoryInAnotherCompetition",
			category: &domain.Category{
				ID:            fakedCategoryID,
				CompetitionID: fakedCompetitionID + 1,
			},
			wantError: domain.ErrInvalidData,
		},
		{name: "CategoryNotFound", categoryError: domain.ErrNotFound, wantError: domain.ErrNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			competitor := fakedCompetitor
			registration := request
			if tc.modifyCompetitor != nil {
				tc.modifyCompetitor(&competitor)
			}
			if tc.modifyRequest != nil {
				tc.modifyRequest(&registration)
			}
			mockedRepo, mockedAuthorizer := makeMocks(competitor, domain.CompetitorRole, tc.authError)
			if tc.category != nil || tc.categoryError != nil {
				category := domain.Category{}
				if tc.category != nil {
					category = *tc.category
				}
				mockedRepo.
					On("GetCompetition", mock.Anything, nil, fakedCompetitionID).
					Return(fakedCompetition, nil)
				mockedRepo.
					On("GetCategory", mock.Anything, nil, fakedCategoryID).
					Return(category, tc.categoryError)
			}

			ucase := usecases.CompetitorUseCase{Repo: mockedRepo, Authorizer: mockedAuthorizer}
			registeredCompetitor, err := ucase.RegisterCompetitor(context.Background(), fakedCompetitorID, registration)
			require.ErrorIs(t, err, tc.wantError)
			if tc.wantError == domain.ErrEmptyName {
				require.ErrorIs(t, err, domain.ErrInvalidData)
			}
			assert.Empty(t, registeredCompetitor)
			mockedRepo.AssertExpectations(t)
			mockedAuthorizer.AssertExpectations(t)
		})
	}
}
