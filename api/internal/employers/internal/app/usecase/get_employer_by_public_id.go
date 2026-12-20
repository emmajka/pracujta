package usecase

import (
	"context"
	"fmt"

	"pracujta/internal/employers/internal/domain"
	"pracujta/internal/employers/internal/port/in"
	"pracujta/internal/employers/internal/port/out"
)

var _ in.GetEmployerByPublicIDUseCase = (*GetEmployerByPublicID)(nil)

type GetEmployerByPublicID struct {
	employerRepo out.EmployerRepo
}

func NewGetEmployerByPublicID(employerRepo out.EmployerRepo) *GetEmployerByPublicID {
	return &GetEmployerByPublicID{employerRepo: employerRepo}
}

func (u *GetEmployerByPublicID) Get(ctx context.Context, publicID domain.EmployerPublicID) (*domain.Employer, error) {
	employer, err := u.employerRepo.GetByPublicID(ctx, publicID)
	if err != nil {
		return nil, fmt.Errorf("get employer by public id: %w", err)
	}

	return employer, nil
}
