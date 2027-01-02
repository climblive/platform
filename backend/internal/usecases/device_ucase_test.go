package usecases_test

import (
	"context"
	"encoding/base64"
	"net/netip"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/emailotp"
	"github.com/climblive/platform/backend/internal/usecases"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type deviceRepositoryMock struct{ repositoryMock }

func (m *deviceRepositoryMock) GetSessionByID(ctx context.Context, tx domain.Transaction, id domain.SessionID) (domain.Session, error) {
	a := m.Called(ctx, tx, id)
	return a.Get(0).(func(domain.SessionID) domain.Session)(id), a.Error(1)
}
func (m *deviceRepositoryMock) GetIdentity(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (domain.Identity, error) {
	a := m.Called(ctx, tx, id)
	return a.Get(0).(domain.Identity), a.Error(1)
}
func (m *deviceRepositoryMock) InsertIdentity(ctx context.Context, tx domain.Transaction, identity domain.Identity) error {
	return m.Called(ctx, tx, identity).Error(0)
}
func (m *deviceRepositoryMock) HasPersonalAccess(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (bool, error) {
	a := m.Called(ctx, tx, id)
	return a.Bool(0), a.Error(1)
}
func (m *deviceRepositoryMock) GetDevicePairing(ctx context.Context, tx domain.Transaction, id domain.SessionID) (domain.DevicePairing, error) {
	a := m.Called(ctx, tx, id)
	return a.Get(0).(domain.DevicePairing), a.Error(1)
}
func (m *deviceRepositoryMock) FindDevicePairing(ctx context.Context, tx domain.Transaction, hash [32]byte) (domain.DevicePairing, error) {
	a := m.Called(ctx, tx, hash)
	return a.Get(0).(func() domain.DevicePairing)(), a.Error(1)
}
func (m *deviceRepositoryMock) InsertDevicePairing(ctx context.Context, tx domain.Transaction, p domain.DevicePairing) error {
	return m.Called(ctx, tx, p).Error(0)
}
func (m *deviceRepositoryMock) UpdateDevicePairing(ctx context.Context, tx domain.Transaction, p domain.DevicePairing) error {
	return m.Called(ctx, tx, p).Error(0)
}
func (m *deviceRepositoryMock) LockEmailAuthLimit(ctx context.Context, tx domain.Transaction, key [32]byte) (domain.EmailAuthLimit, error) {
	a := m.Called(ctx, tx, key)
	return a.Get(0).(func([32]byte) domain.EmailAuthLimit)(key), a.Error(1)
}
func (m *deviceRepositoryMock) StoreEmailAuthLimit(ctx context.Context, tx domain.Transaction, limit domain.EmailAuthLimit) error {
	return m.Called(ctx, tx, limit).Error(0)
}
func (m *deviceRepositoryMock) GetRegistrationDevices(ctx context.Context, tx domain.Transaction, id domain.CompetitionID) ([]domain.RegistrationDevice, error) {
	a := m.Called(ctx, tx, id)
	return a.Get(0).([]domain.RegistrationDevice), a.Error(1)
}
func (m *deviceRepositoryMock) GetSessionRegistrationDevices(ctx context.Context, tx domain.Transaction, id domain.SessionID) ([]domain.RegistrationDevice, error) {
	a := m.Called(ctx, tx, id)
	return a.Get(0).([]domain.RegistrationDevice), a.Error(1)
}
func (m *deviceRepositoryMock) RenameRegistrationDevice(ctx context.Context, tx domain.Transaction, id domain.IdentityID, name string) error {
	return m.Called(ctx, tx, id, name).Error(0)
}
func (m *deviceRepositoryMock) RevokeRegistrationDevice(ctx context.Context, tx domain.Transaction, id domain.IdentityID, competitionID domain.CompetitionID) error {
	return m.Called(ctx, tx, id, competitionID).Error(0)
}

type deviceSessionsMock struct{ emailSessionIssuerMock }

func (m *deviceSessionsMock) Resolve(ctx context.Context, secret string) (domain.Session, domain.Identity, bool, error) {
	a := m.Called(ctx, secret)
	return a.Get(0).(domain.Session), a.Get(1).(domain.Identity), a.Bool(2), a.Error(3)
}

type deviceFixture struct {
	uc          usecases.DeviceUseCase
	repo        *deviceRepositoryMock
	auth        *authorizerMock
	roles       *roleAssignerMock
	tx          *transactionMock
	pairing     domain.DevicePairing
	kiosk       domain.Session
	approver    domain.Session
	competition domain.Competition
	ip          netip.Addr
	limits      map[[32]byte]domain.EmailAuthLimit
}

func newDeviceFixture(t *testing.T) *deviceFixture {
	t.Helper()
	f := &deviceFixture{
		repo:   new(deviceRepositoryMock),
		auth:   new(authorizerMock),
		roles:  new(roleAssignerMock),
		tx:     new(transactionMock),
		ip:     netip.MustParseAddr("192.0.2.1"),
		limits: make(map[[32]byte]domain.EmailAuthLimit),
	}
	hasher, err := emailotp.New(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	f.uc = usecases.DeviceUseCase{Repo: f.repo, Authorizer: f.auth, Roles: f.roles, Hasher: hasher}
	f.kiosk = domain.Session{
		ID:         uuid.NewV4(),
		IdentityID: uuid.NewV4(),
		ExpiresAt:  time.Now().Add(time.Hour),
	}
	f.approver = domain.Session{
		ID:         uuid.NewV4(),
		IdentityID: uuid.NewV4(),
		ExpiresAt:  time.Now().Add(time.Hour),
	}
	f.pairing = domain.DevicePairing{
		SessionID: f.kiosk.ID,
		CodeHash: hasher.Hash(
			"pairing-code",
			"ABCDEFGH",
		),
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(domain.PairingLifetime),
	}
	f.competition = domain.Competition{
		ID:          uuid.NewV4(),
		Ownership:   domain.OwnershipData{OrganizerID: 7},
		TimeEnd:     time.Now().Add(time.Hour),
		GracePeriod: time.Minute,
	}
	f.auth.On(
		"GetAuthentication",
		mock.Anything,
	).Return(
		domain.Authentication{
			Identity: domain.Identity{
				ID:    f.approver.IdentityID,
				Email: "organizer@example.invalid",
			},
			SessionID: f.approver.ID,
		},
		nil,
	)
	f.repo.On("Begin").Return(f.tx, nil)
	f.tx.On("Rollback").Return()
	f.repo.On(
		"LockEmailAuthLimit",
		mock.Anything,
		f.tx,
		mock.Anything,
	).Return(
		func(key [32]byte) domain.EmailAuthLimit { l := f.limits[key]; l.Key = key; return l },
		nil,
	)
	f.repo.On(
		"StoreEmailAuthLimit",
		mock.Anything,
		f.tx,
		mock.Anything,
	).Run(func(a mock.Arguments) { l := a.Get(2).(domain.EmailAuthLimit); f.limits[l.Key] = l }).Return(nil)
	f.repo.On("LockCompetition", mock.Anything, f.tx, f.competition.ID).Return(nil)
	f.repo.On("GetCompetition", mock.Anything, f.tx, f.competition.ID).Return(f.competition, nil)
	return f
}

func (f *deviceFixture) allowApproval() {
	f.auth.On(
		"Authorize",
		mock.Anything,
		domain.ManageCompetition,
		f.competition,
	).Return(nil)
	f.repo.On(
		"FindDevicePairing",
		mock.Anything,
		f.tx,
		f.pairing.CodeHash,
	).Return(
		func() domain.DevicePairing { return f.pairing },
		nil,
	)
	f.repo.On(
		"GetSessionByID",
		mock.Anything,
		f.tx,
		mock.Anything,
	).Return(func(id domain.SessionID) domain.Session {
		if id == f.kiosk.ID {
			return f.kiosk
		}
		return f.approver
	}, nil)
}

func (f *deviceFixture) approve(t *testing.T) error {
	t.Helper()
	return f.uc.Approve(t.Context(), f.competition.ID, "abcd-efgh", " Entrance iPad ", f.ip)
}

func TestPairingApprovesOnlyNarrowRoleAndConsumesCode(t *testing.T) {
	f := newDeviceFixture(t)
	f.allowApproval()
	f.roles.On(
		"Assign",
		mock.Anything,
		f.tx,
		f.kiosk.IdentityID,
		domain.RegistrationGranterRole,
		f.competition,
	).Return(nil).Once()
	f.repo.On(
		"UpdateDevicePairing",
		mock.Anything,
		f.tx,
		mock.Anything,
	).Run(func(a mock.Arguments) { f.pairing = a.Get(2).(domain.DevicePairing) }).Return(nil).Once()
	f.tx.On("Commit").Return(nil).Twice()
	require.NoError(t, f.approve(t))
	assert.Equal(t, "Entrance iPad", f.pairing.Name)
	assert.False(t, f.pairing.ConsumedAt.IsZero())
	assert.ErrorIs(t, f.approve(t), domain.ErrInvalidPairing)
	f.roles.AssertExpectations(t)
	f.tx.AssertExpectations(t)
}

func TestPairingRequiresManagementOfLoadedCompetition(t *testing.T) {
	f := newDeviceFixture(t)
	f.auth.On(
		"Authorize",
		mock.Anything,
		domain.ManageCompetition,
		f.competition,
	).Return(domain.ErrNotAuthorized).Once()
	assert.ErrorIs(t, f.approve(t), domain.ErrNotAuthorized)
	f.repo.AssertNotCalled(t, "FindDevicePairing", mock.Anything, mock.Anything, mock.Anything)
	f.roles.AssertNotCalled(
		t,
		"Assign",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
	f.tx.AssertNotCalled(t, "Commit")
}

func TestPairingExpiresAfterFiveMinutes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newDeviceFixture(t)
		f.allowApproval()
		f.tx.On("Commit").Return(nil).Once()
		time.Sleep(domain.PairingLifetime + time.Nanosecond)
		assert.ErrorIs(t, f.approve(t), domain.ErrInvalidPairing)
		f.roles.AssertNotCalled(
			t,
			"Assign",
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		)
	})
}

func TestPairingRechecksInitiatingSessionAfterLockWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newDeviceFixture(t)
		f.allowApproval()
		f.kiosk.ExpiresAt = time.Now().Add(time.Second)
		for _, call := range f.repo.ExpectedCalls {
			if call.Method == "GetSessionByID" {
				call.Run(func(mock.Arguments) { time.Sleep(time.Second + time.Nanosecond) })
			}
		}
		f.tx.On("Commit").Return(nil).Once()
		assert.ErrorIs(t, f.approve(t), domain.ErrInvalidPairing)
		f.roles.AssertNotCalled(
			t,
			"Assign",
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		)
	})
}

func TestPairingRejectsRevokedInitiatingSession(t *testing.T) {
	f := newDeviceFixture(t)
	f.allowApproval()
	f.kiosk.RevokedAt = time.Now()
	f.tx.On("Commit").Return(nil).Once()
	assert.ErrorIs(t, f.approve(t), domain.ErrInvalidPairing)
	f.roles.AssertNotCalled(
		t,
		"Assign",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
}

func TestPairingRechecksCodeExpiryAfterLockWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newDeviceFixture(t)
		f.allowApproval()
		for _, call := range f.repo.ExpectedCalls {
			if call.Method == "FindDevicePairing" {
				call.Run(func(mock.Arguments) { time.Sleep(domain.PairingLifetime + time.Nanosecond) })
			}
		}
		f.tx.On("Commit").Return(nil).Once()
		assert.ErrorIs(t, f.approve(t), domain.ErrInvalidPairing)
		f.roles.AssertNotCalled(
			t,
			"Assign",
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		)
	})
}

func TestPairingRejectsApproverSessionRevokedAfterAuthentication(t *testing.T) {
	f := newDeviceFixture(t)
	f.allowApproval()
	f.approver.RevokedAt = time.Now()
	assert.ErrorIs(t, f.approve(t), domain.ErrNotAuthenticated)
	f.tx.AssertNotCalled(t, "Commit")
	f.roles.AssertNotCalled(
		t,
		"Assign",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
}

func TestPairingAttemptsAreBoundedByApprovingIdentity(t *testing.T) {
	f := newDeviceFixture(t)
	f.allowApproval()
	f.pairing.ConsumedAt = time.Now()
	f.tx.On("Commit").Return(nil).Times(10)
	for range 10 {
		assert.ErrorIs(t, f.approve(t), domain.ErrInvalidPairing)
	}
	assert.ErrorIs(
		t,
		f.uc.Approve(
			t.Context(),
			f.competition.ID,
			"ABCDEFGH",
			"Device",
			netip.MustParseAddr("192.0.2.2"),
		),
		domain.ErrAuthRateLimited,
	)
	f.tx.AssertExpectations(t)
}

func TestPairingApprovalIPBudgetCannotBeBypassedByChangingIdentities(t *testing.T) {
	f := newDeviceFixture(t)
	f.allowApproval()
	f.pairing.ConsumedAt = time.Now()
	f.tx.On("Commit").Return(nil).Times(60)
	for i := range 61 {
		auth := new(authorizerMock)
		auth.On(
			"GetAuthentication",
			mock.Anything,
		).Return(
			domain.Authentication{
				Identity:  domain.Identity{ID: uuid.NewV4()},
				SessionID: uuid.NewV4(),
			},
			nil,
		)
		auth.On(
			"Authorize",
			mock.Anything,
			domain.ManageCompetition,
			f.competition,
		).Return(nil)
		f.uc.Authorizer = auth
		err := f.approve(t)
		if i < 60 {
			assert.ErrorIs(t, err, domain.ErrInvalidPairing)
		} else {
			assert.ErrorIs(t, err, domain.ErrAuthRateLimited)
		}
	}
	f.tx.AssertExpectations(t)
}

func TestPairingStatusUsesOnlyAuthenticatedInitiatingSession(t *testing.T) {
	f := newDeviceFixture(t)
	f.repo.On(
		"GetDevicePairing",
		mock.Anything,
		nil,
		f.approver.ID,
	).Return(
		domain.DevicePairing{},
		domain.ErrNotFound,
	).Once()
	_, err := f.uc.Status(t.Context())
	assert.ErrorIs(t, err, domain.ErrNotFound)
	f.repo.AssertCalled(t, "GetDevicePairing", mock.Anything, nil, f.approver.ID)
}

func TestPairingReusesPersonalSessionAndAllowsConsecutiveCodesWithoutReset(t *testing.T) {
	f := newDeviceFixture(t)
	service := new(deviceSessionsMock)
	f.uc.Sessions = service
	service.On(
		"Resolve",
		mock.Anything,
		"personal-cookie",
	).Return(
		f.approver,
		domain.Identity{
			ID:    f.approver.IdentityID,
			Email: "organizer@example.invalid",
		},
		false,
		nil,
	)
	f.repo.On(
		"GetDevicePairing",
		mock.Anything,
		f.tx,
		f.approver.ID,
	).Return(
		domain.DevicePairing{},
		domain.ErrNotFound,
	).Once()
	f.repo.On("GetSessionByID", mock.Anything, f.tx, f.approver.ID).Return(func(domain.SessionID) domain.Session { return f.approver }, nil)
	f.repo.On("InsertDevicePairing", mock.Anything, f.tx, mock.Anything).Run(func(a mock.Arguments) { f.pairing = a.Get(2).(domain.DevicePairing) }).Return(nil).Once()
	f.tx.On("Commit").Return(nil).Times(3)
	code, session, secret, err := f.uc.Start(t.Context(), "personal-cookie", f.ip)
	require.NoError(t, err)
	assert.Equal(t, f.approver, session)
	assert.Equal(t, "personal-cookie", secret)
	assert.Len(t, code.Code, 8)
	f.repo.On("GetDevicePairing", mock.Anything, f.tx, f.approver.ID).Return(f.pairing, nil)
	f.repo.On("UpdateDevicePairing", mock.Anything, f.tx, mock.Anything).Run(func(a mock.Arguments) { f.pairing = a.Get(2).(domain.DevicePairing) }).Return(nil).Twice()
	_, session, secret, err = f.uc.Start(t.Context(), "personal-cookie", f.ip)
	require.NoError(t, err)
	assert.Equal(t, f.approver, session)
	assert.Equal(t, "personal-cookie", secret)
	f.repo.On("GetSessionRegistrationDevices", mock.Anything, f.tx, f.approver.ID).Return([]domain.RegistrationDevice{{CompetitionID: f.competition.ID}}, nil)
	f.repo.On("RevokeRegistrationDevice", mock.Anything, f.tx, f.approver.IdentityID, f.competition.ID).Return(nil).Once()
	require.NoError(t, f.uc.Stop(t.Context()))
	assert.True(t, f.pairing.ConsumedAt.IsZero())
	service.AssertNotCalled(t, "Establish", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	f.tx.AssertExpectations(t)
}
