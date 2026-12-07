package usecases_test

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreateCompetitorsRejectsInvalidCounts(t *testing.T) {
	for _, number := range []int{math.MinInt, -1, 0, 501, math.MaxInt} {
		t.Run(fmt.Sprint(number), func(t *testing.T) {
			uc := usecases.CompetitorUseCase{}
			competitors, err := uc.CreateCompetitors(context.Background(), 1, number)
			assert.ErrorIs(t, err, domain.ErrInvalidData)
			assert.Nil(t, competitors)
		})
	}
}

func TestOrganizerNameLimits(t *testing.T) {
	for _, create := range []bool{false, true} {
		for _, length := range []int{32, 33} {
			name := strings.Repeat("🧗", length)
			t.Run(fmt.Sprintf("create=%t/length=%d", create, length), func(t *testing.T) {
				repo := new(repositoryMock)
				authorizer := new(authorizerMock)
				ownership := domain.OwnershipData{OrganizerID: 1}
				uc := usecases.OrganizerUseCase{Repo: repo, Authorizer: authorizer}
				if create && length <= 32 {
					authorizer.On("GetAuthentication", mock.Anything).Return(domain.Authentication{Username: "alice"}, nil)
					repo.On("GetUserByUsername", mock.Anything, nil, "alice").Return(domain.User{ID: 1}, nil)
					tx := new(transactionMock)
					repo.On("Begin").Return(tx, nil)
					repo.On("StoreOrganizer", mock.Anything, tx, domain.Organizer{Name: name}).Return(domain.Organizer{ID: 1, Name: name}, nil)
					repo.On("AddUserToOrganizer", mock.Anything, tx, domain.UserID(1), domain.OrganizerID(1)).Return(nil)
					tx.On("Commit").Return(nil)
					t.Cleanup(func() { tx.AssertExpectations(t) })
				} else if !create {
					repo.On("GetOrganizer", mock.Anything, nil, domain.OrganizerID(1)).Return(domain.Organizer{ID: 1, Ownership: ownership}, nil)
					authorizer.On("HasOwnership", mock.Anything, ownership).Return(domain.OrganizerRole, nil)
					if length <= 32 {
						repo.On("StoreOrganizer", mock.Anything, nil, domain.Organizer{ID: 1, Ownership: ownership, Name: name}).Return(domain.Organizer{Name: name}, nil)
					}
				}

				var organizer domain.Organizer
				var err error
				if create {
					organizer, err = uc.CreateOrganizer(context.Background(), domain.OrganizerTemplate{Name: " " + name + " "})
				} else {
					organizer, err = uc.PatchOrganizer(context.Background(), 1, domain.OrganizerPatch{Name: domain.NewPatch(" " + name + " ")})
				}
				if length <= 32 {
					require.NoError(t, err)
					assert.Equal(t, name, organizer.Name)
				} else {
					assert.ErrorIs(t, err, domain.ErrInvalidData)
				}
				repo.AssertExpectations(t)
				authorizer.AssertExpectations(t)
			})
		}
	}
}

func TestCompetitorNameLimits(t *testing.T) {
	for _, length := range []int{64, 65} {
		t.Run(fmt.Sprint(length), func(t *testing.T) {
			repo := new(repositoryMock)
			authorizer := new(authorizerMock)
			broker := new(eventBrokerMock)
			keeper := new(resultKeeperMock)
			id := domain.CompetitorID(1)
			ownership := domain.OwnershipData{OrganizerID: 1, CompetitorID: &id}
			competitor := domain.Competitor{ID: id, CompetitionID: 1, CategoryID: 1, Ownership: ownership, Name: "Original"}
			repo.On("GetCompetitor", mock.Anything, nil, id).Return(competitor, nil)
			authorizer.On("HasOwnership", mock.Anything, ownership).Return(domain.AdminRole, nil)
			repo.On("GetCompetition", mock.Anything, nil, domain.CompetitionID(1)).Return(domain.Competition{ID: 1}, nil)
			repo.On("GetCategory", mock.Anything, nil, domain.CategoryID(1)).Return(domain.Category{}, nil)
			name := strings.Repeat("🧗", length)
			if length <= 64 {
				competitor.Name = name
				repo.On("StoreCompetitor", mock.Anything, nil, competitor).Return(competitor, nil)
				broker.On("Dispatch", domain.CompetitionID(1), mock.Anything).Return(nil)
				keeper.On("GetResult", id).Return(domain.Result{}, domain.ErrNotFound)
			}
			uc := usecases.CompetitorUseCase{Repo: repo, Authorizer: authorizer, EventBroker: broker, ResultKeeper: keeper}
			updated, err := uc.PatchCompetitor(context.Background(), id, domain.CompetitorPatch{Name: domain.NewPatch(" " + name + " ")})
			if length <= 64 {
				require.NoError(t, err)
				assert.Equal(t, name, updated.Name)
			} else {
				assert.ErrorIs(t, err, domain.ErrInvalidData)
			}
			repo.AssertExpectations(t)
			authorizer.AssertExpectations(t)
			broker.AssertExpectations(t)
			keeper.AssertExpectations(t)
		})
	}
}

func TestRegistrationRejectsUnstorableScrubDeadline(t *testing.T) {
	repo := new(repositoryMock)
	authorizer := new(authorizerMock)
	id := domain.CompetitorID(1)
	ownership := domain.OwnershipData{OrganizerID: 1, CompetitorID: &id}
	repo.On("GetCompetitor", mock.Anything, nil, id).Return(domain.Competitor{ID: id, CompetitionID: 1, Ownership: ownership}, nil)
	authorizer.On("HasOwnership", mock.Anything, ownership).Return(domain.AdminRole, nil)
	repo.On("GetCompetition", mock.Anything, nil, domain.CompetitionID(1)).Return(domain.Competition{NameRetentionTime: 90 * 24 * time.Hour}, nil)
	repo.On("GetCategory", mock.Anything, nil, domain.CategoryID(1)).Return(domain.Category{TimeEnd: time.Unix(domain.MaxTimestampUnix, 0).Add(-90*24*time.Hour + time.Second)}, nil)
	uc := usecases.CompetitorUseCase{Repo: repo, Authorizer: authorizer}
	_, err := uc.PatchCompetitor(context.Background(), id, domain.CompetitorPatch{CategoryID: domain.NewPatch(domain.CategoryID(1))})
	assert.ErrorIs(t, err, domain.ErrInvalidData)
	repo.AssertExpectations(t)
	authorizer.AssertExpectations(t)
}

func TestDuplicateCompetitionLimits(t *testing.T) {
	for _, tc := range []struct {
		name       string
		role       domain.AuthRole
		recent     int
		old        bool
		archived   bool
		sourceName string
		wantName   string
		wantError  error
	}{
		{name: "last available slot", role: domain.OrganizerRole, recent: 9},
		{name: "quota reached", role: domain.OrganizerRole, recent: 10, wantError: domain.ErrLimitExceeded},
		{name: "admin bypasses quota", role: domain.AdminRole, recent: 10},
		{name: "old competitions excluded", role: domain.OrganizerRole, recent: 10, old: true},
		{name: "archived competitions excluded", role: domain.OrganizerRole, recent: 10, archived: true},
		{name: "unicode copy name", role: domain.OrganizerRole, sourceName: strings.Repeat("🧗", 64), wantName: strings.Repeat("🧗", 57) + " (Copy)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				repo := new(repositoryMock)
				authorizer := new(authorizerMock)
				ownership := domain.OwnershipData{OrganizerID: 1}
				source := domain.Competition{ID: 1, Ownership: ownership, Name: "Competition", Country: "SE"}
				if tc.sourceName != "" {
					source.Name = tc.sourceName
				}
				repo.On("GetCompetition", mock.Anything, nil, domain.CompetitionID(1)).Return(source, nil)
				authorizer.On("HasOwnership", mock.Anything, ownership).Return(tc.role, nil)
				if tc.role != domain.AdminRole {
					competitions := make([]domain.Competition, tc.recent)
					for i := range competitions {
						competitions[i].Created = time.Now()
						if tc.old {
							competitions[i].Created = time.Now().Add(-7 * 24 * time.Hour)
						}
						if tc.archived {
							competitions[i].ArchivedAt = time.Now()
						}
					}
					repo.On("GetCompetitionsByOrganizer", mock.Anything, nil, ownership.OrganizerID).Return(competitions, nil)
				}
				wantName := "Competition (Copy)"
				if tc.wantName != "" {
					wantName = tc.wantName
				}
				if tc.wantError == nil {
					tx := new(transactionMock)
					repo.On("Begin").Return(tx, nil)
					repo.On("StoreCompetition", mock.Anything, tx, mock.MatchedBy(func(c domain.Competition) bool {
						return c.ID == 0 && c.Name == wantName && c.DuplicatedFrom == source.ID && c.NameRetentionTime == 14*24*time.Hour
					})).Return(domain.Competition{ID: 2, Name: wantName}, nil)
					tx.On("Commit").Return(nil)
					t.Cleanup(func() { tx.AssertExpectations(t) })
				}
				uc := usecases.CompetitionUseCase{Repo: repo, Authorizer: authorizer}
				copy, err := uc.DuplicateCompetition(context.Background(), 1, domain.CompetitionDuplicationRequest{NameRetentionTime: 14 * 24 * time.Hour})
				if tc.wantError != nil {
					assert.ErrorIs(t, err, tc.wantError)
				} else {
					require.NoError(t, err)
					assert.Equal(t, wantName, copy.Name)
				}
				repo.AssertExpectations(t)
				authorizer.AssertExpectations(t)
			})
		})
	}
}
