package usecases_test

import (
	"context"
	"testing"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/testutils"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetSelf(t *testing.T) {
	fakedIdentityID := testutils.RandomCompetitionID()

	mockedRepo := new(repositoryMock)
	mockedAuthorizer := new(authorizerMock)

	fakedUser := domain.IdentityProfile{
		ID: fakedIdentityID,
	}

	mockedRepo.
		On("GetIdentityProfileByUsername", mock.Anything, mock.Anything, "john").
		Return(fakedUser, nil)

	mockedAuthorizer.
		On("GetAuthentication", mock.Anything).
		Return(domain.Authentication{
			Username: "john",
		}, nil)

	mockedAuthorizer.
		On("HasOwnership", mock.Anything, mock.AnythingOfType("domain.OwnershipData")).
		Return(domain.NilRole, domain.ErrNoOwnership)

	ucase := usecases.IdentityUseCase{
		Repo:       mockedRepo,
		Authorizer: mockedAuthorizer,
	}

	user, err := ucase.GetSelf(context.Background())

	require.NoError(t, err)
	assert.Equal(t, fakedUser, user)

	mockedRepo.AssertExpectations(t)
	mockedAuthorizer.AssertExpectations(t)
}

func TestGetIdentityProfilesByOrganizer(t *testing.T) {
	fakedOrganizerID := testutils.RandomResourceID[domain.OrganizerID]()
	fakedOwnership := domain.OwnershipData{
		OrganizerID: fakedOrganizerID,
	}
	fakedOrganizer := domain.Organizer{
		ID:        fakedOrganizerID,
		Ownership: fakedOwnership,
	}
	fakedUsers := []domain.IdentityProfile{
		{ID: testutils.RandomCompetitionID(), Username: "alice"},
		{ID: testutils.RandomCompetitionID(), Username: "bob"},
	}

	t.Run("HappyPath", func(t *testing.T) {
		mockedRepo := new(repositoryMock)
		mockedAuthorizer := new(authorizerMock)

		mockedRepo.
			On("GetOrganizer", mock.Anything, mock.Anything, fakedOrganizerID).
			Return(fakedOrganizer, nil)

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		mockedRepo.
			On("GetIdentityProfilesByOrganizer", mock.Anything, mock.Anything, fakedOrganizerID).
			Return(fakedUsers, nil)

		ucase := usecases.IdentityUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		users, err := ucase.GetIdentityProfilesByOrganizer(context.Background(), fakedOrganizerID)

		require.NoError(t, err)
		assert.Equal(t, fakedUsers, users)

		mockedAuthorizer.AssertExpectations(t)
		mockedRepo.AssertExpectations(t)
	})

	t.Run("NoOwnership", func(t *testing.T) {
		mockedRepo := new(repositoryMock)
		mockedAuthorizer := new(authorizerMock)

		mockedRepo.
			On("GetOrganizer", mock.Anything, mock.Anything, fakedOrganizerID).
			Return(fakedOrganizer, nil)

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.NilRole, domain.ErrNoOwnership)

		ucase := usecases.IdentityUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		_, err := ucase.GetIdentityProfilesByOrganizer(context.Background(), fakedOrganizerID)

		assert.ErrorIs(t, err, domain.ErrNoOwnership)

		mockedAuthorizer.AssertExpectations(t)
		mockedRepo.AssertExpectations(t)
	})
}
