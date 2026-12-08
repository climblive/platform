package domain

import "time"

const (
	MaxOrganizerNameLength             = 32
	MaxCompetitionNameLength           = 64
	MaxCompetitionLocationLength       = 1024
	MaxCategoryNameLength              = 45
	MaxCategoryDescriptionLength       = 255
	MaxCompetitorNameLength            = 64
	MaxCompetitorsPerCompetition       = 500
	MaxProblemDescriptionLength        = 1024
	MaxUsernameLength                  = 64
	MaxTextBytes                       = 65_535
	MinNameRetentionTime               = 14 * 24 * time.Hour
	MaxNameRetentionTime               = 90 * 24 * time.Hour
	MinTimestampUnix             int64 = 1
	MaxTimestampUnix             int64 = 2_147_483_647
)
