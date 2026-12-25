package domain

type Permission string

const (
	ManageScorecard   Permission = "manage_scorecard"
	GrantRegistration Permission = "grant_registration"
	ManageCompetition Permission = "manage_competition"
	ManageOrganizer   Permission = "manage_organizer"
	ManagePlatform    Permission = "manage_platform"
)

type Resource interface {
	roleResource()
}

type PlatformResource struct{}

func (PlatformResource) roleResource() {}
func (Organizer) roleResource()        {}
func (Competition) roleResource()      {}
func (Competitor) roleResource()       {}
func (Category) roleResource()         {}
func (Problem) roleResource()          {}
func (Tick) roleResource()             {}
func (Raffle) roleResource()           {}

func OrganizerResource(id OrganizerID) Resource {
	var resource Organizer
	resource.ID = id
	return resource
}

func CompetitionResource(id CompetitionID) Resource {
	var resource Competition
	resource.ID = id
	return resource
}

func CompetitorResource(id CompetitorID) Resource {
	var resource Competitor
	resource.ID = id
	return resource
}

func RoleAllows(role AuthRole, permission Permission) bool {
	switch role {
	case AdminRole:
		switch permission {
		case ManageScorecard, GrantRegistration, ManageCompetition, ManageOrganizer, ManagePlatform:
			return true
		}
	case OrganizerRole:
		switch permission {
		case ManageScorecard, GrantRegistration, ManageCompetition, ManageOrganizer:
			return true
		}
	case CompetitorRole:
		return permission == ManageScorecard
	}
	return false
}

func PermissionApplies(permission Permission, scope Scope) bool {
	switch permission {
	case ManagePlatform:
		return scope.kind == platformScope
	case ManageOrganizer:
		return scope.kind == organizerScope
	case GrantRegistration:
		return scope.kind == competitionScope
	case ManageScorecard:
		switch scope.kind {
		case competitorScope, tickScope:
			return true
		}
	case ManageCompetition:
		switch scope.kind {
		case competitionScope, competitorScope, categoryScope, problemScope, tickScope, raffleScope:
			return true
		}
	}
	return false
}
