package domain_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain"
)

func TestTransitionOf(t *testing.T) {
	t.Parallel()

	statuses := []domain.Status{"draft", "pending_review", "approved", "published", ""}

	tests := []struct {
		name         string
		move         domain.Move
		expectedFrom []domain.Status
		expectedTo   domain.Status
		expectedKind domain.LogKind
	}{
		{
			name:         "submit leaves a draft for pending review",
			move:         domain.MoveSubmit,
			expectedFrom: []domain.Status{"draft"},
			expectedTo:   "pending_review",
			expectedKind: "submitted",
		},
		{
			name:         "approve leaves pending review for approved",
			move:         domain.MoveApprove,
			expectedFrom: []domain.Status{"pending_review"},
			expectedTo:   "approved",
			expectedKind: "approved",
		},
		{
			name:         "reject leaves pending review for draft",
			move:         domain.MoveReject,
			expectedFrom: []domain.Status{"pending_review"},
			expectedTo:   "draft",
			expectedKind: "rejected",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := domain.TransitionOf(tt.move)

			// Then
			assert.Equal(t, tt.expectedTo, actual.To)
			assert.Equal(t, tt.expectedKind, actual.Kind)
			for _, status := range statuses {
				assert.Equal(
					t,
					slices.Contains(tt.expectedFrom, status),
					actual.Allows(status),
					"Allows(%q)",
					status,
				)
			}
		})
	}
}

func TestTransitionOf_PanicsForUnknownMove(t *testing.T) {
	t.Parallel()

	// When, Then
	assert.Panics(t, func() { domain.TransitionOf("withdraw") })
}
