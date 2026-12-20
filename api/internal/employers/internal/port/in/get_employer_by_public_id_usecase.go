package in

import (
	"context"

	"pracujta/internal/employers/internal/domain"
)

// GetEmployerByPublicIDUseCase returns the employer with the public ID, or
// domain.ErrEmployerNotFound.
type GetEmployerByPublicIDUseCase interface {
	Get(ctx context.Context, publicID domain.EmployerPublicID) (*domain.Employer, error)
}
