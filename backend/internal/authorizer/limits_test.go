package authorizer_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/climblive/platform/backend/internal/authorizer"
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestProvisionedUserNameLimits(t *testing.T) {
	for _, tc := range []struct {
		name          string
		username      string
		organizerName string
		wantError     error
	}{
		{"short username", "alice", "alice's organizer", domain.ErrNoOwnership},
		{"long username", strings.Repeat("a", 64), strings.Repeat("a", 20) + "'s organizer", domain.ErrNoOwnership},
		{"unicode username", strings.Repeat("🧗", 64), strings.Repeat("🧗", 20) + "'s organizer", domain.ErrNoOwnership},
		{"username too long", strings.Repeat("a", 65), "", domain.ErrInvalidData},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := new(repositoryMock)
			decoder := new(jwtDecoderMock)
			repo.On("GetUserByUsername", mock.Anything, nil, tc.username).Return(domain.User{}, domain.ErrNotFound)
			decoder.On("Decode", "token").Return(authorizer.Claims{Username: tc.username}, nil)
			if tc.organizerName != "" {
				tx := new(transactionMock)
				repo.On("Begin").Return(tx, nil)
				repo.On("StoreOrganizer", mock.Anything, tx, domain.Organizer{Name: tc.organizerName}).Return(domain.Organizer{ID: 1}, nil)
				repo.On("StoreUser", mock.Anything, tx, domain.User{Username: tc.username}).Return(domain.User{ID: 1}, nil)
				repo.On("AddUserToOrganizer", mock.Anything, tx, domain.UserID(1), domain.OrganizerID(1)).Return(nil)
				tx.On("Commit").Return(nil)
				t.Cleanup(func() { tx.AssertExpectations(t) })
			}
			auth := authorizer.NewAuthorizer(repo, decoder)
			handler := auth.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				_, err := auth.HasOwnership(r.Context(), domain.OwnershipData{})
				assert.ErrorIs(t, err, tc.wantError)
			}))
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.Header.Set("Authorization", "Bearer token")
			handler.ServeHTTP(httptest.NewRecorder(), request)
			repo.AssertExpectations(t)
			decoder.AssertExpectations(t)
		})
	}
}
