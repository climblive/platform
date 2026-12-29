package domain

import "time"

const PairingLifetime = 5 * time.Minute

type DevicePairing struct {
	SessionID  SessionID
	CodeHash   [32]byte
	CreatedAt  time.Time
	ExpiresAt  time.Time
	ConsumedAt time.Time
	Name       string
}

type IdentityRegistrationGranter struct {
	IdentityID    IdentityID
	CompetitionID CompetitionID
	CreatedAt     time.Time
	ExpiresAt     time.Time
	RevokedAt     time.Time
}

func registrationDeviceDeadline(competition Competition) time.Time {
	if competition.TimeEnd.IsZero() || !competition.ArchivedAt.IsZero() ||
		competition.GracePeriod < 0 {
		return time.Time{}
	}
	return competition.TimeEnd.Add(competition.GracePeriod)
}

func RegistrationDeviceExpiry(competition Competition) (time.Time, error) {
	expiry := registrationDeviceDeadline(competition)
	if expiry.IsZero() {
		return time.Time{}, ErrNotAllowed
	}
	if !time.Now().Before(expiry) {
		return time.Time{}, ErrCompetitionEnded
	}
	return expiry, nil
}
