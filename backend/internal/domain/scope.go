package domain

import "time"

type scopeKind uint8

const (
	platformScope scopeKind = iota + 1
	organizerScope
	competitionScope
	competitorScope
	categoryScope
	problemScope
	tickScope
	raffleScope
)

type Scope struct {
	kind                 scopeKind
	organizerID          OrganizerID
	competitionID        CompetitionID
	competitorID         CompetitorID
	registrationDeadline time.Time
}

func (PlatformResource) Scope() Scope {
	return Scope{
		kind:                 platformScope,
		organizerID:          0,
		competitionID:        CompetitionID{},
		competitorID:         0,
		registrationDeadline: time.Time{},
	}
}

func (organizer Organizer) Scope() Scope {
	if organizer.ID <= 0 {
		return Scope{}
	}
	return Scope{
		kind:                 organizerScope,
		organizerID:          organizer.ID,
		competitionID:        CompetitionID{},
		competitorID:         0,
		registrationDeadline: time.Time{},
	}
}

func (invite OrganizerInvite) Scope() Scope {
	if invite.ID == (OrganizerInviteID{}) || invite.OrganizerID <= 0 {
		return Scope{}
	}
	return Scope{
		kind:                 organizerScope,
		organizerID:          invite.OrganizerID,
		competitionID:        CompetitionID{},
		competitorID:         0,
		registrationDeadline: time.Time{},
	}
}

func (competition Competition) Scope() Scope {
	scope := newCompetitionScope(
		competitionScope,
		competition.Ownership.OrganizerID,
		competition.ID,
		0,
	)
	scope.registrationDeadline = registrationDeviceDeadline(competition)
	return scope
}

func (competitor Competitor) Scope() Scope {
	if competitor.ID <= 0 {
		return Scope{}
	}
	return newCompetitionScope(
		competitorScope,
		competitor.Ownership.OrganizerID,
		competitor.CompetitionID,
		competitor.ID,
	)
}

func (category Category) Scope() Scope {
	if category.ID <= 0 {
		return Scope{}
	}
	return newCompetitionScope(
		categoryScope,
		category.Ownership.OrganizerID,
		category.CompetitionID,
		0,
	)
}

func (problem Problem) Scope() Scope {
	if problem.ID <= 0 {
		return Scope{}
	}
	return newCompetitionScope(problemScope, problem.Ownership.OrganizerID, problem.CompetitionID, 0)
}

func (tick Tick) Scope() Scope {
	if tick.ID <= 0 || tick.Ownership.CompetitorID == nil ||
		*tick.Ownership.CompetitorID <= 0 {
		return Scope{}
	}
	return newCompetitionScope(
		tickScope,
		tick.Ownership.OrganizerID,
		tick.CompetitionID,
		*tick.Ownership.CompetitorID,
	)
}

func (raffle Raffle) Scope() Scope {
	if raffle.ID <= 0 {
		return Scope{}
	}
	return newCompetitionScope(raffleScope, raffle.Ownership.OrganizerID, raffle.CompetitionID, 0)
}

func newCompetitionScope(kind scopeKind, organizerID OrganizerID, competitionID CompetitionID, competitorID CompetitorID) Scope {
	if organizerID <= 0 || competitionID == (CompetitionID{}) {
		return Scope{}
	}
	return Scope{
		kind:                 kind,
		organizerID:          organizerID,
		competitionID:        competitionID,
		competitorID:         competitorID,
		registrationDeadline: time.Time{},
	}
}

func (s Scope) CompetitionID() CompetitionID {
	return s.competitionID
}

func (s Scope) RegistrationDeadline() time.Time {
	return s.registrationDeadline
}

func (s Scope) Ownership() OwnershipData {
	ownership := OwnershipData{OrganizerID: s.organizerID, CompetitorID: nil}
	if s.competitorID != 0 {
		id := s.competitorID
		ownership.CompetitorID = &id
	}
	return ownership
}
