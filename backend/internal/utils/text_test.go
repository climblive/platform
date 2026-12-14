package utils_test

import (
	"testing"

	"github.com/climblive/platform/backend/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestTruncateString(t *testing.T) {
	for _, tc := range []struct {
		value string
		limit int
		want  string
	}{
		{"", 3, ""},
		{"abc", 3, "abc"},
		{"abcd", 3, "abc"},
		{"🧗åb", 2, "🧗å"},
		{"abc", 0, ""},
	} {
		t.Run(tc.value, func(t *testing.T) {
			assert.Equal(t, tc.want, utils.TruncateString(tc.value, tc.limit))
		})
	}
}
