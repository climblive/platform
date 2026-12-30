package domain_test

import (
	"testing"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestNormalizeEmail(t *testing.T) {
	cases := []struct{ input, expected string }{
		{"  Alice+gym@EXAMPLE.COM  ", "Alice+gym@example.com"},
		{"first.last@example.com", "first.last@example.com"},
		{"alice@example.com", "alice@example.com"},
	}
	for _, tc := range cases {
		actual, err := domain.NormalizeEmail(tc.input)
		assert.NoError(t, err)
		assert.Equal(t, tc.expected, actual)
	}
}

func TestNormalizeEmailRejectsInvalidAddresses(t *testing.T) {
	for _, input := range []string{
		"",
		"Alice <alice@example.com>",
		"missing-domain",
		"a@example.com\r\nBcc: other@example.com",
		"a@localhost",
		"å@example.com",
	} {
		_, err := domain.NormalizeEmail(input)
		assert.ErrorIs(t, err, domain.ErrInvalidData, input)
	}
}
