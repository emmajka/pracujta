package usecase

import (
	"context"
	"fmt"

	"pracujta/internal/employers/internal/domain"
	"pracujta/internal/employers/internal/port/in"
	"pracujta/internal/employers/internal/port/out"
)

var _ in.GetEmployerByIDUseCase = (*GetEmployerByID)(nil)

type GetEmployerByID struct {
	employerRepo out.EmployerRepo
}

func NewGetEmployerByID(employerRepo out.EmployerRepo) *GetEmployerByID {
	return &GetEmployerByID{employerRepo: employerRepo}
}

func (u *GetEmployerByID) Get(ctx context.Context, id domain.EmployerID) (*domain.Employer, error) {
	employer, err := u.employerRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get employer by id: %w", err)
	}

	return employer, nil
}
