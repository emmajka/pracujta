package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/shared/validation"
)

func TestJobPosting_Approve(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		rev  int
	}{
		{name: "pending at revision 1", rev: 1},
		{name: "pending at revision 7", rev: 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			posting := &domain.JobPosting{Status: domain.StatusPendingReview, Rev: tt.rev}

			// When
			err := posting.Approve(tt.rev)

			// Then
			require.NoError(t, err)
		})
	}
}

func TestJobPosting_Approve_RejectsStatus(t *testing.T) {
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
			err := posting.Approve(3)

			// Then
			require.ErrorIs(t, err, domain.ErrInvalidTransition)
		})
	}
}

func TestJobPosting_Approve_RejectsStaleRev(t *testing.T) {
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
			err := posting.Approve(tt.rev)

			// Then
			require.ErrorIs(t, err, domain.ErrStaleRevision)
		})
	}
}

func TestJobPosting_Approve_RejectsMissingRev(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status domain.Status
		rev    int
	}{
		{name: "a zero rev", status: domain.StatusPendingReview, rev: 0},
		{name: "a negative rev", status: domain.StatusPendingReview, rev: -1},
		{name: "a zero rev on a draft", status: domain.StatusDraft, rev: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Given
			posting := &domain.JobPosting{Status: tt.status, Rev: 1}
			expected := []validation.FieldError{{Field: "rev", Code: "required"}}

			// When
			err := posting.Approve(tt.rev)

			// Then
			var invalid *validation.Error
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, expected, invalid.Fields)
		})
	}
}

func TestJobPosting_Approve_ChecksStatusBeforeRevision(t *testing.T) {
	t.Parallel()

	// Given
	posting := &domain.JobPosting{Status: domain.StatusDraft, Rev: 2}

	// When
	err := posting.Approve(1)

	// Then
	require.ErrorIs(t, err, domain.ErrInvalidTransition)
}

func TestJobPosting_Approve_DoesNotChangeThePosting(t *testing.T) {
	t.Parallel()

	// Given
	posting := &domain.JobPosting{Status: domain.StatusPendingReview, Rev: 3}

	// When
	err := posting.Approve(3)

	// Then
	require.NoError(t, err)
	assert.Equal(t, domain.Status("pending_review"), posting.Status)
	assert.Equal(t, 3, posting.Rev)
}
