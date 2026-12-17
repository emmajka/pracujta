package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsWorkModel(t *testing.T) {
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
			actual := isWorkModel(tt.in)

			// Then
			assert.True(t, actual, "isWorkModel(%q)", tt.in)
		})
	}
}

func TestIsWorkModel_Rejects(t *testing.T) {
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
			actual := isWorkModel(tt.in)

			// Then
			assert.False(t, actual, "isWorkModel(%q)", tt.in)
		})
	}
}
