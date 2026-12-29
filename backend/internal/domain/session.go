package domain

import "time"

type Session struct {
	ID         SessionID
	IdentityID IdentityID
	SecretHash [32]byte
	CreatedAt  time.Time
	LastSeenAt time.Time
	ExpiresAt  time.Time
	RevokedAt  time.Time
}
