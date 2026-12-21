package httpresponse_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/httpresponse"
)

func TestTimestamp_MarshalJSON_WritesUTC(t *testing.T) {
	t.Parallel()

	// Given
	instant := time.Date(2026, 12, 21, 10, 30, 0, 0, time.FixedZone("CET", 3600))

	// When
	actual, err := json.Marshal(httpresponse.Timestamp(instant))

	// Then
	require.NoError(t, err)
	assert.JSONEq(t, `"2026-12-21T09:30:00Z"`, string(actual))
}

func TestTimestamp_MarshalJSON_DropsFractionsOfSecond(t *testing.T) {
	t.Parallel()

	// Given
	instant := time.Date(2026, 12, 21, 9, 30, 0, 987654000, time.UTC)

	// When
	actual, err := json.Marshal(httpresponse.Timestamp(instant))

	// Then
	require.NoError(t, err)
	assert.JSONEq(t, `"2026-12-21T09:30:00Z"`, string(actual))
}

func TestTimestamp_MarshalJSON_WorksAsFieldType(t *testing.T) {
	t.Parallel()

	// Given
	type body struct {
		At       httpresponse.Timestamp  `json:"at"`
		Optional *httpresponse.Timestamp `json:"optional"`
	}
	value := body{At: httpresponse.Timestamp(time.Date(2026, 12, 21, 9, 30, 0, 0, time.UTC))}

	// When
	actual, err := json.Marshal(value)

	// Then
	require.NoError(t, err)
	assert.JSONEq(t, `{"at": "2026-12-21T09:30:00Z", "optional": null}`, string(actual))
}
