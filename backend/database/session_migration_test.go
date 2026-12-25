package database_test

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/authorizer"
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/handlers/rest"
	"github.com/climblive/platform/backend/internal/repository"
	"github.com/climblive/platform/backend/internal/roles"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mariadb"
)

func TestSessionMigrationAndAdminCutover(t *testing.T) {
	ctx := t.Context()
	container, err := mariadb.Run(ctx, "mariadb:10.11", mariadb.WithDatabase("climblive"), mariadb.WithUsername("climblive"), mariadb.WithPassword("password"))
	testcontainers.CleanupContainer(t, container)
	require.NoError(t, err)
	host, err := container.Host(ctx)
	require.NoError(t, err)
	port, err := container.MappedPort(ctx, "3306")
	require.NoError(t, err)
	portNumber, err := strconv.Atoi(port.Port())
	require.NoError(t, err)
	db, err := repository.NewDatabase("climblive", "password", host, portNumber, "climblive")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Handle.Close()) })
	provider, err := goose.NewProvider(goose.DialectMySQL, db.Handle, os.DirFS("../cmd/api/migrations"))
	require.NoError(t, err)
	_, err = provider.UpTo(ctx, 53)
	require.NoError(t, err)
	for _, query := range []string{
		`INSERT INTO user (id, username, admin) VALUES (1, 'alice', 1), (2, 'bob', 0)`,
		`INSERT INTO organizer (id, name) VALUES (1, 'Existing organizer')`,
		`INSERT INTO user_organizer (user_id, organizer_id) VALUES (1, 1)`,
		`INSERT INTO competition (id, organizer_id, name, qualifying_problems, finalists) VALUES ('019b4000-0000-7000-8000-000000000001', 1, 'Existing competition', 0, 0)`,
	} {
		_, err := db.Handle.ExecContext(ctx, query)
		require.NoError(t, err)
	}
	_, err = provider.Up(ctx)
	require.NoError(t, err)
	service := &sessions.Service{Repo: db}
	auth := authorizer.NewAuthorizer(db, service)
	decoder := new(bridgeDecoderMock)
	aliceClaims := domain.CognitoClaims{Username: "alice", Subject: uuid.NewV4().String()}
	bobClaims := domain.CognitoClaims{Username: "bob", Subject: uuid.NewV4().String()}
	decoder.On("Decode", "alice-token").Return(aliceClaims, nil)
	decoder.On("Decode", "bob-token").Return(bobClaims, nil)
	decoder.On("Decode", "bad-token").Return(domain.CognitoClaims{}, domain.ErrNotAuthenticated)
	uc := &usecases.SessionUseCase{Repo: db, Decoder: decoder, Sessions: service}
	mux := rest.NewMux()
	security, err := rest.RequestSecurity("https://climblive.app")
	require.NoError(t, err)
	mux.RegisterMiddleware(security)
	rest.InstallSessionHandler(mux, uc, service)
	mux.RegisterMiddleware(auth.Middleware)
	rest.InstallUserHandler(mux, &usecases.UserUseCase{Repo: db, Authorizer: auth})
	competitionID := uuid.MustParse("019b4000-0000-7000-8000-000000000001")
	competition, err := db.GetCompetition(ctx, nil, competitionID)
	require.NoError(t, err)
	mux.HandleFunc(http.MethodGet, "/protected", func(w http.ResponseWriter, r *http.Request) {
		if err := auth.Authorize(r.Context(), domain.ManageCompetition, domain.CompetitionScope(competition)); err != nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	request := func(method, path, token string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, "https://climblive.app"+path, nil)
		r.Header.Set("Origin", "https://climblive.app")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	assert.Equal(t, http.StatusUnauthorized, request("POST", "/auth/cognito", "bad-token", nil).Code)
	missingImport := request("POST", "/auth/cognito", "alice-token", nil)
	assert.Equal(t, http.StatusForbidden, missingImport.Code)
	assert.Contains(t, missingImport.Body.String(), "identity_import_required")
	_, err = db.Handle.ExecContext(ctx, `UPDATE identity JOIN cognito_identity ON cognito_identity.identity_id = identity.id SET email = CONCAT(cognito_identity.username, '@example.invalid')`)
	require.NoError(t, err)
	login := request("POST", "/auth/cognito", "alice-token", nil)
	require.Equal(t, http.StatusNoContent, login.Code)
	require.Len(t, login.Result().Cookies(), 1)
	aliceCookie := login.Result().Cookies()[0]
	aliceSession, alice, renewed, err := service.Resolve(ctx, aliceCookie.Value)
	require.NoError(t, err)
	assert.False(t, renewed)
	assert.Equal(t, sessions.NamedLifetime, aliceSession.ExpiresAt.Sub(aliceSession.CreatedAt))
	var storedHash []byte
	require.NoError(t, db.Handle.QueryRowContext(ctx, `SELECT secret_hash FROM session WHERE id = ?`, aliceSession.ID.String()).Scan(&storedHash))
	assert.Equal(t, aliceSession.SecretHash[:], storedHash)
	assert.Len(t, storedHash, 32)
	assert.NotEqual(t, []byte(aliceCookie.Value), storedHash)
	assert.Equal(t, http.StatusForbidden, request("GET", "/protected", "", aliceCookie).Code)
	assert.Equal(t, http.StatusForbidden, request("GET", "/protected", "alice-token", nil).Code)
	selfResponse := request("GET", "/users/self", "", aliceCookie)
	require.Equal(t, http.StatusOK, selfResponse.Code)
	var self domain.User
	require.NoError(t, json.Unmarshal(selfResponse.Body.Bytes(), &self))
	assert.EqualValues(t, 1, self.ID)
	assert.Equal(t, "alice", self.Username)
	assert.False(t, self.Admin)
	assert.Empty(t, self.Organizers)
	competitions, err := db.GetCompetitionsByUser(ctx, nil, self.ID)
	require.NoError(t, err)
	assert.Empty(t, competitions)
	tx, err := db.Begin()
	require.NoError(t, err)
	assigner := roles.Assigner{Repo: db}
	require.NoError(t, assigner.Assign(ctx, tx, alice.ID, domain.OrganizerRole, domain.OrganizerResource(1)))
	require.NoError(t, tx.Commit())
	assert.Equal(t, http.StatusNoContent, request("GET", "/protected", "", aliceCookie).Code)
	competitions, err = db.GetCompetitionsByUser(ctx, nil, self.ID)
	require.NoError(t, err)
	require.Len(t, competitions, 1)
	assert.Equal(t, competitionID, competitions[0].ID)
	_, err = db.Handle.ExecContext(ctx, `DELETE FROM identity_organizer WHERE identity_id = ?`, alice.ID.String())
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, request("GET", "/protected", "", aliceCookie).Code)
	tx, err = db.Begin()
	require.NoError(t, err)
	require.NoError(t, db.AddUserToOrganizer(ctx, tx, self.ID, 1))
	require.NoError(t, assigner.Assign(ctx, tx, alice.ID, domain.AdminRole, domain.PlatformResource{}))
	require.NoError(t, tx.Commit())
	selfResponse = request("GET", "/users/self", "", aliceCookie)
	require.Equal(t, http.StatusOK, selfResponse.Code)
	require.NoError(t, json.Unmarshal(selfResponse.Body.Bytes(), &self))
	assert.True(t, self.Admin)
	require.Len(t, self.Organizers, 1)
	_, err = db.Handle.ExecContext(ctx, `DELETE FROM identity_admin WHERE identity_id = ?`, alice.ID.String())
	require.NoError(t, err)
	_, err = db.Handle.ExecContext(ctx, `UPDATE session SET last_seen_at = ?, expires_at = ? WHERE id = ?`, time.Now().Add(-sessions.RenewalInterval-time.Second), time.Now().Add(time.Hour), aliceSession.ID.String())
	require.NoError(t, err)
	renewal := request("GET", "/auth/identity", "", aliceCookie)
	require.Equal(t, http.StatusOK, renewal.Code)
	require.Len(t, renewal.Result().Cookies(), 1)
	var expiresAt time.Time
	require.NoError(t, db.Handle.QueryRowContext(ctx, `SELECT expires_at FROM session WHERE id = ?`, aliceSession.ID.String()).Scan(&expiresAt))
	assert.Equal(t, expiresAt.Unix(), renewal.Result().Cookies()[0].Expires.Unix())
	assert.Empty(t, request("GET", "/auth/identity", "", aliceCookie).Result().Cookies())
	otherDB, err := repository.NewDatabase("climblive", "password", host, portNumber, "climblive")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, otherDB.Handle.Close()) })
	restarted := &sessions.Service{Repo: otherDB}
	persisted, _, _, err := restarted.Resolve(ctx, aliceCookie.Value)
	require.NoError(t, err)
	assert.Equal(t, aliceSession.ID, persisted.ID)
	decoder.On("Decode", "bob-collision").Return(domain.CognitoClaims{Username: "bob", Subject: aliceClaims.Subject}, nil)
	assert.Equal(t, http.StatusUnauthorized, request("POST", "/auth/cognito", "bob-collision", aliceCookie).Code)
	assert.Equal(t, http.StatusOK, request("GET", "/auth/identity", "", aliceCookie).Code)
	switched := request("POST", "/auth/cognito", "bob-token", aliceCookie)
	require.Equal(t, http.StatusNoContent, switched.Code)
	bobCookie := switched.Result().Cookies()[0]
	assert.NotEqual(t, aliceCookie.Value, bobCookie.Value)
	assert.Equal(t, http.StatusUnauthorized, request("GET", "/auth/identity", "", aliceCookie).Code)
	bobSession, bob, _, err := service.Resolve(ctx, bobCookie.Value)
	require.NoError(t, err)
	assert.NotEqual(t, alice.ID, bob.ID)
	assert.NotEqual(t, aliceSession.ID, bobSession.ID)
	assert.Equal(t, http.StatusForbidden, request("GET", "/protected", "", bobCookie).Code)
	logout := request("POST", "/auth/logout", "", bobCookie)
	require.Equal(t, http.StatusNoContent, logout.Code)
	assert.Equal(t, -1, logout.Result().Cookies()[0].MaxAge)
	assert.Equal(t, http.StatusUnauthorized, request("GET", "/auth/identity", "", bobCookie).Code)
	assert.Equal(t, http.StatusNoContent, request("POST", "/auth/logout", "", bobCookie).Code)
	assert.Equal(t, http.StatusNoContent, request("POST", "/auth/logout", "", nil).Code)
	assert.Equal(t, http.StatusUnauthorized, request("GET", "/auth/identity", "", nil).Code)
	var count int
	require.NoError(t, db.Handle.QueryRowContext(ctx, `SELECT COUNT(*) FROM session`).Scan(&count))
	assert.Equal(t, 2, count)
}

type bridgeDecoderMock struct{ mock.Mock }

func (m *bridgeDecoderMock) Decode(token string) (domain.CognitoClaims, error) {
	args := m.Called(token)
	return args.Get(0).(domain.CognitoClaims), args.Error(1)
}
