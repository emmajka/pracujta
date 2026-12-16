package jobs

import (
	"net/http"

	"pracujta/internal/jobs/internal/adapter/in/rest"
	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/app/usecase"
	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/pg"
)

// Handlers are the module's endpoints. cmd/server registers each one under
// its method and path.
type Handlers struct {
	CreateJobPosting http.HandlerFunc
}

func NewHandlers(db *pg.DB, uuidGen out.UUIDGenerator, publicIDGen out.PublicIDGenerator) Handlers {
	jobPostingRepo := postgres.NewJobPostingRepo(db)
	jobPostingLocationRepo := postgres.NewJobPostingLocationRepo(db)
	locationRepo := postgres.NewLocationRepo(db)
	createJobPosting := usecase.NewCreateJobPosting(
		db,
		jobPostingRepo,
		jobPostingLocationRepo,
		locationRepo,
		uuidGen,
		publicIDGen,
	)
	handler := rest.NewHandler(createJobPosting)

	return Handlers{
		CreateJobPosting: handler.CreateJobPosting,
	}
}
