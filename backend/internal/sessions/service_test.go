package sessions_test

import (
	"context"
	"encoding/base64"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func (m *repositoryMock) InsertIdentity(ctx context.Context, tx domain.Transaction, identity domain.Identity) error {
	return m.Called(ctx, tx, identity).Error(0)
}

func TestAnonymousSessionCreatesIdentityAndSessionAtomically(t *testing.T) {
	repo, tx := new(repositoryMock), new(transactionMock)
	service := sessions.Service{Repo: repo}
	repo.On("Begin").Return(tx, nil)
	var created domain.Identity
	inserted := repo.On("InsertIdentity", mock.Anything, tx, mock.MatchedBy(func(identity domain.Identity) bool {
		return identity.ID != (domain.IdentityID{}) && identity.Email == ""
	})).Run(func(args mock.Arguments) { created = args.Get(2).(domain.Identity) }).Return(nil).Once()
	stored := repo.On("InsertSession", mock.Anything, tx, mock.MatchedBy(func(session domain.Session) bool {
		return session.IdentityID == created.ID &&
			session.ExpiresAt.Sub(session.CreatedAt) == sessions.AnonymousLifetime
	})).Return(nil).Once().NotBefore(inserted)
	tx.On("Commit").Return(nil).Once().NotBefore(stored)
	tx.On("Rollback").Return()
	session, identity, secret, err := service.Anonymous(t.Context(), "")
	require.NoError(t, err)
	assert.Equal(t, created, identity)
	assert.Equal(t, identity.ID, session.IdentityID)
	assert.NotEmpty(t, secret)
	repo.AssertExpectations(t)
	tx.AssertExpectations(t)
}

func TestAnonymousEstablishmentReusesNamedSession(t *testing.T) {
	repo, tx := new(repositoryMock), new(transactionMock)
	service := sessions.Service{Repo: repo}
	identity := domain.Identity{ID: uuid.NewV4(), Email: "Alice@example.com"}
	secret := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	hash, err := sessions.Hash(secret)
	require.NoError(t, err)
	existing := domain.Session{
		ID:         uuid.NewV4(),
		IdentityID: identity.ID,
		LastSeenAt: time.Now(),
		ExpiresAt:  time.Now().Add(sessions.NamedLifetime),
	}
	repo.On("Begin").Return(tx, nil)
	repo.On("GetSessionByHash", mock.Anything, tx, hash).Return(existing, nil)
	repo.On("GetIdentity", mock.Anything, tx, identity.ID).Return(identity, nil)
	tx.On("Commit").Return(nil)
	tx.On("Rollback").Return()
	resolved, actor, returnedSecret, err := service.Anonymous(t.Context(), secret)
	require.NoError(t, err)
	assert.Equal(t, existing, resolved)
	assert.Equal(t, identity, actor)
	assert.Equal(t, secret, returnedSecret)
	repo.AssertNotCalled(t, "InsertIdentity", mock.Anything, mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "InsertSession", mock.Anything, mock.Anything, mock.Anything)
}

func TestEstablishUsesFreshHashedSecretsAndFixedLifetimes(t *testing.T) {
	for _, email := range []string{"", "Alice@example.com"} {
		t.Run(email, func(t *testing.T) {
			repo, tx := new(repositoryMock), new(transactionMock)
			service := sessions.Service{Repo: repo}
			identity := domain.Identity{ID: uuid.NewV4(), Email: email}
			repo.On("InsertSession", mock.Anything, tx, mock.Anything).Return(nil).Twice()
			first, secret, err := service.Establish(t.Context(), tx, identity, "")
			require.NoError(t, err)
			decoded, err := base64.RawURLEncoding.DecodeString(secret)
			require.NoError(t, err)
			assert.Len(t, decoded, 32)
			hash, err := sessions.Hash(secret)
			require.NoError(t, err)
			assert.Equal(t, hash, first.SecretHash)
			assert.Equal(t, identity.ID, first.IdentityID)
			lifetime := sessions.AnonymousLifetime
			if email != "" {
				lifetime = sessions.NamedLifetime
			}
			assert.Equal(t, lifetime, first.ExpiresAt.Sub(first.CreatedAt))
			assert.Equal(t, first.CreatedAt, first.LastSeenAt)
			second, secondSecret, err := service.Establish(t.Context(), tx, identity, "")
			require.NoError(t, err)
			assert.NotEqual(t, secret, secondSecret)
			assert.NotEqual(t, first.ID, second.ID)
			repo.AssertExpectations(t)
		})
	}
}

func TestSwitchRevokesPreviousSessionWithinIssuanceTransaction(t *testing.T) {
	repo, tx := new(repositoryMock), new(transactionMock)
	service := sessions.Service{Repo: repo}
	secret := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	hash, err := sessions.Hash(secret)
	require.NoError(t, err)
	previous := domain.Session{ID: uuid.NewV4(), IdentityID: uuid.NewV4(), SecretHash: hash}
	repo.On("GetSessionByHash", mock.Anything, tx, hash).Return(previous, nil)
	repo.On("RevokeSession", mock.Anything, tx, previous.ID, mock.Anything).Return(nil)
	repo.On("InsertSession", mock.Anything, tx, mock.Anything).Return(nil)
	named := domain.Identity{ID: uuid.NewV4(), Email: "Alice@example.com"}
	fresh, freshSecret, err := service.Establish(t.Context(), tx, named, secret)
	require.NoError(t, err)
	assert.Equal(t, named.ID, fresh.IdentityID)
	assert.NotEqual(t, previous.ID, fresh.ID)
	assert.NotEqual(t, secret, freshSecret)
	repo.AssertExpectations(t)
}

func TestSessionRenewalIsPeriodic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		repo, tx := new(repositoryMock), new(transactionMock)
		service := sessions.Service{Repo: repo}
		secret := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
		hash, err := sessions.Hash(secret)
		require.NoError(t, err)
		identity := domain.Identity{ID: uuid.NewV4(), Email: "Alice@example.com"}
		initial := domain.Session{
			ID:         uuid.NewV4(),
			IdentityID: identity.ID,
			SecretHash: hash,
			CreatedAt:  time.Now(),
			LastSeenAt: time.Now(),
			ExpiresAt:  time.Now().Add(sessions.NamedLifetime),
		}
		repo.On("Begin").Return(tx, nil)
		tx.On("Rollback").Return()
		tx.On("Commit").Return(nil)
		repo.On("GetSessionByHash", mock.Anything, tx, hash).Return(initial, nil)
		repo.On("GetIdentity", mock.Anything, tx, identity.ID).Return(identity, nil)
		time.Sleep(sessions.RenewalInterval - time.Nanosecond)
		unchanged, _, renewed, err := service.Resolve(t.Context(), secret)
		require.NoError(t, err)
		assert.False(t, renewed)
		assert.Equal(t, initial.ExpiresAt, unchanged.ExpiresAt)
		repo.AssertNotCalled(t, "RenewSession", mock.Anything, mock.Anything, mock.Anything)
		time.Sleep(time.Nanosecond)
		repo.On("RenewSession", mock.Anything, tx, mock.Anything).Return(nil).Once()
		updated, resolved, renewed, err := service.Resolve(t.Context(), secret)
		require.NoError(t, err)
		assert.True(t, renewed)
		assert.Equal(t, identity, resolved)
		assert.Equal(t, time.Now().UTC(), updated.LastSeenAt)
		assert.Equal(t, time.Now().UTC().Add(sessions.NamedLifetime), updated.ExpiresAt)
		repo.AssertExpectations(t)
	})
}

func TestExpiredSessionCannotRenew(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		repo, tx := new(repositoryMock), new(transactionMock)
		service := sessions.Service{Repo: repo}
		secret := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
		hash, err := sessions.Hash(secret)
		require.NoError(t, err)
		session := domain.Session{
			ID:         uuid.NewV4(),
			LastSeenAt: time.Now(),
			ExpiresAt:  time.Now().Add(sessions.NamedLifetime),
		}
		repo.On("Begin").Return(tx, nil)
		tx.On("Rollback").Return()
		repo.On("GetSessionByHash", mock.Anything, tx, hash).Return(session, nil)
		time.Sleep(sessions.NamedLifetime + time.Nanosecond)
		_, _, _, err = service.Resolve(t.Context(), secret)
		assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
		repo.AssertNotCalled(t, "RenewSession", mock.Anything, mock.Anything, mock.Anything)
	})
}

func TestAnonymousSessionRenewalRetains365DayLifetime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		repo, tx := new(repositoryMock), new(transactionMock)
		service := sessions.Service{Repo: repo}
		secret := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
		hash, err := sessions.Hash(secret)
		require.NoError(t, err)
		identity := domain.Identity{ID: uuid.NewV4()}
		initial := domain.Session{
			ID:         uuid.NewV4(),
			IdentityID: identity.ID,
			SecretHash: hash,
			LastSeenAt: time.Now().Add(-sessions.RenewalInterval),
			ExpiresAt:  time.Now().Add(time.Hour),
		}
		repo.On("Begin").Return(tx, nil)
		tx.On("Rollback").Return()
		tx.On("Commit").Return(nil)
		repo.On("GetSessionByHash", mock.Anything, tx, hash).Return(initial, nil)
		repo.On("GetIdentity", mock.Anything, tx, identity.ID).Return(identity, nil)
		repo.On("RenewSession", mock.Anything, tx, mock.Anything).Return(nil).Once()
		updated, _, renewed, err := service.Resolve(t.Context(), secret)
		require.NoError(t, err)
		assert.True(t, renewed)
		assert.Equal(t, sessions.AnonymousLifetime, updated.ExpiresAt.Sub(updated.LastSeenAt))
		repo.AssertExpectations(t)
	})
}

func TestRevokedSessionCannotResolve(t *testing.T) {
	repo, tx := new(repositoryMock), new(transactionMock)
	service := sessions.Service{Repo: repo}
	secret := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	hash, err := sessions.Hash(secret)
	require.NoError(t, err)
	repo.On("Begin").Return(tx, nil)
	tx.On("Rollback").Return()
	repo.On(
		"GetSessionByHash",
		mock.Anything,
		tx,
		hash,
	).Return(
		domain.Session{
			RevokedAt: time.Now(),
			ExpiresAt: time.Now().Add(sessions.NamedLifetime),
		},
		nil,
	)
	_, _, _, err = service.Resolve(t.Context(), secret)
	assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
}

func TestMalformedSessionSecretsAreRejected(t *testing.T) {
	for _, secret := range []string{
		"",
		"short",
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAB",
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA\nAA",
	} {
		_, err := sessions.Hash(secret)
		assert.ErrorIs(t, err, domain.ErrNotAuthenticated)
	}
}

type transactionMock struct{ mock.Mock }

func (m *transactionMock) Commit() error { return m.Called().Error(0) }
func (m *transactionMock) Rollback()     { m.Called() }

type repositoryMock struct{ mock.Mock }

func (m *repositoryMock) Begin() (domain.Transaction, error) {
	args := m.Called()
	return args.Get(0).(domain.Transaction), args.Error(1)
}
func (m *repositoryMock) GetSessionByHash(ctx context.Context, tx domain.Transaction, hash [32]byte) (domain.Session, error) {
	args := m.Called(ctx, tx, hash)
	return args.Get(0).(domain.Session), args.Error(1)
}
func (m *repositoryMock) InsertSession(ctx context.Context, tx domain.Transaction, session domain.Session) error {
	return m.Called(ctx, tx, session).Error(0)
}
func (m *repositoryMock) RenewSession(ctx context.Context, tx domain.Transaction, session domain.Session) error {
	return m.Called(ctx, tx, session).Error(0)
}
func (m *repositoryMock) RevokeSession(ctx context.Context, tx domain.Transaction, id domain.SessionID, now time.Time) error {
	return m.Called(ctx, tx, id, now).Error(0)
}
func (m *repositoryMock) GetIdentity(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (domain.Identity, error) {
	args := m.Called(ctx, tx, id)
	return args.Get(0).(domain.Identity), args.Error(1)
}
