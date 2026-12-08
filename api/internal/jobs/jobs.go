package jobs

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"pracujta/internal/jobs/internal/adapter/in/rest"
	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/app/usecase"
	"pracujta/internal/platform/uuid"
)

// Handlers are the module's endpoints. cmd/server registers each one under
// its method and path.
type Handlers struct {
	CreateJobPosting http.HandlerFunc
}

func NewHandlers(pool *pgxpool.Pool, uuids *uuid.Generator) Handlers {
	repo := postgres.NewJobPostingRepo(pool)
	create := usecase.NewCreateJobPosting(repo, uuids)
	h := rest.NewHandler(create)

	return Handlers{
		CreateJobPosting: h.CreateJobPosting,
	}
}
