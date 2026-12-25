package domain

import (
	"context"
)

type Role string

type AuthRole = Role

const (
	NilRole        AuthRole = ""
	CompetitorRole AuthRole = "competitor"
	JudgeRole      AuthRole = "judge"
	OrganizerRole  AuthRole = "organizer"
	AdminRole      AuthRole = "admin"
)

func (role AuthRole) OneOf(roles ...AuthRole) bool {
	for _, otherRole := range roles {
		if role == otherRole {
			return true
		}
	}

	return false
}

type Authorizer interface {
	Authorize(ctx context.Context, permission Permission, scope Scope) error
	GetAuthentication(ctx context.Context) (Authentication, error)
}

type Authentication struct {
	Regcode   string
	Username  string
	Identity  Identity
	SessionID SessionID
}
