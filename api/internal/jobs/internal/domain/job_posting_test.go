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
		name      string
		title     string
		wantTitle string
	}{
		{name: "plain title", title: "Go developer", wantTitle: "Go developer"},
		{name: "surrounding whitespace is trimmed", title: " \tGo developer\n ", wantTitle: "Go developer"},
		{name: "inner spaces are kept", title: "Go   developer", wantTitle: "Go   developer"},
		{name: "200 runes is the limit", title: strings.Repeat("a", 200), wantTitle: strings.Repeat("a", 200)},
		{name: "runes are counted, not bytes", title: strings.Repeat("ł", 200), wantTitle: strings.Repeat("ł", 200)},
		{name: "whitespace is trimmed before counting", title: " " + strings.Repeat("a", 200) + " ", wantTitle: strings.Repeat("a", 200)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			got, err := domain.NewDraft("job-1", "abcdefghjk", tt.title)

			// Then
			require.NoError(t, err)
			want := domain.JobPosting{ID: "job-1", PublicID: "abcdefghjk", Title: tt.wantTitle, Status: "draft"}
			assert.Equal(t, want, got)
		})
	}
}

func TestNewDraft_Rejects(t *testing.T) {
	t.Parallel()

	required := []domain.FieldError{{Field: "title", Code: "required"}}
	tooLong := []domain.FieldError{{Field: "title", Code: "too_long"}}
	tests := []struct {
		name  string
		title string
		want  []domain.FieldError
	}{
		{name: "empty title is required", title: "", want: required},
		{name: "spaces only is required", title: "   ", want: required},
		{name: "tab, newline and no-break space only is required", title: "\t\n ", want: required},
		{name: "201 runes is too long", title: strings.Repeat("a", 201), want: tooLong},
		{name: "201 multibyte runes is too long", title: strings.Repeat("ł", 201), want: tooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			_, err := domain.NewDraft("job-1", "abcdefghjk", tt.title)

			// Then
			var invalid *domain.ValidationError
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, tt.want, invalid.Fields)
		})
	}
}
