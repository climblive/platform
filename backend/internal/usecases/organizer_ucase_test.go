package usecases_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/repository"
	"github.com/climblive/platform/backend/internal/testutils"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mariadb"
	"uuid"
)

const whitespaceCharacters = "\u0009\u000A\u000B\u000C\u000D\u0020\u0085\u00A0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200A\u2028\u2029\u202F\u205F\u3000"

func TestCreateOrganizer(t *testing.T) {
	fakedUsername := "alice"
	fakedUserID := testutils.RandomResourceID[domain.UserID]()
	fakedUser := domain.User{ID: fakedUserID, Username: fakedUsername}
	fakedAuthentication := domain.Authentication{Username: fakedUsername}
	fakedOrganizerID := testutils.RandomResourceID[domain.OrganizerID]()

	t.Run("HappyPath", func(t *testing.T) {
		mockedRepo := new(repositoryMock)
		mockedAuthorizer := new(authorizerMock)
		mockedTx := new(transactionMock)

		mockedAuthorizer.
			On("GetAuthentication", mock.Anything).
			Return(fakedAuthentication, nil)

		mockedRepo.
			On("GetUserByUsername", mock.Anything, mock.Anything, fakedUsername).
			Return(fakedUser, nil)

		mockedRepo.
			On("Begin").
			Return(mockedTx, nil)

		mockedRepo.
			On("StoreOrganizer", mock.Anything, mockedTx, domain.Organizer{
				Name: "Test Organizer",
			}).
			Return(domain.Organizer{
				ID: fakedOrganizerID,
				Ownership: domain.OwnershipData{
					OrganizerID: fakedOrganizerID,
				},
				Name: "Test Organizer",
			}, nil)

		mockedRepo.
			On("AddUserToOrganizer", mock.Anything, mockedTx, fakedUserID, fakedOrganizerID).
			Return(nil)

		mockedTx.
			On("Commit").
			Return(nil)

		ucase := usecases.OrganizerUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		organizer, err := ucase.CreateOrganizer(context.Background(), domain.OrganizerTemplate{
			Name: "Test Organizer",
		})

		require.NoError(t, err)
		assert.Equal(t, fakedOrganizerID, organizer.ID)
		assert.Equal(t, "Test Organizer", organizer.Name)
		assert.Equal(t, fakedOrganizerID, organizer.Ownership.OrganizerID)

		mockedAuthorizer.AssertExpectations(t)
		mockedRepo.AssertExpectations(t)
		mockedTx.AssertExpectations(t)
	})

	t.Run("EmptyName", func(t *testing.T) {
		mockedRepo := new(repositoryMock)

		ucase := usecases.OrganizerUseCase{
			Repo: mockedRepo,
		}

		organizer, err := ucase.CreateOrganizer(context.Background(), domain.OrganizerTemplate{
			Name: whitespaceCharacters,
		})

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.Equal(t, domain.Organizer{}, organizer)

		mockedRepo.AssertExpectations(t)
	})

	t.Run("CompetitorCannotCreateOrganizer", func(t *testing.T) {
		mockedRepo := new(repositoryMock)
		mockedAuthorizer := new(authorizerMock)

		mockedAuthorizer.
			On("GetAuthentication", mock.Anything).
			Return(domain.Authentication{
				Regcode: "ABCD0001",
			}, nil)

		ucase := usecases.OrganizerUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		organizer, err := ucase.CreateOrganizer(context.Background(), domain.OrganizerTemplate{
			Name: "Test Organizer",
		})

		assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
		assert.Equal(t, domain.Organizer{}, organizer)

		mockedAuthorizer.AssertExpectations(t)
		mockedRepo.AssertExpectations(t)
	})
}

func TestLeaveOrganizer(t *testing.T) {
	organizerID := testutils.RandomResourceID[domain.OrganizerID]()
	userID := testutils.RandomResourceID[domain.UserID]()
	otherUserID := testutils.RandomResourceID[domain.UserID]()

	for _, tc := range []struct {
		name      string
		memberIDs []domain.UserID
		admin     bool
		memberErr error
		removeErr error
		commitErr error
		wantErr   error
	}{
		{
			name:      "HappyPath",
			memberIDs: []domain.UserID{userID, otherUserID},
		},
		{
			name:      "LastMemberCannotLeave",
			memberIDs: []domain.UserID{userID},
			wantErr:   domain.ErrLastOrganizerMember,
		},
		{
			name:      "NonMemberCannotLeave",
			memberIDs: []domain.UserID{otherUserID},
			wantErr:   domain.ErrNoOwnership,
		},
		{
			name:      "AdminMustBeAMember",
			memberIDs: []domain.UserID{otherUserID},
			admin:     true,
			wantErr:   domain.ErrNoOwnership,
		},
		{
			name:    "MissingOrganizer",
			wantErr: domain.ErrNoOwnership,
		},
		{
			name:      "ReadMembersFails",
			memberErr: errMock,
			wantErr:   errMock,
		},
		{
			name:      "RemoveMemberFails",
			memberIDs: []domain.UserID{userID, otherUserID},
			removeErr: errMock,
			wantErr:   errMock,
		},
		{
			name:      "CommitFails",
			memberIDs: []domain.UserID{userID, otherUserID},
			commitErr: errMock,
			wantErr:   errMock,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mockedRepo := new(repositoryMock)
			mockedAuthorizer := new(authorizerMock)
			mockedTx := new(transactionMock)

			mockedAuthorizer.On("GetAuthentication", mock.Anything).
				Return(domain.Authentication{Username: "alice"}, nil).Once()
			mockedRepo.On("GetUserByUsername", mock.Anything, nil, "alice").
				Return(domain.User{ID: userID, Admin: tc.admin}, nil).Once()
			mockedRepo.On("Begin").Return(mockedTx, nil).Once()
			membersCall := mockedRepo.On("GetOrganizerMemberIDsForUpdate", mock.Anything, mockedTx, organizerID).
				Return(tc.memberIDs, tc.memberErr).Once()
			mockedTx.On("Rollback").Return().Once()

			if tc.memberErr == nil && slices.Contains(tc.memberIDs, userID) && len(tc.memberIDs) > 1 {
				removeCall := mockedRepo.On("RemoveUserFromOrganizer", mock.Anything, mockedTx, userID, organizerID).
					Return(tc.removeErr).Once().NotBefore(membersCall)
				if tc.removeErr == nil {
					mockedTx.On("Commit").Return(tc.commitErr).Once().NotBefore(removeCall)
				}
			}

			ucase := usecases.OrganizerUseCase{Repo: mockedRepo, Authorizer: mockedAuthorizer}
			err := ucase.LeaveOrganizer(t.Context(), organizerID)

			if tc.wantErr == nil {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, tc.wantErr)
			}
			mockedAuthorizer.AssertExpectations(t)
			mockedRepo.AssertExpectations(t)
			mockedTx.AssertExpectations(t)
		})
	}

	t.Run("AuthenticationAndSetupErrors", func(t *testing.T) {
		for _, tc := range []struct {
			name           string
			authentication domain.Authentication
			authErr        error
			userErr        error
			beginErr       error
			wantErr        error
		}{
			{name: "Unauthenticated", authErr: domain.ErrNotAuthenticated, wantErr: domain.ErrNotAuthenticated},
			{name: "EmptyUsername", wantErr: domain.ErrNotAuthenticated},
			{name: "Competitor", authentication: domain.Authentication{Regcode: "ABCD0001"}, wantErr: domain.ErrNotAuthenticated},
			{name: "MissingUser", authentication: domain.Authentication{Username: "alice"}, userErr: domain.ErrNotFound, wantErr: domain.ErrNotFound},
			{name: "BeginFails", authentication: domain.Authentication{Username: "alice"}, beginErr: errMock, wantErr: errMock},
		} {
			t.Run(tc.name, func(t *testing.T) {
				mockedRepo := new(repositoryMock)
				mockedAuthorizer := new(authorizerMock)
				mockedAuthorizer.On("GetAuthentication", mock.Anything).
					Return(tc.authentication, tc.authErr).Once()

				if tc.authErr == nil && tc.authentication.Username != "" {
					mockedRepo.On("GetUserByUsername", mock.Anything, nil, tc.authentication.Username).
						Return(domain.User{ID: userID}, tc.userErr).Once()
					if tc.userErr == nil {
						mockedRepo.On("Begin").Return((*transactionMock)(nil), tc.beginErr).Once()
					}
				}

				ucase := usecases.OrganizerUseCase{Repo: mockedRepo, Authorizer: mockedAuthorizer}
				require.ErrorIs(t, ucase.LeaveOrganizer(t.Context(), organizerID), tc.wantErr)
				mockedAuthorizer.AssertExpectations(t)
				mockedRepo.AssertExpectations(t)
			})
		}
	})
}

func TestLeaveOrganizerConcurrentRequests(t *testing.T) {
	ctx := t.Context()
	container, err := mariadb.Run(ctx, "mariadb:10.11",
		mariadb.WithDatabase("climblive"),
		mariadb.WithUsername("climblive"),
		mariadb.WithPassword("password"),
		mariadb.WithScripts(filepath.Join("..", "..", "database", "climblive.sql")),
	)
	testcontainers.CleanupContainer(t, container)
	require.NoError(t, err)
	host, err := container.Host(ctx)
	require.NoError(t, err)
	port, err := container.MappedPort(ctx, "3306/tcp")
	require.NoError(t, err)
	repo, err := repository.NewDatabase("climblive", "password", host, int(port.Num()), "climblive")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, repo.Handle.Close()) })

	organizer, err := repo.StoreOrganizer(ctx, nil, domain.Organizer{Name: "Test organizer"})
	require.NoError(t, err)
	users := make([]domain.User, 0, 2)
	for _, username := range []string{"alice", "bob"} {
		user, err := repo.StoreUser(ctx, nil, domain.User{Username: username})
		require.NoError(t, err)
		require.NoError(t, repo.AddUserToOrganizer(ctx, nil, user.ID, organizer.ID))
		users = append(users, user)
	}

	start := make(chan struct{})
	results := make(chan error, len(users))
	for _, user := range users {
		mockedAuthorizer := new(authorizerMock)
		mockedAuthorizer.On("GetAuthentication", mock.Anything).
			Return(domain.Authentication{Username: user.Username}, nil).Once()
		t.Cleanup(func() { mockedAuthorizer.AssertExpectations(t) })
		ucase := usecases.OrganizerUseCase{Repo: repo, Authorizer: mockedAuthorizer}
		go func() {
			<-start
			results <- ucase.LeaveOrganizer(ctx, organizer.ID)
		}()
	}
	close(start)

	successes := 0
	for range users {
		err := <-results
		if err == nil {
			successes++
		} else {
			require.ErrorIs(t, err, domain.ErrLastOrganizerMember)
		}
	}
	require.Equal(t, 1, successes)
	members, err := repo.GetUsersByOrganizer(ctx, nil, organizer.ID)
	require.NoError(t, err)
	require.Len(t, members, 1)
	for _, originalUser := range users {
		user, err := repo.GetUserByUsername(ctx, nil, originalUser.Username)
		require.NoError(t, err)
		if user.ID == members[0].ID {
			require.Len(t, user.Organizers, 1)
		} else {
			require.NotNil(t, user.Organizers)
			require.Empty(t, user.Organizers)
		}
	}
}

func TestGetOrganizer(t *testing.T) {
	fakedOrganizerID := testutils.RandomResourceID[domain.OrganizerID]()
	fakedOwnership := domain.OwnershipData{OrganizerID: fakedOrganizerID}
	fakedOrganizer := domain.Organizer{ID: fakedOrganizerID, Ownership: fakedOwnership}

	t.Run("HappyPath", func(t *testing.T) {
		mockedRepo := new(repositoryMock)
		mockedAuthorizer := new(authorizerMock)

		mockedRepo.
			On("GetOrganizer", mock.Anything, mock.Anything, fakedOrganizerID).
			Return(fakedOrganizer, nil)

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		ucase := usecases.OrganizerUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		organizer, err := ucase.GetOrganizer(context.Background(), fakedOrganizerID)

		require.NoError(t, err)
		assert.Equal(t, fakedOrganizer, organizer)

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

		ucase := usecases.OrganizerUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		organizer, err := ucase.GetOrganizer(context.Background(), fakedOrganizerID)

		assert.ErrorIs(t, err, domain.ErrNoOwnership)
		assert.Equal(t, domain.Organizer{}, organizer)

		mockedAuthorizer.AssertExpectations(t)
		mockedRepo.AssertExpectations(t)
	})
}

func TestGetOrganizerInvitesByOrganizer(t *testing.T) {
	fakedOrganizerID := testutils.RandomResourceID[domain.OrganizerID]()
	fakedOwnership := domain.OwnershipData{OrganizerID: fakedOrganizerID}
	fakedOrganizer := domain.Organizer{ID: fakedOrganizerID, Ownership: fakedOwnership}
	fakedInvites := []domain.OrganizerInvite{
		{ID: domain.OrganizerInviteID(uuid.New())},
		{ID: domain.OrganizerInviteID(uuid.New())},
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
			On("GetOrganizerInvitesByOrganizer", mock.Anything, mock.Anything, fakedOrganizerID).
			Return(fakedInvites, nil)

		ucase := usecases.OrganizerUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		invites, err := ucase.GetOrganizerInvitesByOrganizer(context.Background(), fakedOrganizerID)

		require.NoError(t, err)
		assert.Equal(t, fakedInvites, invites)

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

		ucase := usecases.OrganizerUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		invites, err := ucase.GetOrganizerInvitesByOrganizer(context.Background(), fakedOrganizerID)

		assert.ErrorIs(t, err, domain.ErrNoOwnership)
		assert.Nil(t, invites)

		mockedAuthorizer.AssertExpectations(t)
		mockedRepo.AssertExpectations(t)
	})
}

func TestGetOrganizerInvite(t *testing.T) {
	fakedInviteID := domain.OrganizerInviteID(uuid.New())
	fakedInvite := domain.OrganizerInvite{ID: fakedInviteID}

	t.Run("HappyPath", func(t *testing.T) {
		mockedRepo := new(repositoryMock)

		mockedRepo.
			On("GetOrganizerInvite", mock.Anything, mock.Anything, fakedInviteID).
			Return(fakedInvite, nil)

		ucase := usecases.OrganizerUseCase{
			Repo: mockedRepo,
		}

		invite, err := ucase.GetOrganizerInvite(context.Background(), fakedInviteID)

		require.NoError(t, err)
		assert.Equal(t, fakedInvite, invite)

		mockedRepo.AssertExpectations(t)
	})
}

func TestDeleteOrganizerInvite(t *testing.T) {
	fakedInviteID := domain.OrganizerInviteID(uuid.New())
	fakedInvite := domain.OrganizerInvite{ID: fakedInviteID}

	t.Run("HappyPath", func(t *testing.T) {
		mockedRepo := new(repositoryMock)

		mockedRepo.
			On("GetOrganizerInvite", mock.Anything, mock.Anything, fakedInviteID).
			Return(fakedInvite, nil)

		mockedRepo.
			On("DeleteOrganizerInvite", mock.Anything, mock.Anything, fakedInviteID).
			Return(nil)

		ucase := usecases.OrganizerUseCase{
			Repo: mockedRepo,
		}

		err := ucase.DeleteOrganizerInvite(context.Background(), fakedInviteID)

		require.NoError(t, err)

		mockedRepo.AssertExpectations(t)
	})
}

func TestCreateOrganizerInvite(t *testing.T) {
	fakedOrganizerID := testutils.RandomResourceID[domain.OrganizerID]()
	fakedOwnership := domain.OwnershipData{OrganizerID: fakedOrganizerID}
	fakedOrganizer := domain.Organizer{ID: fakedOrganizerID, Ownership: fakedOwnership}
	fakedInviteID := domain.OrganizerInviteID(uuid.New())

	t.Run("HappyPath", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			mockedRepo := new(repositoryMock)
			mockedAuthorizer := new(authorizerMock)
			mockedUUIDGenerator := new(uuidGeneratorMock)

			mockedRepo.
				On("GetOrganizer", mock.Anything, mock.Anything, fakedOrganizerID).
				Return(fakedOrganizer, nil)

			mockedAuthorizer.
				On("HasOwnership", mock.Anything, fakedOwnership).
				Return(domain.OrganizerRole, nil)

			mockedUUIDGenerator.
				On("Generate").
				Return(uuid.UUID(fakedInviteID))

			mockedRepo.
				On("StoreOrganizerInvite", mock.Anything, mock.Anything, domain.OrganizerInvite{
					ID:          fakedInviteID,
					OrganizerID: fakedOrganizerID,
					ExpiresAt:   time.Now().Add(7 * 24 * time.Hour),
				}).
				Return(nil)

			ucase := usecases.OrganizerUseCase{
				Repo:          mockedRepo,
				Authorizer:    mockedAuthorizer,
				UUIDGenerator: mockedUUIDGenerator,
			}

			invite, err := ucase.CreateOrganizerInvite(context.Background(), fakedOrganizerID)

			require.NoError(t, err)
			assert.Equal(t, fakedOrganizerID, invite.OrganizerID)
			assert.Equal(t, fakedInviteID, invite.ID)
			assert.Equal(t, time.Now().Add(7*24*time.Hour), invite.ExpiresAt)

			mockedUUIDGenerator.AssertExpectations(t)
			mockedAuthorizer.AssertExpectations(t)
			mockedRepo.AssertExpectations(t)
		})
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

		ucase := usecases.OrganizerUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		invite, err := ucase.CreateOrganizerInvite(context.Background(), fakedOrganizerID)

		assert.ErrorIs(t, err, domain.ErrNoOwnership)
		assert.Equal(t, domain.OrganizerInvite{}, invite)

		mockedAuthorizer.AssertExpectations(t)
		mockedRepo.AssertExpectations(t)
	})
}

func TestAcceptOrganizerInvite(t *testing.T) {
	fakedInviteID := domain.OrganizerInviteID(uuid.New())
	fakedOrganizerID := testutils.RandomResourceID[domain.OrganizerID]()
	fakedUserID := testutils.RandomResourceID[domain.UserID]()
	fakedUsername := "alice"

	t.Run("HappyPath", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			mockedRepo := new(repositoryMock)
			mockedAuthorizer := new(authorizerMock)
			mockedTx := new(transactionMock)

			fakedInvite := domain.OrganizerInvite{
				ID:          fakedInviteID,
				OrganizerID: fakedOrganizerID,
				ExpiresAt:   time.Now().Add(time.Nanosecond),
			}

			fakedUser := domain.User{ID: fakedUserID, Username: fakedUsername}

			mockedRepo.
				On("GetOrganizerInvite", mock.Anything, mock.Anything, fakedInviteID).
				Return(fakedInvite, nil)

			mockedAuthorizer.
				On("GetAuthentication", mock.Anything).
				Return(domain.Authentication{Username: fakedUsername}, nil)

			mockedRepo.
				On("GetUserByUsername", mock.Anything, mock.Anything, fakedUsername).
				Return(fakedUser, nil)

			mockedRepo.
				On("Begin").
				Return(mockedTx, nil)

			mockedRepo.
				On("AddUserToOrganizer", mock.Anything, mockedTx, fakedUserID, fakedOrganizerID).
				Return(nil)

			mockedRepo.
				On("DeleteOrganizerInvite", mock.Anything, mockedTx, fakedInviteID).
				Return(nil)

			mockedTx.
				On("Commit").
				Return(nil)

			ucase := usecases.OrganizerUseCase{
				Repo:       mockedRepo,
				Authorizer: mockedAuthorizer,
			}

			err := ucase.AcceptOrganizerInvite(context.Background(), fakedInviteID)

			require.NoError(t, err)

			mockedAuthorizer.AssertExpectations(t)
			mockedRepo.AssertExpectations(t)
			mockedTx.AssertExpectations(t)
		})
	})

	t.Run("ExpiredInvite", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			mockedRepo := new(repositoryMock)

			fakedInvite := domain.OrganizerInvite{
				ID:          fakedInviteID,
				OrganizerID: fakedOrganizerID,
				ExpiresAt:   time.Now(),
			}

			mockedRepo.
				On("GetOrganizerInvite", mock.Anything, mock.Anything, fakedInviteID).
				Return(fakedInvite, nil)

			ucase := usecases.OrganizerUseCase{
				Repo: mockedRepo,
			}

			err := ucase.AcceptOrganizerInvite(context.Background(), fakedInviteID)

			assert.ErrorIs(t, err, domain.ErrExpired)

			mockedRepo.AssertExpectations(t)
		})
	})
}

func TestPatchOrganizer(t *testing.T) {
	fakedOrganizerID := testutils.RandomResourceID[domain.OrganizerID]()
	fakedOwnership := domain.OwnershipData{OrganizerID: fakedOrganizerID}
	fakedOrganizer := domain.Organizer{
		ID:        fakedOrganizerID,
		Ownership: fakedOwnership,
		Name:      "Old Name",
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
			On("StoreOrganizer", mock.Anything, mock.Anything, domain.Organizer{
				ID:        fakedOrganizerID,
				Ownership: fakedOwnership,
				Name:      "New Name",
			}).
			Return(domain.Organizer{
				ID:        fakedOrganizerID,
				Ownership: fakedOwnership,
				Name:      "New Name",
			}, nil)

		ucase := usecases.OrganizerUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		patch := domain.OrganizerPatch{
			Name: domain.NewPatch("New Name"),
		}

		organizer, err := ucase.PatchOrganizer(context.Background(), fakedOrganizerID, patch)

		require.NoError(t, err)
		assert.Equal(t, "New Name", organizer.Name)

		mockedAuthorizer.AssertExpectations(t)
		mockedRepo.AssertExpectations(t)
	})

	t.Run("EmptyName", func(t *testing.T) {
		mockedRepo := new(repositoryMock)
		mockedAuthorizer := new(authorizerMock)

		mockedRepo.
			On("GetOrganizer", mock.Anything, mock.Anything, fakedOrganizerID).
			Return(fakedOrganizer, nil)

		mockedAuthorizer.
			On("HasOwnership", mock.Anything, fakedOwnership).
			Return(domain.OrganizerRole, nil)

		ucase := usecases.OrganizerUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		patch := domain.OrganizerPatch{
			Name: domain.NewPatch(whitespaceCharacters),
		}

		organizer, err := ucase.PatchOrganizer(context.Background(), fakedOrganizerID, patch)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.Equal(t, domain.Organizer{}, organizer)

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

		ucase := usecases.OrganizerUseCase{
			Repo:       mockedRepo,
			Authorizer: mockedAuthorizer,
		}

		patch := domain.OrganizerPatch{
			Name: domain.NewPatch("New Name"),
		}

		_, err := ucase.PatchOrganizer(context.Background(), fakedOrganizerID, patch)

		assert.ErrorIs(t, err, domain.ErrNoOwnership)

		mockedAuthorizer.AssertExpectations(t)
		mockedRepo.AssertExpectations(t)
	})
}
