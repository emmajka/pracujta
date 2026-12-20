package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"pracujta/internal/employers/internal/domain"
	"pracujta/internal/employers/internal/port/in"
	"pracujta/internal/employers/internal/port/out"
)

var _ in.RegisterEmployerUseCase = (*RegisterEmployer)(nil)

const maxPublicIDAttempts = 5

type RegisterEmployer struct {
	employerRepo out.EmployerRepo
	uuidGen      out.UUIDGenerator
	publicIDGen  out.PublicIDGenerator
}

func NewRegisterEmployer(
	employerRepo out.EmployerRepo,
	uuidGen out.UUIDGenerator,
	publicIDGen out.PublicIDGenerator,
) *RegisterEmployer {
	return &RegisterEmployer{
		employerRepo: employerRepo,
		uuidGen:      uuidGen,
		publicIDGen:  publicIDGen,
	}
}

func (u *RegisterEmployer) Register(ctx context.Context, cmd in.RegisterEmployerCommand) (*domain.Employer, error) {
	for attempt := 1; ; attempt++ {
		employer, err := u.newEmployer(cmd)
		if err != nil {
			return nil, err
		}

		err = u.employerRepo.Create(ctx, employer)
		if errors.Is(err, out.ErrPublicIDTaken) && attempt < maxPublicIDAttempts {
			slog.WarnContext(ctx, "public id taken", "attempt", attempt)

			continue
		}
		if err != nil {
			return nil, fmt.Errorf("create employer: %w", err)
		}

		return employer, nil
	}
}

// newEmployer makes an employer with fresh IDs, so a retry never reuses an ID.
func (u *RegisterEmployer) newEmployer(cmd in.RegisterEmployerCommand) (*domain.Employer, error) {
	id, err := u.uuidGen.NewUUID()
	if err != nil {
		return nil, fmt.Errorf("generate employer uuid: %w", err)
	}

	publicID := domain.EmployerPublicID(u.publicIDGen.NewPublicID())

	employer, err := domain.NewEmployer(domain.EmployerID(id), publicID, cmd.Name)
	if err != nil {
		return nil, fmt.Errorf("new employer: %w", err)
	}

	return employer, nil
}
