package domain

import "time"

type RoleGrant struct {
	Role       Role
	ResourceID CompetitorID
	IssuedBy   IdentityID
	IssuedAt   time.Time
	ExpiresAt  time.Time
	ID         string
}

type RoleCompletion struct {
	RoleGrant
	SessionID SessionID
}
