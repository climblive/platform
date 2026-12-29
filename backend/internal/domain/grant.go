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

type RegistrationGrant struct {
	CompetitionID CompetitionID
	ExpiresAt     time.Time
}

type RegistrationCompletion struct {
	RegistrationGrant
	SessionID SessionID
}
