package domain_test

import (
	"slices"
	"testing"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/testutils"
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
		{domain.RegistrationGranterRole, domain.GrantRegistration, true},
		{domain.RegistrationGranterRole, domain.ManageScorecard, false},
		{domain.RegistrationGranterRole, domain.ManageCompetition, false},
		{domain.RegistrationGranterRole, domain.ManageOrganizer, false},
		{domain.RegistrationGranterRole, domain.ManagePlatform, false},
		{domain.RegistrationGranterRole, domain.Permission("unknown"), false},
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
		{domain.AdminRole, domain.Permission("unknown"), true},
		{domain.AuthRole("unknown"), domain.ManageScorecard, false},
		{domain.NilRole, domain.ManageScorecard, false},
	}
	for _, tc := range cases {
		t.Run(string(tc.role)+"/"+string(tc.permission), func(t *testing.T) {
			assert.Equal(t, tc.allowed, domain.RoleAllows(tc.role, tc.permission))
		})
	}
}

func TestPermissionScopeKinds(t *testing.T) {
	competitionID := testutils.RandomCompetitionID()
	competitorID := domain.CompetitorID(1)
	ownership := domain.OwnershipData{OrganizerID: 1}
	tick := testutils.MustTick(domain.Tick{
		ID:            1,
		Revision:      1,
		CompetitionID: competitionID,
		Ownership: domain.OwnershipData{
			OrganizerID:  1,
			CompetitorID: &competitorID,
		},
	})
	cases := []struct {
		name        string
		scope       domain.Scope
		permissions []domain.Permission
	}{
		{"platform", domain.PlatformResource{}.Scope(), []domain.Permission{domain.ManagePlatform}},
		{
			"organizer",
			domain.Organizer{ID: 1}.Scope(),
			[]domain.Permission{domain.ManageOrganizer},
		},
		{
			"organizer_invite",
			domain.OrganizerInvite{
				ID:          testutils.RandomCompetitionID(),
				OrganizerID: 1,
			}.Scope(),
			[]domain.Permission{domain.ManageOrganizer},
		},
		{
			"competition",
			domain.Competition{
				ID:        competitionID,
				Ownership: ownership,
			}.Scope(),
			[]domain.Permission{
				domain.ManageCompetition,
				domain.GrantRegistration,
			},
		},
		{
			"competitor",
			domain.Competitor{
				ID:            1,
				CompetitionID: competitionID,
				Ownership:     ownership,
			}.Scope(),
			[]domain.Permission{
				domain.ManageCompetition,
				domain.ManageScorecard,
			},
		},
		{
			"category",
			domain.Category{
				ID:            1,
				CompetitionID: competitionID,
				Ownership:     ownership,
			}.Scope(),
			[]domain.Permission{domain.ManageCompetition},
		},
		{
			"problem",
			domain.Problem{
				ID:            1,
				CompetitionID: competitionID,
				Ownership:     ownership,
			}.Scope(),
			[]domain.Permission{domain.ManageCompetition},
		},
		{
			"tick",
			tick.Scope(),
			[]domain.Permission{
				domain.ManageCompetition,
				domain.ManageScorecard,
			},
		},
		{
			"raffle",
			domain.Raffle{
				ID:            1,
				CompetitionID: competitionID,
				Ownership:     ownership,
			}.Scope(),
			[]domain.Permission{domain.ManageCompetition},
		},
		{"zero_scope", domain.Scope{}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, permission := range []domain.Permission{
				domain.ManagePlatform,
				domain.ManageOrganizer,
				domain.ManageCompetition,
				domain.ManageScorecard,
				domain.GrantRegistration,
				domain.Permission("unknown"),
			} {
				assert.Equal(
					t,
					slices.Contains(
						tc.permissions,
						permission,
					),
					domain.PermissionApplies(
						permission,
						tc.scope,
					),
					permission,
				)
			}
		})
	}
}

func TestInvalidScopeRecordsAreDenied(t *testing.T) {
	competitionID := testutils.RandomCompetitionID()
	competitorID := domain.CompetitorID(0)
	for _, scope := range []domain.Scope{
		domain.Organizer{}.Scope(),
		domain.Organizer{ID: -1}.Scope(),
		domain.OrganizerInvite{OrganizerID: 1}.Scope(),
		domain.OrganizerInvite{ID: testutils.RandomCompetitionID()}.Scope(),
		domain.Competition{ID: competitionID}.Scope(),
		domain.Competition{Ownership: domain.OwnershipData{OrganizerID: 1}}.Scope(),
		domain.Competitor{
			ID:        1,
			Ownership: domain.OwnershipData{OrganizerID: 1},
		}.Scope(),
		domain.Competitor{
			CompetitionID: competitionID,
			Ownership:     domain.OwnershipData{OrganizerID: 1},
		}.Scope(),
		domain.Category{}.Scope(),
		domain.Problem{}.Scope(),
		domain.Raffle{}.Scope(),
		domain.Tick{}.Scope(),
		domain.Tick{
			ID:            1,
			CompetitionID: competitionID,
			Ownership:     domain.OwnershipData{OrganizerID: 1},
		}.Scope(),
		domain.Tick{
			ID:            1,
			CompetitionID: competitionID,
			Ownership: domain.OwnershipData{
				OrganizerID:  1,
				CompetitorID: &competitorID,
			},
		}.Scope(),
	} {
		for _, permission := range []domain.Permission{
			domain.ManagePlatform,
			domain.ManageOrganizer,
			domain.ManageCompetition,
			domain.ManageScorecard,
			domain.GrantRegistration,
		} {
			assert.False(t, domain.PermissionApplies(permission, scope))
		}
	}
}

func TestScopesSnapshotLoadedRelationships(t *testing.T) {
	competitionID := testutils.RandomCompetitionID()
	competitorID := domain.CompetitorID(2)
	tick := testutils.MustTick(domain.Tick{
		ID:            1,
		Revision:      1,
		CompetitionID: competitionID,
		Ownership: domain.OwnershipData{
			OrganizerID:  3,
			CompetitorID: &competitorID,
		},
	})
	scope := tick.Scope()
	competitorID = 4
	testutils.MustTick(tick)
	ownership := scope.Ownership()
	assert.Equal(t, domain.OrganizerID(3), ownership.OrganizerID)
	assert.Equal(t, domain.CompetitorID(2), *ownership.CompetitorID)
	assert.Equal(t, competitionID, scope.CompetitionID())
	*ownership.CompetitorID = 5
	assert.Equal(t, domain.CompetitorID(2), *scope.Ownership().CompetitorID)
	assert.Equal(
		t,
		domain.OrganizerID(6),
		domain.Organizer{ID: 6}.Scope().Ownership().OrganizerID,
	)
}
