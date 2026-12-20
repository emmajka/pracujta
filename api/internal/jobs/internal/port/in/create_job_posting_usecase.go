package in

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/location"
)

// CreateJobPostingCommand holds raw, unchecked input. A nil field was not sent.
type CreateJobPostingCommand struct {
	Title            string
	EmployerPublicID string
	Description      *string
	Apply            *domain.ApplyInput
	WorkTime         *string
	Seniority        *string
	Locations        []location.Input
	ContractOptions  []domain.ContractOptionInput
	Skills           []string
	Categories       []string
}

// CreateJobPostingUseCase creates a new job posting as a draft.
type CreateJobPostingUseCase interface {
	Create(ctx context.Context, cmd CreateJobPostingCommand) (*domain.JobPosting, error)
}
