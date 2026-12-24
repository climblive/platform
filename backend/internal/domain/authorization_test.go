package domain_test

import (
	"testing"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestRolePermissions(t *testing.T) {
	cases := []struct {
		role       domain.AuthRole
		permission domain.Permission
		allowed    bool
	}{
		{domain.CompetitorRole, domain.ManageScorecard, true},
		{domain.CompetitorRole, domain.GrantRegistration, false},
		{domain.CompetitorRole, domain.ManageCompetition, false},
		{domain.CompetitorRole, domain.ManageOrganizer, false},
		{domain.CompetitorRole, domain.ManagePlatform, false},
		{domain.OrganizerRole, domain.ManageScorecard, true},
		{domain.OrganizerRole, domain.GrantRegistration, true},
		{domain.OrganizerRole, domain.ManageCompetition, true},
		{domain.OrganizerRole, domain.ManageOrganizer, true},
		{domain.OrganizerRole, domain.ManagePlatform, false},
		{domain.AdminRole, domain.ManageScorecard, true},
		{domain.AdminRole, domain.GrantRegistration, true},
		{domain.AdminRole, domain.ManageCompetition, true},
		{domain.AdminRole, domain.ManageOrganizer, true},
		{domain.AdminRole, domain.ManagePlatform, true},
		{domain.AdminRole, domain.Permission("unknown"), false},
		{domain.AuthRole("unknown"), domain.ManageScorecard, false},
		{domain.NilRole, domain.ManageScorecard, false},
	}
	for _, tc := range cases {
		t.Run(string(tc.role)+"/"+string(tc.permission), func(t *testing.T) {
			assert.Equal(t, tc.allowed, domain.RoleAllows(tc.role, tc.permission))
		})
	}
}

func TestPermissionResourceKinds(t *testing.T) {
	cases := []struct {
		name       string
		permission domain.Permission
		resource   domain.Resource
		allowed    bool
	}{
		{"platform", domain.ManagePlatform, domain.PlatformResource{}, true},
		{"organizer", domain.ManageOrganizer, domain.OrganizerResource(1), true},
		{"scorecard", domain.ManageScorecard, domain.CompetitorResource(1), true},
		{"organizer_not_scorecard", domain.ManageScorecard, domain.OrganizerResource(1), false},
		{"competitor_not_granter", domain.GrantRegistration, domain.CompetitorResource(1), false},
		{"competition_not_platform", domain.ManagePlatform, domain.Competition{}, false},
		{"competition_not_organizer", domain.ManageOrganizer, domain.Competition{}, false},
		{"unknown_permission", domain.Permission("unknown"), domain.PlatformResource{}, false},
		{"nil_resource", domain.ManagePlatform, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.allowed, domain.PermissionApplies(tc.permission, tc.resource))
		})
	}
}
