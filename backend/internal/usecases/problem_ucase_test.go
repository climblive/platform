package usecases_test

import (
	"context"
	"testing"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/testutils"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/climblive/platform/backend/internal/usecases/validators"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetProblem(t *testing.T) {
	t.Parallel()

	fakedProblemID := testutils.RandomResourceID[domain.ProblemID]()
	fakedOwnership := domain.OwnershipData{
		OrganizerID: testutils.RandomResourceID[domain.OrganizerID](),
	}
	fakedProblem := domain.Problem{
		ID:        fakedProblemID,
		Ownership: fakedOwnership,
	}

	makeMocks := func() (*repositoryMock, *authorizerMock) {
		mockedRepo := new(repositoryMock)
		mockedRepo.
			On("GetProblem", mock.Anything, nil, fakedProblemID).
			Return(fakedProblem, nil)

		return mockedRepo, new(authorizerMock)
	}

	t.Run("HappyCase", func(t *testing.T) {
		mockedRepo, mockedAuthorizer := makeMocks()
		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		ucase := usecases.ProblemUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		problem, err := ucase.GetProblem(context.Background(), fakedProblemID)

		require.NoError(t, err)
		assert.Equal(t, fakedProblem, problem)

		mockedRepo.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})

	t.Run("BadCredentials", func(t *testing.T) {
		mockedRepo, mockedAuthorizer := makeMocks()
		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.NilRole, domain.ErrNoOwnership)

		ucase := usecases.ProblemUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		problem, err := ucase.GetProblem(context.Background(), fakedProblemID)

		require.ErrorIs(t, err, domain.ErrNoOwnership)
		assert.Empty(t, problem)

		mockedRepo.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})

	t.Run("MissingCredentials", func(t *testing.T) {
		mockedRepo, mockedAuthorizer := makeMocks()
		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.NilRole, domain.ErrNotAuthenticated)

		ucase := usecases.ProblemUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		problem, err := ucase.GetProblem(context.Background(), fakedProblemID)

		require.ErrorIs(t, err, domain.ErrNotAuthenticated)
		assert.Empty(t, problem)

		mockedRepo.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})
}

func TestGetProblemsByCompetition(t *testing.T) {
	fakedCompetitionID := testutils.RandomResourceID[domain.CompetitionID]()
	fakedProblems := []domain.Problem{
		{
			ID:            testutils.RandomResourceID[domain.ProblemID](),
			CompetitionID: fakedCompetitionID,
		},
	}

	mockedRepo := new(repositoryMock)

	mockedRepo.
		On("GetProblemsByCompetition", mock.Anything, mock.Anything, fakedCompetitionID).
		Return(fakedProblems, nil)

	ucase := usecases.ProblemUseCase{
		Repo: mockedRepo,
	}

	problems, err := ucase.GetProblemsByCompetition(context.Background(), fakedCompetitionID)

	require.NoError(t, err)
	assert.Equal(t, fakedProblems, problems)

	mockedRepo.AssertExpectations(t)
}

func TestPatchProblem(t *testing.T) {
	fakedProblemID := testutils.RandomResourceID[domain.ProblemID]()
	fakedOwnership := domain.OwnershipData{
		OrganizerID: testutils.RandomResourceID[domain.OrganizerID](),
	}
	fakedCompetitionID := testutils.RandomResourceID[domain.CompetitionID]()

	fakedProblem := domain.Problem{
		ID:                 fakedProblemID,
		Ownership:          fakedOwnership,
		CompetitionID:      fakedCompetitionID,
		Number:             10,
		HoldColorPrimary:   "#ffffff",
		HoldColorSecondary: "#000000",
		Description:        "The tenth boulder",
		Zone1Enabled:       true,
		Zone2Enabled:       true,
		ProblemValue: domain.ProblemValue{
			PointsTop:   100,
			PointsZone1: 50,
			PointsZone2: 75,
			FlashBonus:  10,
		},
	}

	makeMocks := func() (*repositoryMock, *eventBrokerMock, *authorizerMock) {
		mockedRepo := new(repositoryMock)

		mockedRepo.
			On("GetProblem", mock.Anything, nil, fakedProblemID).
			Return(fakedProblem, nil)

		mockedAuthorizer := new(authorizerMock)

		mockedEventBroker := new(eventBrokerMock)

		return mockedRepo, mockedEventBroker, mockedAuthorizer
	}

	t.Run("HappyCase", func(t *testing.T) {
		mockedRepo, mockedEventBroker, mockedAuthorizer := makeMocks()

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		mockedRepo.
			On("GetProblemByNumber", mock.Anything, nil, fakedCompetitionID, 20).
			Return(domain.Problem{}, domain.ErrNotFound)

		mockedRepo.
			On("StoreProblem", mock.Anything, nil, domain.Problem{
				ID:                 fakedProblemID,
				Ownership:          fakedOwnership,
				CompetitionID:      fakedCompetitionID,
				Number:             20,
				HoldColorPrimary:   "#ff0000",
				HoldColorSecondary: "#00ff00",
				Description:        "The twentieth boulder",
				Zone1Enabled:       true,
				Zone2Enabled:       true,
				ProblemValue: domain.ProblemValue{
					PointsTop:   1000,
					PointsZone1: 500,
					PointsZone2: 750,
					FlashBonus:  25,
				},
			}).
			Return(domain.Problem{
				ID:                 fakedProblemID,
				Ownership:          fakedOwnership,
				CompetitionID:      fakedCompetitionID,
				Number:             20,
				HoldColorPrimary:   "#ff0000",
				HoldColorSecondary: "#00ff00",
				Description:        "The twentieth boulder",
				Zone1Enabled:       true,
				Zone2Enabled:       true,
				ProblemValue: domain.ProblemValue{
					PointsTop:   1000,
					PointsZone1: 500,
					PointsZone2: 750,
					FlashBonus:  25,
				},
			}, nil)

		mockedEventBroker.
			On("Dispatch", fakedCompetitionID, domain.ProblemUpdatedEvent{
				ProblemID:          fakedProblemID,
				Number:             20,
				HoldColorPrimary:   "#ff0000",
				HoldColorSecondary: "#00ff00",
				Description:        "The twentieth boulder",
				Zone1Enabled:       true,
				Zone2Enabled:       true,
				ProblemValue: domain.ProblemValue{
					PointsTop:   1000,
					PointsZone1: 500,
					PointsZone2: 750,
					FlashBonus:  25,
				},
			}).Return()

		ucase := usecases.ProblemUseCase{
			Repo:        mockedRepo,
			Authorizer:  mockedAuthorizer,
			EventBroker: mockedEventBroker,
		}

		problem, err := ucase.PatchProblem(context.Background(), fakedProblemID, domain.ProblemPatch{
			Number:             domain.NewPatch(20),
			HoldColorPrimary:   domain.NewPatch("#ff0000"),
			HoldColorSecondary: domain.NewPatch("#00ff00"),
			Description:        domain.NewPatch("The twentieth boulder"),
			Zone1Enabled:       domain.NewPatch(true),
			Zone2Enabled:       domain.NewPatch(true),
			PointsTop:          domain.NewPatch(1000),
			PointsZone1:        domain.NewPatch(500),
			PointsZone2:        domain.NewPatch(750),
			FlashBonus:         domain.NewPatch(25),
		})

		require.NoError(t, err)
		assert.Equal(t, 20, problem.Number)
		assert.Equal(t, "#ff0000", problem.HoldColorPrimary)
		assert.Equal(t, "#00ff00", problem.HoldColorSecondary)
		assert.Equal(t, "The twentieth boulder", problem.Description)
		assert.True(t, problem.Zone1Enabled)
		assert.True(t, problem.Zone2Enabled)
		assert.Equal(t, 1000, problem.PointsTop)
		assert.Equal(t, 500, problem.PointsZone1)
		assert.Equal(t, 750, problem.PointsZone2)
		assert.Equal(t, 25, problem.FlashBonus)

		mockedRepo.AssertExpectations(t)
		mockedEventBroker.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})

	t.Run("ValidatorIsInvoked", func(t *testing.T) {
		mockedRepo, mockedEventBroker, mockedAuthorizer := makeMocks()

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		ucase := usecases.ProblemUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		_, err := ucase.PatchProblem(context.Background(), fakedProblemID, domain.ProblemPatch{
			HoldColorPrimary: domain.NewPatch("invalid"),
		})

		require.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validators.ProblemValidator{}.IsValidationError(err))

		mockedRepo.AssertExpectations(t)
		mockedEventBroker.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})

	t.Run("NumberAlreadyTaken", func(t *testing.T) {
		mockedRepo, mockedEventBroker, mockedAuthorizer := makeMocks()

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		mockedRepo.
			On("GetProblemByNumber", mock.Anything, nil, fakedCompetitionID, 20).
			Return(domain.Problem{}, nil)

		ucase := usecases.ProblemUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		_, err := ucase.PatchProblem(context.Background(), fakedProblemID, domain.ProblemPatch{
			Number: domain.NewPatch(20),
		})

		require.ErrorIs(t, err, domain.ErrDuplicate)

		mockedRepo.AssertExpectations(t)
		mockedEventBroker.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})

	t.Run("NoEventDispatchedWhenPointsUnchanged", func(t *testing.T) {
		mockedRepo, mockedEventBroker, mockedAuthorizer := makeMocks()

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		mockedRepo.
			On("StoreProblem", mock.Anything, nil, mock.AnythingOfType("domain.Problem")).
			Return(domain.Problem{}, nil)

		ucase := usecases.ProblemUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		_, err := ucase.PatchProblem(context.Background(), fakedProblemID, domain.ProblemPatch{
			PointsTop:   domain.NewPatch(100),
			PointsZone1: domain.NewPatch(50),
			PointsZone2: domain.NewPatch(75),
			FlashBonus:  domain.NewPatch(10),
		})

		require.NoError(t, err)

		mockedRepo.AssertExpectations(t)
		mockedEventBroker.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})

	t.Run("BadCredentials", func(t *testing.T) {
		mockedRepo, _, mockedAuthorizer := makeMocks()

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.NilRole, domain.ErrNoOwnership)

		ucase := usecases.ProblemUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		_, err := ucase.PatchProblem(context.Background(), fakedProblemID, domain.ProblemPatch{})

		require.ErrorIs(t, err, domain.ErrNoOwnership)

		mockedRepo.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})
}

func TestCreateProblem(t *testing.T) {
	fakedOrganizerID := testutils.RandomResourceID[domain.OrganizerID]()
	fakedOwnership := domain.OwnershipData{
		OrganizerID: fakedOrganizerID,
	}
	fakedCompetitionID := testutils.RandomResourceID[domain.CompetitionID]()
	fakedProblemID := testutils.RandomResourceID[domain.ProblemID]()

	makeMocks := func() (*repositoryMock, *authorizerMock) {
		mockedRepo := new(repositoryMock)

		mockedRepo.
			On("GetCompetition", mock.Anything, nil, fakedCompetitionID).
			Return(domain.Competition{
				ID:        fakedCompetitionID,
				Ownership: fakedOwnership,
			}, nil)

		mockedAuthorizer := new(authorizerMock)

		return mockedRepo, mockedAuthorizer
	}

	t.Run("HappyCase", func(t *testing.T) {
		mockedRepo, mockedAuthorizer := makeMocks()

		mockedEventBroker := new(eventBrokerMock)

		mockedEventBroker.
			On("Dispatch", fakedCompetitionID, domain.ProblemAddedEvent{
				ProblemID:          fakedProblemID,
				Number:             10,
				HoldColorPrimary:   "#ffffff",
				HoldColorSecondary: "#000",
				Description:        "Crack volumes are included",
				Zone1Enabled:       true,
				Zone2Enabled:       true,
				ProblemValue: domain.ProblemValue{
					PointsTop:   100,
					PointsZone1: 50,
					PointsZone2: 75,
					FlashBonus:  15,
				},
			}).
			Return()

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		mockedRepo.
			On("GetProblemsByCompetition", mock.Anything, nil, fakedCompetitionID).
			Return([]domain.Problem{}, nil)

		mockedRepo.
			On("GetProblemByNumber", mock.Anything, nil, fakedCompetitionID, 10).
			Return(domain.Problem{}, domain.ErrNotFound)

		mockedRepo.
			On("StoreProblem", mock.Anything, nil,
				domain.Problem{
					Ownership:          fakedOwnership,
					CompetitionID:      fakedCompetitionID,
					Number:             10,
					HoldColorPrimary:   "#ffffff",
					HoldColorSecondary: "#000",
					Description:        "Crack volumes are included",
					Zone1Enabled:       true,
					Zone2Enabled:       true,
					ProblemValue: domain.ProblemValue{
						PointsTop:   100,
						PointsZone1: 50,
						PointsZone2: 75,
						FlashBonus:  15,
					},
				},
			).
			Return(
				domain.Problem{
					ID:                 fakedProblemID,
					Ownership:          fakedOwnership,
					CompetitionID:      fakedCompetitionID,
					Number:             10,
					HoldColorPrimary:   "#ffffff",
					HoldColorSecondary: "#000",
					Description:        "Crack volumes are included",
					Zone1Enabled:       true,
					Zone2Enabled:       true,
					ProblemValue: domain.ProblemValue{
						PointsTop:   100,
						PointsZone1: 50,
						PointsZone2: 75,
						FlashBonus:  15,
					},
				}, nil)

		ucase := usecases.ProblemUseCase{
			Repo:        mockedRepo,
			Authorizer:  mockedAuthorizer,
			EventBroker: mockedEventBroker,
		}

		problem, err := ucase.CreateProblem(context.Background(), fakedCompetitionID, domain.ProblemTemplate{
			Number:             10,
			HoldColorPrimary:   "#ffffff",
			HoldColorSecondary: "#000",
			Description:        "Crack volumes are included",
			Zone1Enabled:       true,
			Zone2Enabled:       true,
			ProblemValue: domain.ProblemValue{
				PointsTop:   100,
				PointsZone1: 50,
				PointsZone2: 75,
				FlashBonus:  15,
			},
		})

		require.NoError(t, err)
		assert.Equal(t, fakedProblemID, problem.ID)
		assert.Equal(t, fakedOwnership, problem.Ownership)
		assert.Equal(t, fakedCompetitionID, problem.CompetitionID)
		assert.Equal(t, 10, problem.Number)
		assert.Equal(t, "#ffffff", problem.HoldColorPrimary)
		assert.Equal(t, "#000", problem.HoldColorSecondary)
		assert.Equal(t, "Crack volumes are included", problem.Description)
		assert.True(t, problem.Zone1Enabled)
		assert.True(t, problem.Zone2Enabled)
		assert.Equal(t, 100, problem.PointsTop)
		assert.Equal(t, 50, problem.PointsZone1)
		assert.Equal(t, 75, problem.PointsZone2)
		assert.Equal(t, 15, problem.FlashBonus)

		mockedRepo.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
		mockedEventBroker.AssertExpectations(t)
	})

	t.Run("NumberAlreadyUsed", func(t *testing.T) {
		mockedRepo, mockedAuthorizer := makeMocks()

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		mockedRepo.
			On("GetProblemsByCompetition", mock.Anything, nil, fakedCompetitionID).
			Return([]domain.Problem{}, nil)

		mockedRepo.
			On("GetProblemByNumber", mock.Anything, nil, fakedCompetitionID, 10).
			Return(domain.Problem{}, nil)

		ucase := usecases.ProblemUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		_, err := ucase.CreateProblem(context.Background(), fakedCompetitionID, domain.ProblemTemplate{
			Number:             10,
			HoldColorPrimary:   "#ffffff",
			HoldColorSecondary: "#000",
			Description:        "Crack volumes are included",
			ProblemValue: domain.ProblemValue{
				PointsTop:   100,
				PointsZone1: 50,
				PointsZone2: 75,
				FlashBonus:  15,
			},
		})

		require.ErrorIs(t, err, domain.ErrDuplicate)

		mockedRepo.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})

	t.Run("ValidatorIsInvoked", func(t *testing.T) {
		mockedRepo, mockedAuthorizer := makeMocks()

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		mockedRepo.
			On("GetProblemsByCompetition", mock.Anything, nil, fakedCompetitionID).
			Return([]domain.Problem{}, nil)

		mockedRepo.
			On("GetProblemByNumber", mock.Anything, nil, fakedCompetitionID, 10).
			Return(domain.Problem{}, domain.ErrNotFound)

		ucase := usecases.ProblemUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		_, err := ucase.CreateProblem(context.Background(), fakedCompetitionID, domain.ProblemTemplate{
			Number:       10,
			ProblemValue: domain.ProblemValue{PointsTop: -100},
		})

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validators.ProblemValidator{}.IsValidationError(err))

		mockedRepo.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})

	t.Run("LimitExceeded", func(t *testing.T) {
		mockedRepo, mockedAuthorizer := makeMocks()

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		problems := make([]domain.Problem, 100)
		mockedRepo.
			On("GetProblemsByCompetition", mock.Anything, nil, fakedCompetitionID).
			Return(problems, nil)

		ucase := usecases.ProblemUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		_, err := ucase.CreateProblem(context.Background(), fakedCompetitionID, domain.ProblemTemplate{})

		require.ErrorIs(t, err, domain.ErrLimitExceeded)

		mockedRepo.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})

	t.Run("BadCredentials", func(t *testing.T) {
		mockedRepo, mockedAuthorizer := makeMocks()

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.NilRole, domain.ErrNoOwnership)

		ucase := usecases.ProblemUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		_, err := ucase.CreateProblem(context.Background(), fakedCompetitionID, domain.ProblemTemplate{})

		require.ErrorIs(t, err, domain.ErrNoOwnership)

		mockedRepo.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})
}

func TestDeleteProblem(t *testing.T) {
	fakedProblemID := testutils.RandomResourceID[domain.ProblemID]()
	fakedOwnership := domain.OwnershipData{
		OrganizerID: testutils.RandomResourceID[domain.OrganizerID](),
	}
	fakedCompetitionID := testutils.RandomResourceID[domain.CompetitionID]()

	fakedProblem := domain.Problem{
		ID:            fakedProblemID,
		Ownership:     fakedOwnership,
		CompetitionID: fakedCompetitionID,
	}

	makeMocks := func() (*repositoryMock, *eventBrokerMock, *authorizerMock) {
		mockedRepo := new(repositoryMock)

		mockedRepo.
			On("GetProblem", mock.Anything, nil, fakedProblemID).
			Return(fakedProblem, nil)

		mockedAuthorizer := new(authorizerMock)

		mockedEventBroker := new(eventBrokerMock)

		return mockedRepo, mockedEventBroker, mockedAuthorizer
	}

	t.Run("HappyCase", func(t *testing.T) {
		mockedRepo, mockedEventBroker, mockedAuthorizer := makeMocks()

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		mockedRepo.
			On("GetTicksByProblem", mock.Anything, nil, fakedProblemID).
			Return([]domain.Tick{}, nil)

		mockedRepo.
			On("DeleteProblem", mock.Anything, nil, fakedProblemID).
			Return(nil)

		mockedEventBroker.
			On("Dispatch", fakedCompetitionID, domain.ProblemDeletedEvent{
				ProblemID: fakedProblemID,
			}).Return()

		ucase := usecases.ProblemUseCase{
			Repo:        mockedRepo,
			Authorizer:  mockedAuthorizer,
			EventBroker: mockedEventBroker,
		}

		err := ucase.DeleteProblem(context.Background(), fakedProblemID)

		require.NoError(t, err)

		mockedRepo.AssertExpectations(t)
		mockedEventBroker.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})

	t.Run("ProblemHasTicks", func(t *testing.T) {
		mockedRepo, _, mockedAuthorizer := makeMocks()

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		mockedRepo.
			On("GetTicksByProblem", mock.Anything, nil, fakedProblemID).
			Return([]domain.Tick{testutils.MustTick(domain.Tick{Revision: 1})}, nil)

		ucase := usecases.ProblemUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		err := ucase.DeleteProblem(context.Background(), fakedProblemID)

		require.ErrorIs(t, err, domain.ErrNotAllowed)

		mockedRepo.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})

	t.Run("BadCredentials", func(t *testing.T) {
		mockedRepo, _, mockedAuthorizer := makeMocks()

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.NilRole, domain.ErrNoOwnership)

		ucase := usecases.ProblemUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		err := ucase.DeleteProblem(context.Background(), fakedProblemID)

		require.ErrorIs(t, err, domain.ErrNoOwnership)

		mockedRepo.AssertExpectations(t)
		mockedAuthorizer.AssertExpectations(t)
	})
}
