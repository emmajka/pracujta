package in

import (
	"context"

	"pracujta/internal/employers/internal/domain"
)

// GetEmployerByIDUseCase returns the employer with the internal ID, or
// domain.ErrEmployerNotFound.
type GetEmployerByIDUseCase interface {
	Get(ctx context.Context, id domain.EmployerID) (*domain.Employer, error)
}
