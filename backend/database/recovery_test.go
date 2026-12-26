package database_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"uuid"

	"github.com/climblive/platform/backend/internal/authorizer"
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/grantjwt"
	"github.com/climblive/platform/backend/internal/grants"
	"github.com/climblive/platform/backend/internal/handlers/rest"
	"github.com/climblive/platform/backend/internal/repository"
	"github.com/climblive/platform/backend/internal/roles"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mariadb"
)

func TestRecoverySessionsAndAtomicAssociations(t *testing.T) {
	ctx := t.Context()
	container, err := mariadb.Run(ctx, "mariadb:10.11", mariadb.WithDatabase("climblive"), mariadb.WithUsername("climblive"), mariadb.WithPassword("password"))
	testcontainers.CleanupContainer(t, container)
	require.NoError(t, err)
	host, err := container.Host(ctx)
	require.NoError(t, err)
	port, err := container.MappedPort(ctx, "3306/tcp")
	require.NoError(t, err)
	repo, err := repository.NewDatabase("climblive", "password", host, int(port.Num()), "climblive")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, repo.Handle.Close()) })
	provider, err := goose.NewProvider(goose.DialectMySQL, repo.Handle, os.DirFS("../cmd/api/migrations"))
	require.NoError(t, err)
	_, err = provider.Up(ctx)
	require.NoError(t, err)
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := repo.Handle.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	competitionID, organizerID, oldIdentity := uuid.NewV4(), uuid.NewV4(), uuid.NewV4()
	exec(`INSERT INTO organizer (id, name) VALUES (1, 'Organizer')`)
	exec(`INSERT INTO competition (id, organizer_id, name, qualifying_problems, finalists) VALUES (?, 1, 'Competition', 0, 0)`, competitionID.String())
	exec(`INSERT INTO competitor (id, organizer_id, competition_id, name, entered) VALUES (10, 1, ?, 'Alice', NOW()), (11, 1, ?, 'Bob', NOW())`, competitionID.String(), competitionID.String())
	exec(`INSERT INTO result (competitor_id, timestamp, score, placement, finalist, rank_order) VALUES (10, NOW(), '100p', 1, 1, 1)`)
	exec(`INSERT INTO ticket (competition_id, registration_code, competitor_id, claimed_at) VALUES (?, '12345678', 10, NOW())`, competitionID.String())
	exec(`INSERT INTO identity (id, email) VALUES (?, 'organizer@example.invalid'), (?, NULL)`, organizerID.String(), oldIdentity.String())
	exec(`INSERT INTO identity_organizer (identity_id, organizer_id, verified_email) VALUES (?, 1, 'organizer@example.invalid')`, organizerID.String())
	exec(`INSERT INTO identity_competitor (identity_id, competition_id, competitor_id) VALUES (?, ?, 10)`, oldIdentity.String(), competitionID.String())
	service := &sessions.Service{Repo: repo}
	tx, err := repo.Begin()
	require.NoError(t, err)
	_, organizerSecret, err := service.Establish(ctx, tx, domain.Identity{ID: organizerID, Email: "organizer@example.invalid"}, "")
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	auth := authorizer.NewAuthorizer(repo, service)
	codec, err := grantjwt.New("https://climblive.app", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	uc := &usecases.RecoveryUseCase{Repo: repo, Authorizer: auth, Sessions: service, Grants: &grants.Service{Codec: codec}, Roles: &roles.Assigner{Repo: repo}}
	mux := rest.NewMux()
	security, err := rest.RequestSecurity("https://climblive.app")
	require.NoError(t, err)
	mux.RegisterMiddleware(security)
	mux.RegisterMiddleware(auth.Middleware)
	rest.InstallRecoveryHandler(mux, uc)
	request := func(method, path, secret string, body any) *httptest.ResponseRecorder {
		data, err := json.Marshal(body)
		require.NoError(t, err)
		r := httptest.NewRequest(method, "https://climblive.app"+path, bytes.NewReader(data))
		r.Header.Set("Origin", "https://climblive.app")
		r.Header.Set("Content-Type", "application/json")
		if secret != "" {
			r.AddCookie(&http.Cookie{Name: sessions.CookieName, Value: secret})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	issue := func(id string) string {
		w := request(http.MethodPost, "/competitors/"+id+"/recovery", organizerSecret, nil)
		require.Equal(t, http.StatusOK, w.Code)
		var signed domain.SignedToken
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &signed))
		return signed.Token
	}
	firstGrant, secondGrant := issue("10"), issue("11")
	assert.Equal(t, http.StatusForbidden, request(http.MethodGet, "/competitors/10/associations", "", nil).Code)
	assert.Equal(t, http.StatusForbidden, request(http.MethodGet, "/competitors/10/associations", firstGrant, nil).Code)
	assert.Equal(t, http.StatusMethodNotAllowed, request(http.MethodGet, "/grants/exchange", "", nil).Code)
	assert.Equal(t, http.StatusForbidden, request(http.MethodPost, "/grants/exchange", "", map[string]any{"token": "invalid"}).Code)
	var identities int
	require.NoError(t, repo.Handle.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity`).Scan(&identities))
	assert.Equal(t, 2, identities)
	exchange := func(grant, secret string) (domain.RecoveryConfirmation, string) {
		w := request(http.MethodPost, "/grants/exchange", secret, map[string]any{"token": grant})
		require.Equal(t, http.StatusOK, w.Code)
		var confirmation domain.RecoveryConfirmation
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &confirmation))
		cookies := w.Result().Cookies()
		require.Len(t, cookies, 1)
		return confirmation, cookies[0].Value
	}
	first, firstSecret := exchange(firstGrant, "")
	second, secondSecret := exchange(firstGrant, "")
	assert.Equal(t, http.StatusForbidden, request(http.MethodGet, "/competitors/10/associations", first.Completion.Token, nil).Code)
	assert.NotEqual(t, first.Identity.ID, second.Identity.ID)
	assert.NotEqual(t, first.Completion.Token, second.Completion.Token)
	assert.Equal(t, http.StatusBadRequest, request(http.MethodPost, "/grants/complete", firstSecret, map[string]any{"token": first.Completion.Token, "confirmed": false}).Code)
	assert.Equal(t, http.StatusForbidden, request(http.MethodPost, "/grants/complete", secondSecret, map[string]any{"token": first.Completion.Token, "confirmed": true}).Code)
	assert.Equal(t, http.StatusForbidden, request(http.MethodPost, "/grants/exchange", firstSecret, map[string]any{"token": first.Completion.Token}).Code)
	assert.Equal(t, http.StatusForbidden, request(http.MethodPost, "/grants/complete", firstSecret, map[string]any{"token": firstGrant, "confirmed": true}).Code)
	allowed, err := repo.HasIdentityCompetitor(ctx, nil, first.Identity.ID, 10)
	require.NoError(t, err)
	assert.False(t, allowed)
	exec(`DELETE FROM identity_organizer WHERE identity_id = ?`, organizerID.String())
	assert.Equal(t, http.StatusForbidden, request(http.MethodPost, "/competitors/10/recovery", organizerSecret, nil).Code)
	third, thirdSecret := exchange(firstGrant, "")
	complete := func(confirmation domain.RecoveryConfirmation, secret string) int {
		return request(http.MethodPost, "/grants/complete", secret, map[string]any{"token": confirmation.Completion.Token, "confirmed": true}).Code
	}
	assert.Equal(t, http.StatusOK, complete(first, firstSecret))
	assert.Equal(t, http.StatusOK, complete(second, secondSecret))
	assert.Equal(t, http.StatusOK, complete(first, firstSecret))
	other, _ := exchange(secondGrant, firstSecret)
	assert.Equal(t, http.StatusConflict, complete(other, firstSecret))
	exec(`INSERT INTO identity_organizer (identity_id, organizer_id, verified_email) VALUES (?, 1, 'organizer@example.invalid')`, organizerID.String())
	w := request(http.MethodGet, "/competitors/10/associations", organizerSecret, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var associations []domain.CompetitorAssociation
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &associations))
	assert.Len(t, associations, 3)
	assert.Equal(t, http.StatusForbidden, request(http.MethodDelete, "/competitors/10/associations/"+first.Identity.ID.String(), secondSecret, nil).Code)
	assert.Equal(t, http.StatusNoContent, request(http.MethodDelete, "/competitors/10/associations/"+first.Identity.ID.String(), organizerSecret, nil).Code)
	allowed, err = repo.HasIdentityCompetitor(ctx, nil, first.Identity.ID, 10)
	require.NoError(t, err)
	assert.False(t, allowed)
	assert.Equal(t, http.StatusOK, complete(first, firstSecret))
	require.NoError(t, service.Logout(ctx, firstSecret))
	assert.Equal(t, http.StatusForbidden, complete(first, firstSecret))
	assert.Equal(t, http.StatusOK, complete(second, secondSecret))
	tx, err = repo.Begin()
	require.NoError(t, err)
	_, _, err = service.Establish(ctx, tx, domain.Identity{ID: organizerID, Email: "organizer@example.invalid"}, thirdSecret)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	assert.Equal(t, http.StatusForbidden, complete(third, thirdSecret))
	named, namedSecret := exchange(firstGrant, organizerSecret)
	assert.Equal(t, organizerID, named.Identity.ID)
	assert.Equal(t, organizerSecret, namedSecret)
	assert.Equal(t, "organizer@example.invalid", named.Identity.Email)
	assert.Equal(t, http.StatusOK, complete(named, namedSecret))
	fourth, fourthSecret := exchange(firstGrant, "")
	fourthOther, _ := exchange(secondGrant, fourthSecret)
	start, results := make(chan struct{}), make(chan int, 2)
	var wg sync.WaitGroup
	for _, confirmation := range []domain.RecoveryConfirmation{fourth, fourthOther} {
		wg.Go(func() { <-start; results <- complete(confirmation, fourthSecret) })
	}
	close(start)
	wg.Wait()
	close(results)
	var statuses []int
	for status := range results {
		statuses = append(statuses, status)
	}
	assert.ElementsMatch(t, []int{http.StatusOK, http.StatusConflict}, statuses)
	var score, code string
	var competitorID int
	require.NoError(t, repo.Handle.QueryRowContext(ctx, `SELECT result.score, ticket.registration_code, ticket.competitor_id FROM result JOIN ticket ON ticket.competitor_id = result.competitor_id WHERE result.competitor_id = 10`).Scan(&score, &code, &competitorID))
	assert.Equal(t, "100p", score)
	assert.Equal(t, "12345678", code)
	assert.Equal(t, 10, competitorID)
	allowed, err = repo.HasIdentityCompetitor(ctx, nil, oldIdentity, 10)
	require.NoError(t, err)
	assert.True(t, allowed)
}
