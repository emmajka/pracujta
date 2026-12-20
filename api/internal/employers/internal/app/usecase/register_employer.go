package usecase

import (
	"context"

	"pracujta/internal/employers/internal/domain"
	"pracujta/internal/employers/internal/port/in"
	"pracujta/internal/employers/internal/port/out"
)

var _ in.RegisterEmployerUseCase = (*RegisterEmployer)(nil)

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
	return nil, nil
}
