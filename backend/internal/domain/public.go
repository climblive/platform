package domain

import (
	"time"
)

type Tenths int64

type PairingCode struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type RegistrationDevice struct {
	IdentityID      IdentityID    `json:"identityId"`
	CompetitionID   CompetitionID `json:"competitionId"`
	CompetitionName string        `json:"competitionName"`
	Name            string        `json:"name"`
	CreatedAt       time.Time     `json:"createdAt"`
	ExpiresAt       time.Time     `json:"expiresAt"`
	RevokedAt       time.Time     `json:"revokedAt,omitzero"`
	Active          bool          `json:"active"`
}

type PairingStatus struct {
	ExpiresAt time.Time           `json:"expiresAt"`
	Device    *RegistrationDevice `json:"device,omitzero"`
}

type EmailSignInChallenge struct {
	ID        IdentityID `json:"id"`
	Email     string     `json:"email"`
	ExpiresAt time.Time  `json:"expiresAt"`
	ResendAt  time.Time  `json:"resendAt"`
}

type EventFilter struct {
	CompetitionID CompetitionID       `json:"competitionId,omitzero"`
	CompetitorID  CompetitorID        `json:"competitorId,omitzero"`
	EventTypes    map[string]struct{} `json:"eventTypes,omitzero"`
}

type GlobalStats struct {
	Competitions int64 `json:"competitions"`
	Competitors  int64 `json:"competitors"`
	Ticks        int64 `json:"ticks"`
}

type ColorRGB string

type OwnershipData struct {
	OrganizerID  OrganizerID   `json:"organizerId"`
	CompetitorID *CompetitorID `json:"-"`
}

type Category struct {
	ID            CategoryID    `json:"id"`
	Ownership     OwnershipData `json:"-"`
	CompetitionID CompetitionID `json:"competitionId"`
	Name          string        `json:"name"`
	Description   string        `json:"description,omitzero"`
	TimeBegin     time.Time     `json:"timeBegin"`
	TimeEnd       time.Time     `json:"timeEnd"`
}

type CategoryTemplate struct {
	Name        string    `json:"name"`
	Description string    `json:"description,omitzero"`
	TimeBegin   time.Time `json:"timeBegin"`
	TimeEnd     time.Time `json:"timeEnd"`
}

type CategoryPatch struct {
	Name        Patch[string]    `json:"name,omitzero" tstype:"string"`
	Description Patch[string]    `json:"description,omitzero" tstype:"string"`
	TimeBegin   Patch[time.Time] `json:"timeBegin,omitzero" tstype:"Date"`
	TimeEnd     Patch[time.Time] `json:"timeEnd,omitzero" tstype:"Date"`
}

type Competitor struct {
	ID                  CompetitorID  `json:"id"`
	Ownership           OwnershipData `json:"-"`
	CompetitionID       CompetitionID `json:"competitionId"`
	CategoryID          CategoryID    `json:"categoryId,omitzero"`
	Name                string        `json:"name,omitzero"`
	Entered             time.Time     `json:"entered,omitzero"`
	WithdrawnFromFinals bool          `json:"withdrawnFromFinals"`
	Disqualified        bool          `json:"disqualified"`
	ScrubbedAt          time.Time     `json:"scrubbedAt,omitzero"`
	ScrubBefore         time.Time     `json:"scrubBefore,omitzero"`
	Result              *Result       `json:"result,omitzero"`
}

type CompetitorRegistrationRequest struct {
	CategoryID          CategoryID `json:"categoryId"`
	Name                string     `json:"name"`
	WithdrawnFromFinals bool       `json:"withdrawnFromFinals"`
}

type SignedToken struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type RecoveryConfirmation struct {
	Completion      SignedToken   `json:"completion"`
	CompetitorID    CompetitorID  `json:"competitorId"`
	CompetitorName  string        `json:"competitorName"`
	CompetitionID   CompetitionID `json:"competitionId"`
	CompetitionName string        `json:"competitionName"`
	Identity        Identity      `json:"identity"`
}

type RegistrationConfirmation struct {
	Completion      SignedToken   `json:"completion"`
	CompetitionID   CompetitionID `json:"competitionId"`
	CompetitionName string        `json:"competitionName"`
	Identity        Identity      `json:"identity"`
}

type CompetitorAssociation struct {
	IdentityID IdentityID `json:"identityId"`
	Email      string     `json:"email,omitzero"`
}

type Ticket struct {
	ID               TicketID      `json:"id"`
	Number           int           `json:"number"`
	CompetitionID    CompetitionID `json:"competitionId"`
	RegistrationCode string        `json:"registrationCode"`
	CompetitorID     CompetitorID  `json:"competitorId,omitzero"`
	CreatedAt        time.Time     `json:"createdAt"`
	ClaimedAt        time.Time     `json:"claimedAt,omitzero"`
}

type CompetitorPatch struct {
	CategoryID          Patch[CategoryID] `json:"categoryId,omitzero" tstype:"CategoryID"`
	Name                Patch[string]     `json:"name,omitzero" tstype:"string"`
	WithdrawnFromFinals Patch[bool]       `json:"withdrawnFromFinals,omitzero" tstype:"boolean"`
	Disqualified        Patch[bool]       `json:"disqualified,omitzero" tstype:"boolean"`
}

type Competition struct {
	ID                    CompetitionID `json:"id"`
	Ownership             OwnershipData `json:"ownership"`
	ArchivedAt            time.Time     `json:"archivedAt,omitzero"`
	Location              string        `json:"location,omitzero"`
	Country               string        `json:"country"`
	Name                  string        `json:"name"`
	Description           string        `json:"description,omitzero"`
	QualifyingProblems    int           `json:"qualifyingProblems"`
	Finalists             int           `json:"finalists"`
	UsePoints             bool          `json:"usePoints"`
	PooledPoints          bool          `json:"pooledPoints"`
	MaxAttempts           int           `json:"maxAttempts"`
	PointDeduction        Tenths        `json:"pointDeduction"`
	Info                  string        `json:"info,omitzero"`
	GracePeriod           time.Duration `json:"gracePeriod"`
	NameRetentionTime     time.Duration `json:"nameRetentionTime"`
	TimeBegin             time.Time     `json:"timeBegin,omitzero"`
	TimeEnd               time.Time     `json:"timeEnd,omitzero"`
	Created               time.Time     `json:"created"`
	CreatedBy             IdentityID    `json:"-"`
	DuplicatedFrom        CompetitionID `json:"duplicatedFrom,omitzero"`
	RegisteredCompetitors int           `json:"registeredCompetitors"`
}

type CompetitionTemplate struct {
	Location           string        `json:"location,omitzero"`
	Country            string        `json:"country"`
	Name               string        `json:"name"`
	Description        string        `json:"description,omitzero"`
	QualifyingProblems int           `json:"qualifyingProblems"`
	Finalists          int           `json:"finalists"`
	UsePoints          bool          `json:"usePoints"`
	PooledPoints       bool          `json:"pooledPoints"`
	MaxAttempts        int           `json:"maxAttempts"`
	PointDeduction     Tenths        `json:"pointDeduction"`
	Info               string        `json:"info,omitzero"`
	GracePeriod        time.Duration `json:"gracePeriod"`
	NameRetentionTime  time.Duration `json:"nameRetentionTime"`
}

type CompetitionPatch struct {
	Location           Patch[string]        `json:"location,omitzero" tstype:"string"`
	Country            Patch[string]        `json:"country,omitzero" tstype:"string"`
	Name               Patch[string]        `json:"name,omitzero" tstype:"string"`
	Description        Patch[string]        `json:"description,omitzero" tstype:"string"`
	QualifyingProblems Patch[int]           `json:"qualifyingProblems,omitzero" tstype:"number"`
	Finalists          Patch[int]           `json:"finalists,omitzero" tstype:"number"`
	UsePoints          Patch[bool]          `json:"usePoints,omitzero" tstype:"boolean"`
	PooledPoints       Patch[bool]          `json:"pooledPoints,omitzero" tstype:"boolean"`
	MaxAttempts        Patch[int]           `json:"maxAttempts,omitzero" tstype:"number"`
	PointDeduction     Patch[Tenths]        `json:"pointDeduction,omitzero" tstype:"number"`
	Info               Patch[string]        `json:"info,omitzero" tstype:"string"`
	GracePeriod        Patch[time.Duration] `json:"gracePeriod,omitzero" tstype:"number"`
}

type CompetitionDuplicationRequest struct {
	IncludeProblems   bool          `json:"includeProblems"`
	IncludeCategories bool          `json:"includeCategories"`
	NameRetentionTime time.Duration `json:"nameRetentionTime"`
}

type CompetitionTransferRequest struct {
	NewOrganizerID OrganizerID `json:"newOrganizerId"`
}

type Organizer struct {
	ID        OrganizerID   `json:"id"`
	Ownership OwnershipData `json:"-"`
	Name      string        `json:"name"`
}

type OrganizerTemplate struct {
	Name string `json:"name"`
}

type OrganizerPatch struct {
	Name Patch[string] `json:"name,omitzero" tstype:"string"`
}

type OrganizerInvite struct {
	ID            OrganizerInviteID `json:"id"`
	OrganizerID   OrganizerID       `json:"organizerId"`
	OrganizerName string            `json:"organizerName"`
	ExpiresAt     time.Time         `json:"expiresAt"`
}

type ProblemValue struct {
	PointsZone1 int `json:"pointsZone1,omitzero"`
	PointsZone2 int `json:"pointsZone2,omitzero"`
	PointsTop   int `json:"pointsTop"`
	FlashBonus  int `json:"flashBonus,omitzero"`
}

type PointValue struct {
	CompetitorID CompetitorID `json:"competitorId"`
	ProblemID    ProblemID    `json:"problemId"`
	Current      Tenths       `json:"current"`
	Zone1        Tenths       `json:"zone1"`
	Zone2        Tenths       `json:"zone2"`
	Top          Tenths       `json:"top"`
	FlashBonus   Tenths       `json:"flashBonus"`
}

type Problem struct {
	ID                 ProblemID     `json:"id"`
	Ownership          OwnershipData `json:"-"`
	CompetitionID      CompetitionID `json:"competitionId"`
	Label              string        `json:"label"`
	HoldColorPrimary   string        `json:"holdColorPrimary"`
	HoldColorSecondary string        `json:"holdColorSecondary,omitzero"`
	Description        string        `json:"description,omitzero"`
	Zone1Enabled       bool          `json:"zone1Enabled"`
	Zone2Enabled       bool          `json:"zone2Enabled"`

	ProblemValue `tstype:",extends"`
}

type ProblemTemplate struct {
	Label              string `json:"label"`
	HoldColorPrimary   string `json:"holdColorPrimary"`
	HoldColorSecondary string `json:"holdColorSecondary,omitzero"`
	Description        string `json:"description,omitzero"`
	Zone1Enabled       bool   `json:"zone1Enabled"`
	Zone2Enabled       bool   `json:"zone2Enabled"`

	ProblemValue `tstype:",extends"`
}

type ProblemPatch struct {
	Label              Patch[string] `json:"label,omitzero" tstype:"string"`
	HoldColorPrimary   Patch[string] `json:"holdColorPrimary,omitzero" tstype:"string"`
	HoldColorSecondary Patch[string] `json:"holdColorSecondary,omitzero" tstype:"string"`
	Description        Patch[string] `json:"description,omitzero" tstype:"string"`
	Zone1Enabled       Patch[bool]   `json:"zone1Enabled,omitzero" tstype:"boolean"`
	Zone2Enabled       Patch[bool]   `json:"zone2Enabled,omitzero" tstype:"boolean"`
	PointsZone1        Patch[int]    `json:"pointsZone1,omitzero" tstype:"number"`
	PointsZone2        Patch[int]    `json:"pointsZone2,omitzero" tstype:"number"`
	PointsTop          Patch[int]    `json:"pointsTop,omitzero" tstype:"number"`
	FlashBonus         Patch[int]    `json:"flashBonus,omitzero" tstype:"number"`
}

type Raffle struct {
	ID            RaffleID      `json:"id"`
	Ownership     OwnershipData `json:"-"`
	CompetitionID CompetitionID `json:"competitionId"`
}

type RaffleWinner struct {
	ID                   RaffleWinnerID `json:"id"`
	Ownership            OwnershipData  `json:"-"`
	RaffleID             RaffleID       `json:"raffleId"`
	CompetitorID         CompetitorID   `json:"competitorId"`
	CompetitorName       string         `json:"competitorName"`
	CompetitorScrubbedAt time.Time      `json:"competitorScrubbedAt,omitzero"`
	Timestamp            time.Time      `json:"timestamp"`
}

type Result struct {
	Timestamp    time.Time    `json:"timestamp"`
	CompetitorID CompetitorID `json:"competitorId"`
	Score        string       `json:"score"`
	Placement    int          `json:"placement"`
	Finalist     bool         `json:"finalist"`
	RankOrder    int          `json:"rankOrder"`
}

type ScoreboardEntry struct {
	CompetitorID        CompetitorID `json:"competitorId"`
	CategoryID          CategoryID   `json:"categoryId"`
	Name                string       `json:"name"`
	WithdrawnFromFinals bool         `json:"withdrawnFromFinals"`
	Disqualified        bool         `json:"disqualified"`
	ScrubbedAt          time.Time    `json:"scrubbedAt,omitzero"`
	Result              *Result      `json:"result,omitzero"`
}

type Tick struct {
	ID            TickID        `json:"id"`
	Ownership     OwnershipData `json:"-"`
	Timestamp     time.Time     `json:"timestamp"`
	CompetitionID CompetitionID `json:"-"`
	Revision      int           `json:"revision"`
	ProblemID     ProblemID     `json:"problemId"`
	Zone1         bool          `json:"zone1"`
	AttemptsZone1 int           `json:"attemptsZone1"`
	Zone2         bool          `json:"zone2"`
	AttemptsZone2 int           `json:"attemptsZone2"`
	Top           bool          `json:"top"`
	AttemptsTop   int           `json:"attemptsTop"`
}

type IdentityProfile struct {
	Email      string      `json:"email,omitzero"`
	ID         IdentityID  `json:"id"`
	Username   string      `json:"username"`
	Admin      bool        `json:"admin"`
	Organizers []Organizer `json:"organizers"`
}

type Identity struct {
	ID        IdentityID `json:"id"`
	Email     string     `json:"email,omitzero"`
	CreatedAt time.Time  `json:"createdAt"`
}

type ServiceStatus struct {
	Name      string    `json:"name"`
	Healthy   bool      `json:"healthy"`
	CheckedAt time.Time `json:"checkedAt"`
}

type ScoreEngineDescriptor struct {
	InstanceID    ScoreEngineInstanceID `json:"instanceId"`
	CompetitionID CompetitionID         `json:"competitionId"`
}

type CompetitorEnteredEvent struct {
	CompetitorID CompetitorID `json:"competitorId"`
	CategoryID   CategoryID   `json:"categoryId"`
}

type CompetitorAccessUpdatedEvent struct {
	CompetitorID CompetitorID `json:"competitorId"`
	Granted      bool         `json:"granted"`
}

type CompetitorSwitchedCategoryEvent struct {
	CompetitorID CompetitorID `json:"competitorId"`
	CategoryID   CategoryID   `json:"categoryId"`
}

type CompetitorWithdrewFromFinalsEvent struct {
	CompetitorID CompetitorID `json:"competitorId"`
}

type CompetitorReenteredFinalsEvent struct {
	CompetitorID CompetitorID `json:"competitorId"`
}

type CompetitorDisqualifiedEvent struct {
	CompetitorID CompetitorID `json:"competitorId"`
}

type CompetitorRequalifiedEvent struct {
	CompetitorID CompetitorID `json:"competitorId"`
}

type AscentRegisteredEvent struct {
	TickID        TickID       `json:"tickId"`
	Timestamp     time.Time    `json:"timestamp"`
	CompetitorID  CompetitorID `json:"competitorId"`
	ProblemID     ProblemID    `json:"problemId"`
	Revision      int          `json:"revision"`
	Zone1         bool         `json:"zone1"`
	AttemptsZone1 int          `json:"attemptsZone1"`
	Zone2         bool         `json:"zone2"`
	AttemptsZone2 int          `json:"attemptsZone2"`
	Top           bool         `json:"top"`
	AttemptsTop   int          `json:"attemptsTop"`
}

type AscentDeregisteredEvent struct {
	TickID       TickID       `json:"tickId"`
	CompetitorID CompetitorID `json:"competitorId"`
	ProblemID    ProblemID    `json:"problemId"`
}

type ProblemAddedEvent struct {
	ProblemID          ProblemID `json:"problemId"`
	Label              string    `json:"label"`
	HoldColorPrimary   string    `json:"holdColorPrimary"`
	HoldColorSecondary string    `json:"holdColorSecondary,omitzero"`
	Description        string    `json:"description,omitzero"`
	Zone1Enabled       bool      `json:"zone1Enabled"`
	Zone2Enabled       bool      `json:"zone2Enabled"`

	ProblemValue `tstype:",extends"`
}

type ProblemUpdatedEvent ProblemAddedEvent

type ProblemDeletedEvent struct {
	ProblemID ProblemID `json:"problemId"`
}

type RulesUpdatedEvent struct {
	CompetitionID      CompetitionID `json:"competitionId"`
	QualifyingProblems int           `json:"qualifyingProblems"`
	Finalists          int           `json:"finalists"`
	UsePoints          bool          `json:"usePoints"`
	PooledPoints       bool          `json:"pooledPoints"`
	MaxAttempts        int           `json:"maxAttempts"`
	PointDeduction     Tenths        `json:"pointDeduction"`
}

type CompetitorPublicInfoUpdatedEvent struct {
	CompetitorID        CompetitorID `json:"competitorId"`
	CategoryID          CategoryID   `json:"categoryId"`
	Name                string       `json:"name"`
	WithdrawnFromFinals bool         `json:"withdrawnFromFinals"`
	Disqualified        bool         `json:"disqualified"`
	ScrubbedAt          time.Time    `json:"scrubbedAt,omitzero"`
}

type CompetitorResultUpdatedEvent struct {
	Timestamp    time.Time    `json:"timestamp"`
	CompetitorID CompetitorID `json:"competitorId"`
	Score        string       `json:"score"`
	Placement    int          `json:"placement"`
	Finalist     bool         `json:"finalist"`
	RankOrder    int          `json:"rankOrder"`
}

type PointValueUpdatedEvent struct {
	CompetitorID CompetitorID `json:"competitorId"`
	ProblemID    ProblemID    `json:"problemId"`
	Current      Tenths       `json:"current"`
	Zone1        Tenths       `json:"zone1"`
	Zone2        Tenths       `json:"zone2"`
	Top          Tenths       `json:"top"`
	FlashBonus   Tenths       `json:"flashBonus"`
}

type ScoreEngineStartedEvent struct {
	InstanceID ScoreEngineInstanceID `json:"instanceId"`
}

type ScoreEngineStoppedEvent struct {
	InstanceID ScoreEngineInstanceID `json:"instanceId"`
}

type RaffleWinnerDrawnEvent struct {
	RaffleID     RaffleID     `json:"raffleId"`
	CompetitorID CompetitorID `json:"competitorId"`
	Timestamp    time.Time    `json:"timestamp"`
}
