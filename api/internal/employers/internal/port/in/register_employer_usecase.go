package in

import (
	"context"

	"pracujta/internal/employers/internal/domain"
)

// RegisterEmployerCommand holds raw, unchecked input.
type RegisterEmployerCommand struct {
	Name string
}

// RegisterEmployerUseCase registers a new employer.
type RegisterEmployerUseCase interface {
	Register(ctx context.Context, cmd RegisterEmployerCommand) (*domain.Employer, error)
}
