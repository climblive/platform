package domain

import "uuid"

type ResourceID int32

type CategoryID ResourceID
type CompetitorID ResourceID
type OrganizerID ResourceID
type ProblemID ResourceID
type RaffleID ResourceID
type RaffleWinnerID ResourceID
type TickID ResourceID
type TicketID = uuid.UUID

type OrganizerInviteID = uuid.UUID
type CompetitionID = uuid.UUID
type IdentityID = uuid.UUID
type SessionID = uuid.UUID

type ResourceIDType interface {
	CategoryID |
		CompetitorID |
		OrganizerID |
		ProblemID |
		RaffleID |
		RaffleWinnerID |
		TickID
}

type ScoreEngineInstanceID = uuid.UUID
