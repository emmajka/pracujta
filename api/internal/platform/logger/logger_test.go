package logger_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/platform/logger"
)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		format       string
		expectedJSON bool
	}{
		{name: "json format", format: "json", expectedJSON: true},
		{name: "format is case insensitive", format: "JSON", expectedJSON: true},
		{name: "text format", format: "text", expectedJSON: false},
		{name: "text format in mixed case", format: "Text", expectedJSON: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			var out bytes.Buffer

			// When
			actual, err := logger.New(&out, "info", tt.format)
			require.NoError(t, err)
			actual.Info("hello")

			// Then
			assert.Equal(t, tt.expectedJSON, json.Valid(out.Bytes()), "format %q", tt.format)
			assert.Contains(t, out.String(), "hello")
		})
	}
}

func TestNew_FiltersRecordsBelowTheLevel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		level           string
		expectedRecords int
	}{
		{name: "debug keeps everything", level: "debug", expectedRecords: 4},
		{name: "info drops debug", level: "info", expectedRecords: 3},
		{name: "warn drops debug and info", level: "warn", expectedRecords: 2},
		{name: "error keeps only errors", level: "error", expectedRecords: 1},
		{name: "level is case insensitive", level: "WARN", expectedRecords: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			var out bytes.Buffer

			// When
			actual, err := logger.New(&out, tt.level, "json")
			require.NoError(t, err)
			actual.Debug("a")
			actual.Info("b")
			actual.Warn("c")
			actual.Error("d")

			// Then
			assert.Equal(t, tt.expectedRecords, strings.Count(out.String(), "\n"), "level %q", tt.level)
		})
	}
}

func TestNew_Rejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		level          string
		format         string
		expectedErrors int
	}{
		{name: "unknown level", level: "loud", format: "json", expectedErrors: 1},
		{name: "empty level", level: "", format: "json", expectedErrors: 1},
		{name: "unknown format", level: "info", format: "yaml", expectedErrors: 1},
		{name: "empty format", level: "info", format: "", expectedErrors: 1},
		{name: "unknown level and format are both reported", level: "loud", format: "yaml", expectedErrors: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, err := logger.New(&bytes.Buffer{}, tt.level, tt.format)

			// Then
			var joined interface{ Unwrap() []error }
			require.ErrorAs(t, err, &joined)
			assert.Len(t, joined.Unwrap(), tt.expectedErrors)
			assert.Nil(t, actual)
		})
	}
}
