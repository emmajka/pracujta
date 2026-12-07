// Package in holds the inbound ports: what the jobs use cases offer.
package in

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

// CreateJobPostingCommand is the raw input for creating a job posting.
// Values are unchecked strings: the domain validates them.
type CreateJobPostingCommand struct {
	Title          string
	EmployerName   string
	WorkplaceType  string
	Locations      []CreateJobPostingLocation
	Seniority      string
	EmploymentType []string
	Pay            []CreateJobPostingPay
	Language       string
	Tags           []string
}

// CreateJobPostingLocation is one place where the job is done.
type CreateJobPostingLocation struct {
	Country string
	City    string
}

// CreateJobPostingPay is one pay range. Min and Max are decimal strings.
type CreateJobPostingPay struct {
	ContractType string
	Min          string
	Max          string
	Currency     string
	Period       string
}

// CreateJobPostingUseCase creates a new job posting as a draft.
type CreateJobPostingUseCase interface {
	Create(ctx context.Context, cmd CreateJobPostingCommand) (domain.JobPosting, error)
}
