package domain

import "uuid"

type ResourceID int32

type CategoryID ResourceID
type CompetitorID ResourceID
type OrganizerID ResourceID
type ProblemID ResourceID
type RaffleID ResourceID
type RaffleWinnerID ResourceID
type UserID ResourceID
type TickID ResourceID
type TicketID = uuid.UUID

type OrganizerInviteID = uuid.UUID
type CompetitionID = uuid.UUID

type ResourceIDType interface {
	CategoryID |
		CompetitorID |
		OrganizerID |
		ProblemID |
		RaffleID |
		RaffleWinnerID |
		UserID |
		TickID
}

type ScoreEngineInstanceID = uuid.UUID
