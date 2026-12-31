package usecases_test

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/netip"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/emailotp"
	"github.com/climblive/platform/backend/internal/fakeemail"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type emailAuthRepositoryMock struct{ mock.Mock }

func (m *emailAuthRepositoryMock) Begin() (domain.Transaction, error) {
	a := m.Called()
	return a.Get(0).(domain.Transaction), a.Error(1)
}
func (m *emailAuthRepositoryMock) LockEmailAuthLimit(ctx context.Context, tx domain.Transaction, key [32]byte) (domain.EmailAuthLimit, error) {
	a := m.Called(ctx, tx, key)
	return a.Get(0).(func([32]byte) domain.EmailAuthLimit)(key), a.Error(1)
}
func (m *emailAuthRepositoryMock) StoreEmailAuthLimit(ctx context.Context, tx domain.Transaction, limit domain.EmailAuthLimit) error {
	return m.Called(ctx, tx, limit).Error(0)
}
func (m *emailAuthRepositoryMock) InsertEmailChallenge(ctx context.Context, tx domain.Transaction, c domain.EmailChallenge) error {
	return m.Called(ctx, tx, c).Error(0)
}
func (m *emailAuthRepositoryMock) GetEmailChallenge(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (domain.EmailChallenge, error) {
	a := m.Called(ctx, tx, id)
	return a.Get(0).(func(domain.IdentityID) domain.EmailChallenge)(id), a.Error(1)
}
func (m *emailAuthRepositoryMock) UpdateEmailChallenge(ctx context.Context, tx domain.Transaction, c domain.EmailChallenge) error {
	return m.Called(ctx, tx, c).Error(0)
}
func (m *emailAuthRepositoryMock) GetIdentityByEmail(ctx context.Context, tx domain.Transaction, email string) (domain.Identity, error) {
	a := m.Called(ctx, tx, email)
	return a.Get(0).(domain.Identity), a.Error(1)
}
func (m *emailAuthRepositoryMock) InsertIdentity(ctx context.Context, tx domain.Transaction, i domain.Identity) error {
	return m.Called(ctx, tx, i).Error(0)
}
func (m *emailAuthRepositoryMock) GetIdentityByUsername(ctx context.Context, tx domain.Transaction, username string) (domain.Identity, error) {
	a := m.Called(ctx, tx, username)
	return a.Get(0).(func(string) (domain.Identity, error))(username)
}
func (m *emailAuthRepositoryMock) StoreOrganizer(ctx context.Context, tx domain.Transaction, o domain.Organizer) (domain.Organizer, error) {
	a := m.Called(ctx, tx, o)
	return a.Get(0).(domain.Organizer), a.Error(1)
}

type emailSessionIssuerMock struct{ mock.Mock }

type emailDeliveryMock struct{ mock.Mock }

func (m *emailDeliveryMock) SendCode(ctx context.Context, email, code string) error {
	return m.Called(ctx, email, code).Error(0)
}

func (m *emailSessionIssuerMock) Establish(ctx context.Context, tx domain.Transaction, i domain.Identity, previous string) (domain.Session, string, error) {
	a := m.Called(ctx, tx, i, previous)
	return a.Get(0).(domain.Session), a.String(1), a.Error(2)
}

type emailAuthFixture struct {
	uc         *usecases.EmailAuthUseCase
	repo       *emailAuthRepositoryMock
	tx         *transactionMock
	issuer     *emailSessionIssuerMock
	roles      *roleAssignerMock
	delivery   *fakeemail.Provider
	challenges map[domain.IdentityID]domain.EmailChallenge
	limits     map[[32]byte]domain.EmailAuthLimit
	context    string
	ip         netip.Addr
	aliases    map[string]domain.Identity
}

func newEmailAuth(t *testing.T) *emailAuthFixture {
	t.Helper()
	f := &emailAuthFixture{
		repo:       new(emailAuthRepositoryMock),
		tx:         new(transactionMock),
		issuer:     new(emailSessionIssuerMock),
		roles:      new(roleAssignerMock),
		delivery:   new(fakeemail.Provider),
		challenges: make(map[domain.IdentityID]domain.EmailChallenge),
		limits:     make(map[[32]byte]domain.EmailAuthLimit),
		context:    emailotp.Context(),
		ip:         netip.MustParseAddr("192.0.2.1"),
		aliases:    make(map[string]domain.Identity),
	}
	h, err := emailotp.New(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	f.uc = &usecases.EmailAuthUseCase{
		Repo:     f.repo,
		Hasher:   h,
		Delivery: f.delivery,
		Sessions: f.issuer,
		Roles:    f.roles,
	}
	f.repo.On("Begin").Return(f.tx, nil)
	f.repo.On(
		"GetIdentityByUsername",
		mock.Anything,
		f.tx,
		mock.Anything,
	).Return(func(username string) (domain.Identity, error) {
		identity, ok := f.aliases[username]
		if !ok {
			return domain.Identity{}, domain.ErrNotFound
		}
		return identity, nil
	})
	f.tx.On("Rollback").Return()
	f.tx.On("Commit").Return(nil)
	f.repo.On(
		"LockEmailAuthLimit",
		mock.Anything,
		f.tx,
		mock.Anything,
	).Return(func(key [32]byte) domain.EmailAuthLimit {
		limit := f.limits[key]
		limit.Key = key
		return limit
	}, nil)
	f.repo.On(
		"StoreEmailAuthLimit",
		mock.Anything,
		f.tx,
		mock.Anything,
	).Run(func(a mock.Arguments) { l := a.Get(2).(domain.EmailAuthLimit); f.limits[l.Key] = l }).Return(nil)
	f.repo.On(
		"InsertEmailChallenge",
		mock.Anything,
		f.tx,
		mock.Anything,
	).Run(func(a mock.Arguments) { c := a.Get(2).(domain.EmailChallenge); f.challenges[c.ID] = c }).Return(nil)
	f.repo.On(
		"GetEmailChallenge",
		mock.Anything,
		f.tx,
		mock.Anything,
	).Return(
		func(id domain.IdentityID) domain.EmailChallenge { return f.challenges[id] },
		nil,
	)
	f.repo.On(
		"UpdateEmailChallenge",
		mock.Anything,
		f.tx,
		mock.Anything,
	).Run(func(a mock.Arguments) { c := a.Get(2).(domain.EmailChallenge); f.challenges[c.ID] = c }).Return(nil)
	return f
}

func (f *emailAuthFixture) request(t *testing.T, email string) (domain.EmailChallenge, string) {
	t.Helper()
	c, err := f.uc.RequestCode(t.Context(), email, f.context, f.ip)
	require.NoError(t, err)
	messages := f.delivery.Deliveries()
	return c, messages[len(messages)-1].Code
}

func (f *emailAuthFixture) verify(t *testing.T, c domain.EmailChallenge, code, context string) error {
	t.Helper()
	_, _, err := f.uc.VerifyCode(
		t.Context(),
		c.Email,
		c.ID,
		code,
		context,
		"replaced-anonymous-secret",
		f.ip,
	)
	return err
}

func TestEmailCodePreservesExistingIdentityWithoutOnboarding(t *testing.T) {
	f := newEmailAuth(t)
	i := domain.Identity{ID: uuid.NewV4(), Email: "Alice@example.invalid"}
	f.aliases["old-alice"] = i
	c, code := f.request(t, " old-alice ")
	assert.Equal(t, "Alice@example.invalid", c.Email)
	assert.NotEqual(t, [32]byte{}, c.CodeHash)
	f.repo.On("GetIdentityByEmail", mock.Anything, f.tx, c.Email).Return(i, nil).Once()
	f.issuer.On(
		"Establish",
		mock.Anything,
		f.tx,
		i,
		"replaced-anonymous-secret",
	).Return(
		domain.Session{IdentityID: i.ID},
		"fresh-secret",
		nil,
	).Once()
	_, _, err := f.uc.VerifyCode(
		t.Context(),
		"old-alice",
		c.ID,
		code,
		f.context,
		"replaced-anonymous-secret",
		f.ip,
	)
	require.NoError(t, err)
	f.issuer.AssertExpectations(t)
	f.repo.AssertNotCalled(t, "InsertIdentity", mock.Anything, mock.Anything, mock.Anything)
	f.repo.AssertNotCalled(t, "StoreOrganizer", mock.Anything, mock.Anything, mock.Anything)
	f.roles.AssertNotCalled(
		t,
		"Assign",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
	assert.ErrorIs(t, f.verify(t, c, code, f.context), domain.ErrInvalidOTP)
}

func TestEmailCodeNewIdentityGetsOnlyItsOwnOrganizer(t *testing.T) {
	f := newEmailAuth(t)
	c, code := f.request(t, "new@example.invalid")
	f.repo.On(
		"GetIdentityByEmail",
		mock.Anything,
		f.tx,
		c.Email,
	).Return(
		domain.Identity{},
		domain.ErrNotFound,
	)
	var created domain.Identity
	f.repo.On(
		"InsertIdentity",
		mock.Anything,
		f.tx,
		mock.Anything,
	).Run(func(a mock.Arguments) { created = a.Get(2).(domain.Identity) }).Return(nil).Once()
	f.repo.On(
		"StoreOrganizer",
		mock.Anything,
		f.tx,
		domain.Organizer{Name: "My organizer"},
	).Return(
		domain.Organizer{
			ID:   42,
			Name: "My organizer",
		},
		nil,
	).Once()
	f.roles.On(
		"Assign",
		mock.Anything,
		f.tx,
		mock.MatchedBy(func(id domain.IdentityID) bool { return id == created.ID }),
		domain.OrganizerRole,
		domain.OrganizerResource(42),
	).Return(nil).Once()
	f.issuer.On(
		"Establish",
		mock.Anything,
		f.tx,
		mock.MatchedBy(func(i domain.Identity) bool { return i.ID == created.ID }),
		"replaced-anonymous-secret",
	).Return(
		domain.Session{},
		"new-secret",
		nil,
	).Once()
	require.NoError(t, f.verify(t, c, code, f.context))
	assert.NotEqual(t, domain.IdentityID{}, created.ID)
	f.roles.AssertExpectations(t)
	f.issuer.AssertExpectations(t)
	f.repo.AssertExpectations(t)
}

func TestEmailDeliveryFailureRetainsIssuanceBudgetWithoutAuthenticating(t *testing.T) {
	f := newEmailAuth(t)
	delivery := new(emailDeliveryMock)
	delivery.On(
		"SendCode",
		mock.Anything,
		"alice@example.invalid",
		mock.Anything,
	).Return(domain.ErrEmailDelivery).Once()
	f.uc.Delivery = delivery
	_, err := f.uc.RequestCode(t.Context(), "alice@example.invalid", f.context, f.ip)
	assert.ErrorIs(t, err, domain.ErrEmailDelivery)
	assert.Equal(t, 1, f.limits[f.uc.Hasher.Hash("email-limit", "alice@example.invalid")].Issued)
	assert.Len(t, f.challenges, 1)
	_, err = f.uc.RequestCode(t.Context(), "alice@example.invalid", f.context, f.ip)
	assert.ErrorIs(t, err, domain.ErrAuthRateLimited)
	delivery.AssertExpectations(t)
	f.repo.AssertNotCalled(t, "InsertIdentity", mock.Anything, mock.Anything, mock.Anything)
	f.issuer.AssertNotCalled(
		t,
		"Establish",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
}

func TestEmailCodeExpiryImmediatelyPastBoundary(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newEmailAuth(t)
		c, code := f.request(t, "alice@example.invalid")
		time.Sleep(time.Until(c.ExpiresAt.Add(time.Nanosecond)))
		assert.ErrorIs(t, f.verify(t, c, code, f.context), domain.ErrInvalidOTP)
		f.issuer.AssertNotCalled(
			t,
			"Establish",
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		)
		assert.Equal(t, emailotp.Lifetime, c.ExpiresAt.Sub(c.CreatedAt))
	})
}

func TestEmailCodeValidImmediatelyBeforeExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newEmailAuth(t)
		c, code := f.request(t, "alice@example.invalid")
		i := domain.Identity{ID: uuid.NewV4(), Email: c.Email}
		f.repo.On("GetIdentityByEmail", mock.Anything, f.tx, c.Email).Return(i, nil)
		f.issuer.On(
			"Establish",
			mock.Anything,
			f.tx,
			i,
			"replaced-anonymous-secret",
		).Return(
			domain.Session{},
			"fresh-secret",
			nil,
		).Once()
		time.Sleep(time.Until(c.ExpiresAt.Add(-time.Nanosecond)))
		require.NoError(t, f.verify(t, c, code, f.context))
		f.issuer.AssertExpectations(t)
	})
}

func TestEmailCodeExpiresAtExactBoundary(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newEmailAuth(t)
		c, code := f.request(t, "alice@example.invalid")
		time.Sleep(time.Until(c.ExpiresAt))
		assert.ErrorIs(t, f.verify(t, c, code, f.context), domain.ErrInvalidOTP)
	})
}

func TestEmailCodeCanSucceedAfterFourFailures(t *testing.T) {
	f := newEmailAuth(t)
	c, code := f.request(t, "alice@example.invalid")
	for range 4 {
		assert.ErrorIs(t, f.verify(t, c, "wrong", f.context), domain.ErrInvalidOTP)
	}
	i := domain.Identity{ID: uuid.NewV4(), Email: c.Email}
	f.repo.On("GetIdentityByEmail", mock.Anything, f.tx, c.Email).Return(i, nil)
	f.issuer.On(
		"Establish",
		mock.Anything,
		f.tx,
		i,
		"replaced-anonymous-secret",
	).Return(
		domain.Session{},
		"fresh-secret",
		nil,
	).Once()
	require.NoError(t, f.verify(t, c, code, f.context))
	f.issuer.AssertExpectations(t)
}

func TestEmailCodeContextAndFiveFailedAttempts(t *testing.T) {
	f := newEmailAuth(t)
	c, code := f.request(t, "alice@example.invalid")
	assert.ErrorIs(t, f.verify(t, c, code, emailotp.Context()), domain.ErrInvalidOTP)
	assert.ErrorIs(t, f.verify(t, c, code, ""), domain.ErrInvalidOTP)
	wrong := "000000"
	if code == wrong {
		wrong = "000001"
	}
	for range 3 {
		assert.ErrorIs(t, f.verify(t, c, wrong, f.context), domain.ErrInvalidOTP)
	}
	assert.Equal(t, 5, f.challenges[c.ID].FailedAttempts)
	assert.ErrorIs(t, f.verify(t, c, code, f.context), domain.ErrInvalidOTP)
	assert.Equal(t, 5, f.challenges[c.ID].FailedAttempts)
	f.issuer.AssertNotCalled(
		t,
		"Establish",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
}

func TestEmailCodeResendAndPersistentEmailLimits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newEmailAuth(t)
		first, _ := f.request(t, "Alice@EXAMPLE.INVALID")
		time.Sleep(emailotp.ResendInterval - time.Nanosecond)
		_, err := f.uc.RequestCode(t.Context(), "Alice@example.invalid", f.context, f.ip)
		assert.ErrorIs(t, err, domain.ErrAuthRateLimited)
		time.Sleep(time.Nanosecond)
		second, _ := f.request(t, "Alice@example.invalid")
		assert.NotEqual(t, first.ID, second.ID)
		assert.Equal(t, first.ExpiresAt, f.challenges[first.ID].ExpiresAt)
		for range 3 {
			time.Sleep(emailotp.ResendInterval)
			f.request(t, "Alice@example.invalid")
		}
		time.Sleep(emailotp.ResendInterval)
		_, err = f.uc.RequestCode(
			t.Context(),
			"Alice@example.invalid",
			f.context,
			netip.MustParseAddr("192.0.2.2"),
		)
		assert.ErrorIs(t, err, domain.ErrAuthRateLimited)
		for range emailotp.EmailVerifyLimit {
			assert.ErrorIs(t, f.verify(t, first, "wrong", f.context), domain.ErrInvalidOTP)
		}
		assert.ErrorIs(t, f.verify(t, first, "wrong", f.context), domain.ErrAuthRateLimited)
		time.Sleep(emailotp.RateWindow)
		f.request(t, "Alice@example.invalid")
	})
}

func TestEmailCodeIPLimitsAcrossEmailsAndMappedAddresses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newEmailAuth(t)
		f.request(t, "first@example.invalid")
		_, err := f.uc.RequestCode(
			t.Context(),
			"second@example.invalid",
			f.context,
			netip.MustParseAddr("::ffff:192.0.2.1"),
		)
		assert.ErrorIs(t, err, domain.ErrAuthRateLimited)
		for i := 1; i < emailotp.IPIssueLimit; i++ {
			time.Sleep(emailotp.IPResendInterval)
			f.request(t, fmt.Sprintf("account%d@example.invalid", i))
		}
		time.Sleep(emailotp.IPResendInterval)
		_, err = f.uc.RequestCode(t.Context(), "another@example.invalid", f.context, f.ip)
		assert.ErrorIs(t, err, domain.ErrAuthRateLimited)
		for i := range emailotp.IPVerifyLimit {
			_, _, err := f.uc.VerifyCode(
				t.Context(),
				fmt.Sprintf(
					"unknown%d@example.invalid",
					i,
				),
				uuid.NewV4(),
				"123456",
				f.context,
				"",
				f.ip,
			)
			assert.ErrorIs(t, err, domain.ErrInvalidOTP)
		}
		_, _, err = f.uc.VerifyCode(
			t.Context(),
			"unused@example.invalid",
			uuid.NewV4(),
			"123456",
			f.context,
			"",
			f.ip,
		)
		assert.ErrorIs(t, err, domain.ErrAuthRateLimited)
	})
}
