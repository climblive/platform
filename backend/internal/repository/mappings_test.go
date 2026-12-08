package repository

import (
	"database/sql"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
)

func TestNullableUUID(t *testing.T) {
	id := uuid.New()
	for _, tc := range []struct {
		name string
		id   uuid.UUID
		want sql.NullString
	}{
		{name: "absent", id: uuid.Nil(), want: sql.NullString{}},
		{name: "present", id: id, want: sql.NullString{String: id.String(), Valid: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, makeNullUUID(tc.id))
			assert.Equal(t, tc.id, uuidFromNullString(tc.want))
		})
	}
}
