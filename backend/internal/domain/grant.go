package domain

import "time"

type RoleGrant struct {
	ResourceID CompetitorID
	ExpiresAt  time.Time
}

type RoleCompletion struct {
	RoleGrant
	SessionID SessionID
}
