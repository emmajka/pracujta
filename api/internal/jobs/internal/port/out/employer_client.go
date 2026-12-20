package out

import (
	"context"

	"pracujta/internal/jobs/internal/domain"
)

type EmployerClient interface {
	// GetByPublicID returns domain.ErrEmployerNotFound when no employer has the
	// public ID.
	GetByPublicID(ctx context.Context, publicID domain.EmployerPublicID) (domain.Employer, error)
	// GetByID returns domain.ErrEmployerNotFound when no employer has the ID.
	GetByID(ctx context.Context, id domain.EmployerID) (domain.Employer, error)
}
