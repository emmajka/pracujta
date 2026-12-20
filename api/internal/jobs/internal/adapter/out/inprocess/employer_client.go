package inprocess

import (
	"context"
	"errors"
	"fmt"

	"pracujta/internal/employers"
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/out"
)

var _ out.EmployerClient = (*EmployerClient)(nil)

type EmployerClient struct {
	bridge *employers.Bridge
}

func NewEmployerClient(bridge *employers.Bridge) *EmployerClient {
	return &EmployerClient{bridge: bridge}
}

func (c *EmployerClient) GetByPublicID(ctx context.Context, publicID domain.EmployerPublicID) (domain.Employer, error) {
	employer, err := c.bridge.GetByPublicID(ctx, string(publicID))
	if errors.Is(err, employers.ErrNotFound) {
		return domain.Employer{}, domain.ErrEmployerNotFound
	}
	if err != nil {
		return domain.Employer{}, fmt.Errorf("get employer by public id: %w", err)
	}

	return newEmployer(employer), nil
}

func (c *EmployerClient) GetByID(ctx context.Context, id domain.EmployerID) (domain.Employer, error) {
	employer, err := c.bridge.GetByID(ctx, string(id))
	if errors.Is(err, employers.ErrNotFound) {
		return domain.Employer{}, domain.ErrEmployerNotFound
	}
	if err != nil {
		return domain.Employer{}, fmt.Errorf("get employer by id: %w", err)
	}

	return newEmployer(employer), nil
}

func newEmployer(employer employers.Employer) domain.Employer {
	return domain.Employer{
		ID:       domain.EmployerID(employer.ID),
		PublicID: domain.EmployerPublicID(employer.PublicID),
		Name:     employer.Name,
	}
}
