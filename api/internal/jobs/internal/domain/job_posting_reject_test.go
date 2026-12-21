package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/shared/validation"
)

func TestJobPosting_Reject(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		reason         string
		expectedReason string
	}{
		{
			name:           "a plain reason",
			reason:         "The description is a placeholder.",
			expectedReason: "The description is a placeholder.",
		},
		{
			name:           "a reason with surrounding spaces",
			reason:         "  Too vague.\n",
			expectedReason: "Too vague.",
		},
		{
			name:           "a reason with a line break",
			reason:         "Pay is missing.\nAdd a range.",
			expectedReason: "Pay is missing.\nAdd a range.",
		},
		{
			name:           "1000 runes",
			reason:         strings.Repeat("ą", 1000),
			expectedReason: strings.Repeat("ą", 1000),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			posting := &domain.JobPosting{Status: domain.StatusPendingReview, Rev: 4}

			// When
			actual, err := posting.Reject(4, tt.reason)

			// Then
			require.NoError(t, err)
			assert.Equal(t, tt.expectedReason, actual)
		})
	}
}

func TestJobPosting_Reject_RejectsReason(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		reason       string
		expectedCode string
	}{
		{name: "empty", reason: "", expectedCode: "required"},
		{name: "a zero-width space only", reason: string(rune(0x200b)), expectedCode: "required"},
		{name: "1001 runes", reason: strings.Repeat("ą", 1001), expectedCode: "too_long"},
		{name: "a direction control", reason: "Bad " + string(rune(0x202e)) + " text", expectedCode: "invalid_characters"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			posting := &domain.JobPosting{Status: domain.StatusPendingReview, Rev: 1}
			expected := []validation.FieldError{{Field: "reason", Code: tt.expectedCode}}

			// When
			_, err := posting.Reject(1, tt.reason)

			// Then
			var invalid *validation.Error
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, expected, invalid.Fields)
		})
	}
}

func TestJobPosting_Reject_RejectsRevAndReason(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		rev      int
		reason   string
		expected []validation.FieldError
	}{
		{
			name:     "a missing rev",
			rev:      0,
			reason:   "Too vague.",
			expected: []validation.FieldError{{Field: "rev", Code: "required"}},
		},
		{
			name:   "a missing rev and reason",
			rev:    0,
			reason: "",
			expected: []validation.FieldError{
				{Field: "rev", Code: "required"},
				{Field: "reason", Code: "required"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			posting := &domain.JobPosting{Status: domain.StatusPendingReview, Rev: 1}

			// When
			_, err := posting.Reject(tt.rev, tt.reason)

			// Then
			var invalid *validation.Error
			require.ErrorAs(t, err, &invalid)
			assert.ElementsMatch(t, tt.expected, invalid.Fields)
		})
	}
}

func TestJobPosting_Reject_RejectsStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status domain.Status
	}{
		{name: "draft", status: "draft"},
		{name: "approved", status: "approved"},
		{name: "published", status: "published"},
		{name: "no status", status: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			posting := &domain.JobPosting{Status: tt.status, Rev: 3}

			// When
			_, err := posting.Reject(3, "Too vague.")

			// Then
			require.ErrorIs(t, err, domain.ErrInvalidTransition)
		})
	}
}

func TestJobPosting_Reject_RejectsStaleRev(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		storedRev int
		rev       int
	}{
		{name: "an older revision", storedRev: 2, rev: 1},
		{name: "a newer revision", storedRev: 1, rev: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			posting := &domain.JobPosting{Status: domain.StatusPendingReview, Rev: tt.storedRev}

			// When
			_, err := posting.Reject(tt.rev, "Too vague.")

			// Then
			require.ErrorIs(t, err, domain.ErrStaleRevision)
		})
	}
}

func TestJobPosting_Reject_ChecksInputBeforeStatus(t *testing.T) {
	t.Parallel()

	// Given
	posting := &domain.JobPosting{Status: domain.StatusDraft, Rev: 1}
	expected := []validation.FieldError{{Field: "reason", Code: "required"}}

	// When
	_, err := posting.Reject(1, "")

	// Then
	var invalid *validation.Error
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, expected, invalid.Fields)
}

func TestJobPosting_Reject_ChecksStatusBeforeRevision(t *testing.T) {
	t.Parallel()

	// Given
	posting := &domain.JobPosting{Status: domain.StatusDraft, Rev: 2}

	// When
	_, err := posting.Reject(1, "Too vague.")

	// Then
	require.ErrorIs(t, err, domain.ErrInvalidTransition)
}

func TestJobPosting_Reject_DoesNotChangeThePosting(t *testing.T) {
	t.Parallel()

	// Given
	posting := &domain.JobPosting{Status: domain.StatusPendingReview, Rev: 3}

	// When
	_, err := posting.Reject(3, "Too vague.")

	// Then
	require.NoError(t, err)
	assert.Equal(t, domain.Status("pending_review"), posting.Status)
	assert.Equal(t, 3, posting.Rev)
}
