package database_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/events"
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

type competitorSessionActor struct{ identity domain.Identity }

func (a competitorSessionActor) Authorize(context.Context, domain.Permission, domain.Scope) error {
	return nil
}
func (a competitorSessionActor) GetAuthentication(context.Context) (domain.Authentication, error) {
	return domain.Authentication{Identity: a.identity, SessionID: uuid.NewV4()}, nil
}

func TestCompetitorSessionCutoverAndAtomicClaims(t *testing.T) {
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
	_, err = provider.UpTo(ctx, 56)
	require.NoError(t, err)
	competitionID := uuid.NewV4()
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := repo.Handle.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	exec(`INSERT INTO organizer (id, name) VALUES (1, 'Old organizer'), (2, 'New organizer')`)
	exec(`INSERT INTO competition (id, organizer_id, name, qualifying_problems, finalists) VALUES (?, 1, 'Competition', 0, 0)`, competitionID.String())
	exec(`INSERT INTO category (id, organizer_id, competition_id, name, time_begin, time_end) VALUES (1, 1, ?, 'Open', ?, ?)`, competitionID.String(), time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	exec(`INSERT INTO competitor (id, organizer_id, competition_id, registration_code, category_id, name, entered) VALUES (10, 1, ?, 'OLD00010', 1, 'Historical competitor', NOW())`, competitionID.String())
	exec(`INSERT INTO result (competitor_id, timestamp, score, placement, finalist, rank_order) VALUES (10, NOW(), '100p', 1, 1, 1)`)
	exec(`INSERT INTO ticket (competition_id, registration_code, competitor_id, claimed_at) VALUES (?, 'OLD00010', 10, NOW())`, competitionID.String())
	existingIdentity := uuid.NewV4()
	exec(`INSERT INTO identity (id) VALUES (?)`, existingIdentity.String())
	exec(`INSERT INTO identity_competitor (identity_id, competition_id, competitor_id) VALUES (?, ?, 10)`, existingIdentity.String(), competitionID.String())
	for _, code := range []string{"12345678", "23456789", "34567890"} {
		exec(`INSERT INTO ticket (competition_id, registration_code) VALUES (?, ?)`, competitionID.String(), code)
	}
	_, err = provider.Up(ctx)
	require.NoError(t, err)
	var count int
	require.NoError(t, repo.Handle.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'competitor' AND column_name = 'registration_code'`).Scan(&count))
	assert.Zero(t, count)
	var name, score string
	require.NoError(t, repo.Handle.QueryRowContext(ctx, `SELECT competitor.name, result.score FROM competitor JOIN result ON result.competitor_id = competitor.id WHERE competitor.id = 10`).Scan(&name, &score))
	assert.Equal(t, "Historical competitor", name)
	assert.Equal(t, "100p", score)
	require.NoError(t, repo.Handle.QueryRowContext(ctx, `SELECT COUNT(*) FROM identity_competitor`).Scan(&count))
	assert.Equal(t, 1, count)
	allowed, err := repo.HasIdentityCompetitor(ctx, nil, existingIdentity, 10)
	require.NoError(t, err)
	assert.True(t, allowed)
	service := &sessions.Service{Repo: repo}
	_, first, firstSecret, err := service.Anonymous(ctx, "")
	require.NoError(t, err)
	_, second, _, err := service.Anonymous(ctx, "")
	require.NoError(t, err)
	currentScorecards, err := repo.GetCompetitorsByIdentity(ctx, nil, first.ID)
	require.NoError(t, err)
	assert.Empty(t, currentScorecards)
	claim := func(identity domain.Identity, code string) error {
		uc := usecases.TicketUseCase{Repo: repo, Authorizer: competitorSessionActor{identity}, Roles: &roles.Assigner{Repo: repo}, EventBroker: events.NewBroker()}
		_, err := uc.ClaimTicket(ctx, competitionID, code, domain.CompetitorRegistrationRequest{Name: "Alice", CategoryID: 1})
		return err
	}
	t.Run("same ticket cannot create two competitors", func(t *testing.T) {
		start, results := make(chan struct{}), make(chan error, 2)
		var wg sync.WaitGroup
		for _, identity := range []domain.Identity{first, second} {
			wg.Go(func() { <-start; results <- claim(identity, "12345678") })
		}
		close(start)
		wg.Wait()
		close(results)
		var success, rejected int
		for err := range results {
			if err == nil {
				success++
			} else {
				assert.ErrorIs(t, err, domain.ErrAlreadyRegistered)
				rejected++
			}
		}
		assert.Equal(t, 1, success)
		assert.Equal(t, 1, rejected)
	})
	_, third, _, err := service.Anonymous(ctx, "")
	require.NoError(t, err)
	t.Run("same identity cannot claim two tickets in one competition", func(t *testing.T) {
		start, results := make(chan struct{}), make(chan error, 2)
		var wg sync.WaitGroup
		for _, code := range []string{"23456789", "34567890"} {
			wg.Go(func() { <-start; results <- claim(third, code) })
		}
		close(start)
		wg.Wait()
		close(results)
		var success, rejected int
		for err := range results {
			if err == nil {
				success++
			} else {
				assert.ErrorIs(t, err, domain.ErrAlreadyRegistered)
				rejected++
			}
		}
		assert.Equal(t, 1, success)
		assert.Equal(t, 1, rejected)
		require.NoError(t, repo.Handle.QueryRowContext(ctx, `SELECT COUNT(*) FROM competitor`).Scan(&count))
		assert.Equal(t, 3, count)
		require.NoError(t, repo.Handle.QueryRowContext(ctx, `SELECT COUNT(*) FROM ticket WHERE competitor_id IS NULL`).Scan(&count))
		assert.Equal(t, 1, count)
	})
	t.Run("transfer preserves associations tickets results and sessions", func(t *testing.T) {
		before, err := repo.GetCompetitorsByIdentity(ctx, nil, third.ID)
		require.NoError(t, err)
		require.Len(t, before, 1)
		uc := usecases.CompetitionUseCase{Repo: repo, Authorizer: competitorSessionActor{first}}
		_, err = uc.TransferCompetition(ctx, competitionID, 2)
		require.NoError(t, err)
		after, err := repo.GetCompetitorsByIdentity(ctx, nil, third.ID)
		require.NoError(t, err)
		require.Len(t, after, 1)
		assert.Equal(t, before[0].ID, after[0].ID)
		assert.Equal(t, domain.OrganizerID(2), after[0].Ownership.OrganizerID)
		_, identity, _, err := service.Resolve(ctx, firstSecret)
		require.NoError(t, err)
		assert.Equal(t, first.ID, identity.ID)
		require.NoError(t, repo.Handle.QueryRowContext(ctx, `SELECT COUNT(*) FROM ticket`).Scan(&count))
		assert.Equal(t, 4, count)
		require.NoError(t, repo.Handle.QueryRowContext(ctx, `SELECT score FROM result WHERE competitor_id = 10`).Scan(&score))
		assert.Equal(t, "100p", score)
	})
}
