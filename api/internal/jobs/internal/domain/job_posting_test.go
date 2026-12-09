package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/domain"
)

func TestNewDraft(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		title         string
		expectedTitle string
	}{
		{name: "plain title", title: "Go developer", expectedTitle: "Go developer"},
		{name: "surrounding whitespace is trimmed", title: " \tGo developer\n ", expectedTitle: "Go developer"},
		{name: "inner spaces are kept", title: "Go   developer", expectedTitle: "Go   developer"},
		{name: "200 runes is the limit", title: strings.Repeat("a", 200), expectedTitle: strings.Repeat("a", 200)},
		{name: "runes are counted, not bytes", title: strings.Repeat("ł", 200), expectedTitle: strings.Repeat("ł", 200)},
		{name: "whitespace is trimmed before counting", title: " " + strings.Repeat("a", 200) + " ", expectedTitle: strings.Repeat("a", 200)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			expected := domain.JobPosting{ID: "job-1", PublicID: "abcdefghjk", Title: tt.expectedTitle, Status: "draft"}

			// When
			actual, err := domain.NewDraft("job-1", "abcdefghjk", tt.title)

			// Then
			require.NoError(t, err)
			assert.Equal(t, expected, actual)
		})
	}
}

func TestNewDraft_Rejects(t *testing.T) {
	t.Parallel()

	required := []domain.FieldError{{Field: "title", Code: "required"}}
	tooLong := []domain.FieldError{{Field: "title", Code: "too_long"}}
	tests := []struct {
		name     string
		title    string
		expected []domain.FieldError
	}{
		{name: "empty title is required", title: "", expected: required},
		{name: "spaces only is required", title: "   ", expected: required},
		{name: "tab, newline and no-break space only is required", title: "\t\n ", expected: required},
		{name: "201 runes is too long", title: strings.Repeat("a", 201), expected: tooLong},
		{name: "201 multibyte runes is too long", title: strings.Repeat("ł", 201), expected: tooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			_, err := domain.NewDraft("job-1", "abcdefghjk", tt.title)

			// Then
			var invalid *domain.ValidationError
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.expected, invalid.Fields)
		})
	}
}
