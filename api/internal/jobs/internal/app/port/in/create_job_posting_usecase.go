package in

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

// CreateJobPostingCommand holds raw, unchecked input.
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

type CreateJobPostingLocation struct {
	Country string
	City    string
}

// CreateJobPostingPay carries Min and Max as decimal strings.
type CreateJobPostingPay struct {
	ContractType string
	Min          string
	Max          string
	Currency     string
	Period       string
}

// CreateJobPostingUseCase creates a new job posting as a draft.
type CreateJobPostingUseCase interface {
	Create(ctx context.Context, cmd CreateJobPostingCommand) (*domain.JobPosting, error)
}
