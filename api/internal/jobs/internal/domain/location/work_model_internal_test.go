package location

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWorkModel_IsSupported(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   WorkModel
	}{
		{name: "office", in: "office"},
		{name: "hybrid", in: "hybrid"},
		{name: "remote", in: "remote"},
		{name: "office access", in: "office_access"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := tt.in.isSupported()

			// Then
			assert.True(t, actual, "WorkModel(%q).isSupported()", tt.in)
		})
	}
}

func TestWorkModel_IsSupported_Rejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   WorkModel
	}{
		{name: "empty", in: ""},
		{name: "capital", in: "Office"},
		{name: "leading space", in: " office"},
		{name: "trailing space", in: "remote "},
		{name: "unknown model", in: "freelance"},
		{name: "hyphen instead of underscore", in: "office-access"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual := tt.in.isSupported()

			// Then
			assert.False(t, actual, "WorkModel(%q).isSupported()", tt.in)
		})
	}
}
