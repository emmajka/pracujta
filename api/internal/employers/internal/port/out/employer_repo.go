package out

import (
	"context"
	"errors"

	"pracujta/internal/employers/internal/domain"
)

// ErrPublicIDTaken means another employer has the public ID. Nothing was
// saved, so the caller may retry with a new ID.
var ErrPublicIDTaken = errors.New("public id taken")

type EmployerRepo interface {
	Create(ctx context.Context, employer *domain.Employer) error
	// GetByPublicID returns domain.ErrEmployerNotFound when no employer has the
	// public ID.
	GetByPublicID(ctx context.Context, publicID domain.EmployerPublicID) (*domain.Employer, error)
	// GetByID returns domain.ErrEmployerNotFound when no employer has the ID.
	GetByID(ctx context.Context, id domain.EmployerID) (*domain.Employer, error)
}
