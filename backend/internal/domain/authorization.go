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
	authorizationResource()
}

type PlatformResource struct{}

func (PlatformResource) authorizationResource() {}
func (Organizer) authorizationResource()        {}
func (Competition) authorizationResource()      {}
func (Competitor) authorizationResource()       {}
func (Category) authorizationResource()         {}
func (Problem) authorizationResource()          {}
func (Tick) authorizationResource()             {}
func (Raffle) authorizationResource()           {}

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

func PermissionApplies(permission Permission, resource Resource) bool {
	switch permission {
	case ManagePlatform:
		_, ok := resource.(PlatformResource)
		return ok
	case ManageOrganizer:
		_, ok := resource.(Organizer)
		return ok
	case GrantRegistration:
		_, ok := resource.(Competition)
		return ok
	case ManageScorecard:
		switch resource.(type) {
		case Competitor, Tick:
			return true
		}
	case ManageCompetition:
		switch resource.(type) {
		case Competition, Competitor, Category, Problem, Tick, Raffle:
			return true
		}
	}
	return false
}
