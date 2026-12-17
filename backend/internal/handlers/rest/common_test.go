package rest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseCompetitionID(t *testing.T) {
	id := uuid.New()
	parsed, err := parseCompetitionID(id.String())
	require.NoError(t, err)
	assert.Equal(t, id, parsed)

	for _, invalid := range []string{"", "1", "1337", "not-a-uuid"} {
		t.Run(invalid, func(t *testing.T) {
			_, err := parseCompetitionID(invalid)
			require.Error(t, err)
		})
	}
}

func TestReadJSONRejectsOversizedPayload(t *testing.T) {
	body := `{"value":"` + strings.Repeat("a", maxJSONBodySize) + `"}`
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	var payload struct {
		Value string `json:"value"`
	}

	assert.False(t, readJSON(response, request, &payload))
	assert.Equal(t, http.StatusRequestEntityTooLarge, response.Code)
}
