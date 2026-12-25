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

func TestPermissionScopeKinds(t *testing.T) {
	competitionID := testutils.RandomCompetitionID()
	competitorID := domain.CompetitorID(1)
	ownership := domain.OwnershipData{OrganizerID: 1}
	tick := testutils.MustTick(domain.Tick{ID: 1, Revision: 1, CompetitionID: competitionID, Ownership: domain.OwnershipData{OrganizerID: 1, CompetitorID: &competitorID}})
	cases := []struct {
		name        string
		scope       domain.Scope
		permissions []domain.Permission
	}{
		{"platform", domain.PlatformScope(), []domain.Permission{domain.ManagePlatform}},
		{"organizer", domain.OrganizerScope(domain.Organizer{ID: 1}), []domain.Permission{domain.ManageOrganizer}},
		{"organizer_invite", domain.OrganizerScopeFromInvite(domain.OrganizerInvite{ID: testutils.RandomCompetitionID(), OrganizerID: 1}), []domain.Permission{domain.ManageOrganizer}},
		{"competition", domain.CompetitionScope(domain.Competition{ID: competitionID, Ownership: ownership}), []domain.Permission{domain.ManageCompetition, domain.GrantRegistration}},
		{"competitor", domain.CompetitorScope(domain.Competitor{ID: 1, CompetitionID: competitionID, Ownership: ownership}), []domain.Permission{domain.ManageCompetition, domain.ManageScorecard}},
		{"category", domain.CategoryScope(domain.Category{ID: 1, CompetitionID: competitionID, Ownership: ownership}), []domain.Permission{domain.ManageCompetition}},
		{"problem", domain.ProblemScope(domain.Problem{ID: 1, CompetitionID: competitionID, Ownership: ownership}), []domain.Permission{domain.ManageCompetition}},
		{"tick", domain.TickScope(tick), []domain.Permission{domain.ManageCompetition, domain.ManageScorecard}},
		{"raffle", domain.RaffleScope(domain.Raffle{ID: 1, CompetitionID: competitionID, Ownership: ownership}), []domain.Permission{domain.ManageCompetition}},
		{"zero_scope", domain.Scope{}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, permission := range []domain.Permission{domain.ManagePlatform, domain.ManageOrganizer, domain.ManageCompetition, domain.ManageScorecard, domain.GrantRegistration, domain.Permission("unknown")} {
				assert.Equal(t, slices.Contains(tc.permissions, permission), domain.PermissionApplies(permission, tc.scope), permission)
			}
		})
	}
}

func TestInvalidScopeRecordsAreDenied(t *testing.T) {
	competitionID := testutils.RandomCompetitionID()
	competitorID := domain.CompetitorID(0)
	for _, scope := range []domain.Scope{
		domain.OrganizerScope(domain.Organizer{}),
		domain.OrganizerScope(domain.Organizer{ID: -1}),
		domain.OrganizerScopeFromInvite(domain.OrganizerInvite{OrganizerID: 1}),
		domain.OrganizerScopeFromInvite(domain.OrganizerInvite{ID: testutils.RandomCompetitionID()}),
		domain.CompetitionScope(domain.Competition{ID: competitionID}),
		domain.CompetitionScope(domain.Competition{Ownership: domain.OwnershipData{OrganizerID: 1}}),
		domain.CompetitorScope(domain.Competitor{ID: 1, Ownership: domain.OwnershipData{OrganizerID: 1}}),
		domain.CompetitorScope(domain.Competitor{CompetitionID: competitionID, Ownership: domain.OwnershipData{OrganizerID: 1}}),
		domain.CategoryScope(domain.Category{}),
		domain.ProblemScope(domain.Problem{}),
		domain.RaffleScope(domain.Raffle{}),
		domain.TickScope(domain.Tick{}),
		domain.TickScope(domain.Tick{ID: 1, CompetitionID: competitionID, Ownership: domain.OwnershipData{OrganizerID: 1}}),
		domain.TickScope(domain.Tick{ID: 1, CompetitionID: competitionID, Ownership: domain.OwnershipData{OrganizerID: 1, CompetitorID: &competitorID}}),
	} {
		for _, permission := range []domain.Permission{domain.ManagePlatform, domain.ManageOrganizer, domain.ManageCompetition, domain.ManageScorecard, domain.GrantRegistration} {
			assert.False(t, domain.PermissionApplies(permission, scope))
		}
	}
}

func TestScopesSnapshotLoadedRelationships(t *testing.T) {
	competitionID := testutils.RandomCompetitionID()
	competitorID := domain.CompetitorID(2)
	tick := testutils.MustTick(domain.Tick{ID: 1, Revision: 1, CompetitionID: competitionID, Ownership: domain.OwnershipData{OrganizerID: 3, CompetitorID: &competitorID}})
	scope := domain.TickScope(tick)
	competitorID = 4
	testutils.MustTick(tick)
	ownership := scope.Ownership()
	assert.Equal(t, domain.OrganizerID(3), ownership.OrganizerID)
	assert.Equal(t, domain.CompetitorID(2), *ownership.CompetitorID)
	assert.Equal(t, competitionID, scope.CompetitionID())
	*ownership.CompetitorID = 5
	assert.Equal(t, domain.CompetitorID(2), *scope.Ownership().CompetitorID)
	assert.Equal(t, domain.OrganizerID(6), domain.OrganizerScope(domain.Organizer{ID: 6}).Ownership().OrganizerID)
}
