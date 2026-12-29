package domain

import "time"

type EmailChallenge struct {
	ID             IdentityID
	Email          string
	CodeHash       [32]byte
	ContextHash    [32]byte
	CreatedAt      time.Time
	ExpiresAt      time.Time
	FailedAttempts int
	ConsumedAt     time.Time
}

type EmailAuthLimit struct {
	Key          [32]byte
	WindowStart  time.Time
	Issued       int
	Verified     int
	LastIssuedAt time.Time
}
