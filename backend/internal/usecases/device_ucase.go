package usecases

import (
	"context"
	"crypto/rand"
	"math/big"
	"net/netip"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/emailotp"
	"github.com/go-errors/errors"
)

const pairingAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

type deviceRepository interface {
	domain.Transactor
	GetCompetition(context.Context, domain.Transaction, domain.CompetitionID) (domain.Competition, error)
	LockCompetition(context.Context, domain.Transaction, domain.CompetitionID) error
	GetSessionByID(context.Context, domain.Transaction, domain.SessionID) (domain.Session, error)
	GetIdentity(context.Context, domain.Transaction, domain.IdentityID) (domain.Identity, error)
	InsertIdentity(context.Context, domain.Transaction, domain.Identity) error
	GetDevicePairing(context.Context, domain.Transaction, domain.SessionID) (domain.DevicePairing, error)
	FindDevicePairing(context.Context, domain.Transaction, [32]byte) (domain.DevicePairing, error)
	InsertDevicePairing(context.Context, domain.Transaction, domain.DevicePairing) error
	UpdateDevicePairing(context.Context, domain.Transaction, domain.DevicePairing) error
	LockEmailAuthLimit(context.Context, domain.Transaction, [32]byte) (domain.EmailAuthLimit, error)
	StoreEmailAuthLimit(context.Context, domain.Transaction, domain.EmailAuthLimit) error
	GetRegistrationDevices(context.Context, domain.Transaction, domain.CompetitionID) ([]domain.RegistrationDevice, error)
	GetSessionRegistrationDevices(context.Context, domain.Transaction, domain.SessionID) ([]domain.RegistrationDevice, error)
	RenameRegistrationDevice(context.Context, domain.Transaction, domain.IdentityID, string) error
	RevokeRegistrationDevice(context.Context, domain.Transaction, domain.IdentityID, domain.CompetitionID) error
}

type deviceSessions interface {
	sessionIssuer
	Resolve(context.Context, string) (domain.Session, domain.Identity, bool, error)
}

type DeviceUseCase struct {
	Repo       deviceRepository
	Authorizer domain.Authorizer
	Sessions   deviceSessions
	Roles      roleAssigner
	Hasher     *emailotp.Hasher
}

func (uc *DeviceUseCase) limit(ctx context.Context, tx domain.Transaction, key [32]byte, maximum int, interval time.Duration) error {
	limit, err := uc.Repo.LockEmailAuthLimit(ctx, tx, key)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	now := time.Now().UTC()
	if !now.Before(limit.WindowStart.Add(time.Hour)) {
		limit.WindowStart, limit.Issued = now, 0
	}
	if limit.Issued >= maximum ||
		(!limit.LastIssuedAt.IsZero() && now.Before(limit.LastIssuedAt.Add(interval))) {
		return errors.Wrap(domain.ErrAuthRateLimited, 0)
	}
	limit.Issued++
	limit.LastIssuedAt = now
	return uc.Repo.StoreEmailAuthLimit(ctx, tx, limit)
}

func pairingCode() string {
	code := make([]byte, 8)
	for i := range code {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(pairingAlphabet))))
		code[i] = pairingAlphabet[n.Int64()]
	}
	return string(code)
}

func (uc *DeviceUseCase) activeSession(ctx context.Context, tx domain.Transaction, id domain.SessionID, identityID domain.IdentityID) (domain.Session, error) {
	session, err := uc.Repo.GetSessionByID(ctx, tx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Session{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	if err != nil {
		return domain.Session{}, errors.Wrap(err, 0)
	}
	if !session.RevokedAt.IsZero() || !time.Now().Before(session.ExpiresAt) ||
		(identityID != (domain.IdentityID{}) && session.IdentityID != identityID) {
		return domain.Session{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	return session, nil
}

func (uc *DeviceUseCase) Start(ctx context.Context, previous string, ip netip.Addr) (domain.PairingCode, domain.Session, string, error) {
	if !ip.IsValid() {
		return domain.PairingCode{}, domain.Session{}, "", errors.Wrap(domain.ErrInvalidData, 0)
	}
	var current domain.Session
	if previous != "" {
		session, _, _, err := uc.Sessions.Resolve(ctx, previous)
		if err != nil && !errors.Is(err, domain.ErrNotAuthenticated) {
			return domain.PairingCode{}, domain.Session{}, "", err
		}
		current = session
	}
	tx, err := uc.Repo.Begin()
	if err != nil {
		return domain.PairingCode{}, domain.Session{}, "", errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	if err := uc.limit(
		ctx,
		tx,
		uc.Hasher.Hash(
			"pairing-issue-ip",
			ip.Unmap().String(),
		),
		60,
		0,
	); err != nil {
		return domain.PairingCode{}, domain.Session{}, "", err
	}
	pairing := domain.DevicePairing{}
	secret := previous
	if current.ID != (domain.SessionID{}) {
		pairing, err = uc.Repo.GetDevicePairing(ctx, tx, current.ID)
		if errors.Is(err, domain.ErrNotFound) {
			pairing, err = domain.DevicePairing{}, nil
		}
		if err != nil {
			return domain.PairingCode{}, domain.Session{}, "", errors.Wrap(err, 0)
		}
		current, err = uc.activeSession(ctx, tx, current.ID, current.IdentityID)
		if err != nil {
			return domain.PairingCode{}, domain.Session{}, "", err
		}
		if !pairing.ConsumedAt.IsZero() {
			return domain.PairingCode{}, domain.Session{}, "", errors.Wrap(
				domain.ErrBadState,
				0,
			)
		}
	} else {
		identity := domain.Identity{ID: uuid.NewV4(), Email: "", CreatedAt: time.Now().UTC()}
		if err := uc.Repo.InsertIdentity(ctx, tx, identity); err != nil {
			return domain.PairingCode{}, domain.Session{}, "", errors.Wrap(err, 0)
		}
		current, secret, err = uc.Sessions.Establish(ctx, tx, identity, previous)
		if err != nil {
			return domain.PairingCode{}, domain.Session{}, "", errors.Wrap(err, 0)
		}
	}
	code, now := pairingCode(), time.Now().UTC().Truncate(time.Microsecond)
	pairing.CodeHash, pairing.ExpiresAt = uc.Hasher.Hash(
		"pairing-code",
		code,
	), now.Add(domain.PairingLifetime)
	if pairing.SessionID == (domain.SessionID{}) {
		pairing.SessionID, pairing.CreatedAt = current.ID, now
		err = uc.Repo.InsertDevicePairing(ctx, tx, pairing)
	} else {
		err = uc.Repo.UpdateDevicePairing(ctx, tx, pairing)
	}
	if err != nil {
		return domain.PairingCode{}, domain.Session{}, "", errors.Wrap(err, 0)
	}
	if !time.Now().Before(current.ExpiresAt) {
		return domain.PairingCode{}, domain.Session{}, "", errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	if err := tx.Commit(); err != nil {
		return domain.PairingCode{}, domain.Session{}, "", errors.Wrap(err, 0)
	}
	return domain.PairingCode{Code: code, ExpiresAt: pairing.ExpiresAt}, current, secret, nil
}

func deviceName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 64 || strings.ContainsFunc(
		name,
		unicode.IsControl,
	) {
		return "", errors.Wrap(domain.ErrInvalidData, 0)
	}
	return name, nil
}

func (uc *DeviceUseCase) Approve(ctx context.Context, competitionID domain.CompetitionID, code, name string, ip netip.Addr) error {
	name, err := deviceName(name)
	if err != nil || !ip.IsValid() {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	auth, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	tx, err := uc.Repo.Begin()
	if err != nil {
		return errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	if err := uc.limit(
		ctx,
		tx,
		uc.Hasher.Hash(
			"pairing-approve-identity",
			auth.Identity.ID.String(),
		),
		10,
		0,
	); err != nil {
		return err
	}
	if err := uc.limit(
		ctx,
		tx,
		uc.Hasher.Hash(
			"pairing-approve-ip",
			ip.Unmap().String(),
		),
		60,
		0,
	); err != nil {
		return err
	}
	if err := uc.Repo.LockCompetition(ctx, tx, competitionID); err != nil {
		return errors.Wrap(err, 0)
	}
	competition, err := uc.Repo.GetCompetition(ctx, tx, competitionID)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	if err := uc.Authorizer.Authorize(
		ctx,
		domain.ManageCompetition,
		competition,
	); err != nil {
		return errors.Wrap(err, 0)
	}
	if _, err := domain.RegistrationDeviceExpiry(competition); err != nil {
		return errors.Wrap(err, 0)
	}
	code = strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code))
	pairing, err := uc.Repo.FindDevicePairing(ctx, tx, uc.Hasher.Hash("pairing-code", code))
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return errors.Wrap(err, 0)
	}
	if errors.Is(
		err,
		domain.ErrNotFound,
	) || !pairing.ConsumedAt.IsZero() || !time.Now().Before(pairing.ExpiresAt) {
		return commitInvalidPairing(tx)
	}
	session, err := uc.activeSession(ctx, tx, pairing.SessionID, domain.IdentityID{})
	if errors.Is(err, domain.ErrNotAuthenticated) {
		return commitInvalidPairing(tx)
	}
	if err != nil {
		return err
	}
	approver, err := uc.activeSession(ctx, tx, auth.SessionID, auth.Identity.ID)
	if err != nil {
		return err
	}
	if err := uc.Roles.Assign(
		ctx,
		tx,
		session.IdentityID,
		domain.RegistrationGranterRole,
		competition,
	); err != nil {
		return errors.Wrap(err, 0)
	}
	pairing.ConsumedAt, pairing.Name = time.Now().UTC(), name
	if err := uc.Repo.UpdateDevicePairing(ctx, tx, pairing); err != nil {
		return errors.Wrap(err, 0)
	}
	if !time.Now().Before(pairing.ExpiresAt) || !time.Now().Before(session.ExpiresAt) ||
		!time.Now().Before(approver.ExpiresAt) {
		return errors.Wrap(domain.ErrInvalidPairing, 0)
	}
	if _, err := domain.RegistrationDeviceExpiry(competition); err != nil {
		return errors.Wrap(err, 0)
	}
	if err := tx.Commit(); err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}

func commitInvalidPairing(tx domain.Transaction) error {
	if err := tx.Commit(); err != nil {
		return errors.Wrap(err, 0)
	}
	return errors.Wrap(domain.ErrInvalidPairing, 0)
}

func describeRegistrationDevice(device *domain.RegistrationDevice, competition domain.Competition) {
	device.CompetitionName = competition.Name
	expiry := competition.Scope().RegistrationDeadline()
	if !expiry.IsZero() && expiry.Before(device.ExpiresAt) {
		device.ExpiresAt = expiry
	}
	device.Active = device.Active && !expiry.IsZero() && device.RevokedAt.IsZero() &&
		time.Now().Before(device.ExpiresAt)
}

func (uc *DeviceUseCase) Status(ctx context.Context) (domain.PairingStatus, error) {
	auth, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return domain.PairingStatus{}, errors.Wrap(err, 0)
	}
	pairing, err := uc.Repo.GetDevicePairing(ctx, nil, auth.SessionID)
	if err != nil {
		return domain.PairingStatus{}, errors.Wrap(err, 0)
	}
	status := domain.PairingStatus{ExpiresAt: pairing.ExpiresAt, Device: nil}
	devices, err := uc.Repo.GetSessionRegistrationDevices(ctx, nil, auth.SessionID)
	if err != nil {
		return domain.PairingStatus{}, errors.Wrap(err, 0)
	}
	if !pairing.ConsumedAt.IsZero() {
		for _, device := range devices {
			competition, err := uc.Repo.GetCompetition(ctx, nil, device.CompetitionID)
			if err != nil {
				return domain.PairingStatus{}, errors.Wrap(err, 0)
			}
			describeRegistrationDevice(&device, competition)
			status.Device = &device
			if device.Active {
				break
			}
		}
	}
	return status, nil
}

func (uc *DeviceUseCase) Stop(ctx context.Context) error {
	auth, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	tx, err := uc.Repo.Begin()
	if err != nil {
		return errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	session, err := uc.activeSession(ctx, tx, auth.SessionID, auth.Identity.ID)
	if err != nil {
		return err
	}
	pairing, err := uc.Repo.GetDevicePairing(ctx, tx, session.ID)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	devices, err := uc.Repo.GetSessionRegistrationDevices(ctx, tx, session.ID)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	for _, device := range devices {
		if err := uc.Repo.RevokeRegistrationDevice(ctx, tx, session.IdentityID, device.CompetitionID); err != nil {
			return errors.Wrap(err, 0)
		}
	}
	pairing.ConsumedAt, pairing.ExpiresAt = time.Time{}, time.Now().UTC()
	if err := uc.Repo.UpdateDevicePairing(ctx, tx, pairing); err != nil {
		return errors.Wrap(err, 0)
	}
	if !time.Now().Before(session.ExpiresAt) {
		return errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	if err := tx.Commit(); err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}

func (uc *DeviceUseCase) List(ctx context.Context, competitionID domain.CompetitionID) ([]domain.RegistrationDevice, error) {
	competition, err := uc.Repo.GetCompetition(ctx, nil, competitionID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	if err := uc.Authorizer.Authorize(
		ctx,
		domain.ManageCompetition,
		competition,
	); err != nil {
		return nil, errors.Wrap(err, 0)
	}
	devices, err := uc.Repo.GetRegistrationDevices(ctx, nil, competition.ID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}
	for i := range devices {
		describeRegistrationDevice(&devices[i], competition)
	}
	return devices, nil
}

func (uc *DeviceUseCase) Manage(ctx context.Context, competitionID domain.CompetitionID, identityID domain.IdentityID, name *string) error {
	tx, err := uc.Repo.Begin()
	if err != nil {
		return errors.Wrap(err, 0)
	}
	defer tx.Rollback()
	if err := uc.Repo.LockCompetition(ctx, tx, competitionID); err != nil {
		return errors.Wrap(err, 0)
	}
	competition, err := uc.Repo.GetCompetition(ctx, tx, competitionID)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	if err := uc.Authorizer.Authorize(
		ctx,
		domain.ManageCompetition,
		competition,
	); err != nil {
		return errors.Wrap(err, 0)
	}
	auth, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	session, err := uc.activeSession(ctx, tx, auth.SessionID, auth.Identity.ID)
	if err != nil {
		return err
	}
	devices, err := uc.Repo.GetRegistrationDevices(ctx, tx, competition.ID)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	found := false
	for _, device := range devices {
		found = found || device.IdentityID == identityID
	}
	if !found {
		return errors.Wrap(domain.ErrNotFound, 0)
	}
	if name == nil {
		err = uc.Repo.RevokeRegistrationDevice(ctx, tx, identityID, competition.ID)
	} else {
		value, validationErr := deviceName(*name)
		if validationErr != nil {
			return validationErr
		}
		err = uc.Repo.RenameRegistrationDevice(ctx, tx, identityID, value)
	}
	if err != nil {
		return errors.Wrap(err, 0)
	}
	if !time.Now().Before(session.ExpiresAt) {
		return errors.Wrap(domain.ErrNotAuthenticated, 0)
	}
	if err := tx.Commit(); err != nil {
		return errors.Wrap(err, 0)
	}
	return nil
}
