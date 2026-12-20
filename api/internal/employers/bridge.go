package employers

import (
	"context"

	"pracujta/internal/employers/internal/adapter/out/postgres"
	"pracujta/internal/employers/internal/app/usecase"
	"pracujta/internal/employers/internal/domain"
	"pracujta/internal/employers/internal/port/in"
	"pracujta/internal/platform/pg"
)

// ErrNotFound means no employer has the ID.
var ErrNotFound = domain.ErrEmployerNotFound

// Employer is what other modules see of an employer.
type Employer struct {
	// ID is the internal UUID. It never leaves the backend.
	ID       string
	PublicID string
	Name     string
}

// Bridge is how other modules call employers.
type Bridge struct {
	getEmployerByPublicIDUseCase in.GetEmployerByPublicIDUseCase
	getEmployerByIDUseCase       in.GetEmployerByIDUseCase
}

func NewBridge(db *pg.DB) *Bridge {
	employerRepo := postgres.NewEmployerRepo(db)

	return &Bridge{
		getEmployerByPublicIDUseCase: usecase.NewGetEmployerByPublicID(employerRepo),
		getEmployerByIDUseCase:       usecase.NewGetEmployerByID(employerRepo),
	}
}

func (b *Bridge) GetByPublicID(ctx context.Context, publicID string) (Employer, error) {
	employer, err := b.getEmployerByPublicIDUseCase.Get(ctx, domain.EmployerPublicID(publicID))
	if err != nil {
		return Employer{}, err
	}

	return newEmployer(employer), nil
}

// GetByID takes the internal UUID. Anything else is a database error, not
// ErrNotFound.
func (b *Bridge) GetByID(ctx context.Context, id string) (Employer, error) {
	employer, err := b.getEmployerByIDUseCase.Get(ctx, domain.EmployerID(id))
	if err != nil {
		return Employer{}, err
	}

	return newEmployer(employer), nil
}

func newEmployer(employer *domain.Employer) Employer {
	return Employer{
		ID:       string(employer.ID),
		PublicID: string(employer.PublicID),
		Name:     employer.Name,
	}
}
