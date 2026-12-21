package domain

import (
	"pracujta/internal/jobs/internal/domain/category"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/skill"
)

// JobPostingID is the internal UUID. It never leaves the backend.
type JobPostingID string

type JobPostingPublicID string

type Status string

const (
	// StatusDraft is a new posting. Its optional fields may still be empty.
	StatusDraft Status = "draft"
	// StatusPendingReview is a submitted posting that waits for a reviewer.
	StatusPendingReview Status = "pending_review"
	// StatusApproved is a posting that a reviewer accepted.
	StatusApproved Status = "approved"
)

// JobPosting has zero values for the fields that the employer left out.
type JobPosting struct {
	ID              JobPostingID
	PublicID        JobPostingPublicID
	Title           string
	Status          Status
	Rev             int
	EmployerID      EmployerID
	Description     string
	Apply           Apply
	WorkTime        WorkTime
	Seniority       Seniority
	Locations       []location.PostingLocation
	ContractOptions []ContractOption
	Skills          []skill.Code
	Categories      []category.Code
}
