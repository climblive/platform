package validators_test

import (
	"strings"
	"testing"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/usecases/validators"
	"github.com/stretchr/testify/assert"
)

func TestCompetitionInputLimits(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*domain.Competition)
		valid  bool
	}{
		{"name at limit", func(c *domain.Competition) { c.Name = strings.Repeat("🧗", 64) }, true},
		{"name too long", func(c *domain.Competition) { c.Name = strings.Repeat("🧗", 65) }, false},
		{"location at limit", func(c *domain.Competition) { c.Location = strings.Repeat("🧗", 1024) }, true},
		{"location too long", func(c *domain.Competition) { c.Location = strings.Repeat("a", 1025) }, false},
		{"description at byte limit", func(c *domain.Competition) { c.Description = strings.Repeat("a", 65_535) }, true},
		{"description too many bytes", func(c *domain.Competition) { c.Description = strings.Repeat("🧗", 16_384) }, false},
		{"info at byte limit", func(c *domain.Competition) { c.Info = strings.Repeat("a", 65_535) }, true},
		{"info too many bytes", func(c *domain.Competition) { c.Info = strings.Repeat("🧗", 16_384) }, false},
		{"zero grace period", func(c *domain.Competition) { c.GracePeriod = 0 }, true},
		{"whole minute grace period", func(c *domain.Competition) { c.GracePeriod = time.Minute }, true},
		{"fractional minute grace period", func(c *domain.Competition) { c.GracePeriod = 30 * time.Second }, false},
		{"fractional minute retention", func(c *domain.Competition) { c.NameRetentionTime += time.Second }, false},
		{"whole minute retention", func(c *domain.Competition) { c.NameRetentionTime += time.Minute }, true},
		{"maximum retention", func(c *domain.Competition) { c.NameRetentionTime = 90 * 24 * time.Hour }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			competition := domain.Competition{Name: "Competition", Country: "SE", NameRetentionTime: 14 * 24 * time.Hour}
			tc.mutate(&competition)
			err := (validators.CompetitionValidator{}).Validate(competition)
			if tc.valid {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, domain.ErrInvalidData)
			}
		})
	}
}

func TestCategoryInputLimits(t *testing.T) {
	begin := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	lastEnd := time.Unix(domain.MaxTimestampUnix, 0).Add(-domain.MaxNameRetentionTime)
	for _, tc := range []struct {
		name   string
		mutate func(*domain.Category)
		valid  bool
	}{
		{"name at limit", func(c *domain.Category) { c.Name = strings.Repeat("🧗", 45) }, true},
		{"name too long", func(c *domain.Category) { c.Name = strings.Repeat("a", 46) }, false},
		{"description at limit", func(c *domain.Category) { c.Description = strings.Repeat("🧗", 255) }, true},
		{"description too long", func(c *domain.Category) { c.Description = strings.Repeat("a", 256) }, false},
		{"missing dates", func(c *domain.Category) { c.TimeBegin, c.TimeEnd = time.Time{}, time.Time{} }, false},
		{"equal dates", func(c *domain.Category) { c.TimeEnd = c.TimeBegin }, false},
		{"minimum timestamp", func(c *domain.Category) { c.TimeBegin = time.Unix(1, 0); c.TimeEnd = c.TimeBegin.Add(time.Hour) }, true},
		{"before minimum timestamp", func(c *domain.Category) { c.TimeBegin = time.Unix(0, 0); c.TimeEnd = c.TimeBegin.Add(time.Hour) }, false},
		{"maximum end with retention", func(c *domain.Category) { c.TimeEnd = lastEnd; c.TimeBegin = lastEnd.Add(-time.Hour) }, true},
		{"retention exceeds timestamp limit", func(c *domain.Category) {
			c.TimeEnd = lastEnd.Add(time.Nanosecond)
			c.TimeBegin = lastEnd.Add(-time.Hour)
		}, false},
		{"year 9999", func(c *domain.Category) {
			c.TimeBegin = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
			c.TimeEnd = c.TimeBegin.Add(time.Hour)
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			category := domain.Category{Name: "Category", TimeBegin: begin, TimeEnd: begin.Add(time.Hour)}
			tc.mutate(&category)
			err := (validators.CategoryValidator{}).Validate(category)
			if tc.valid {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, domain.ErrInvalidData)
			}
		})
	}
}

func TestProblemDescriptionLimits(t *testing.T) {
	for _, tc := range []struct {
		name        string
		description string
		valid       bool
	}{
		{"at limit", strings.Repeat("🧗", 1024), true},
		{"too long", strings.Repeat("🧗", 1025), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			problem := domain.Problem{Label: "A", HoldColorPrimary: "#ffffff", Description: tc.description}
			err := (validators.ProblemValidator{}).Validate(problem)
			if tc.valid {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, domain.ErrInvalidData)
			}
		})
	}
}
