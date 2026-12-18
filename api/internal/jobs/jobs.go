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
	GetJobPosting    http.HandlerFunc
}

func NewHandlers(db *pg.DB, uuidGen out.UUIDGenerator, publicIDGen out.PublicIDGenerator) Handlers {
	jobPostingRepo := postgres.NewJobPostingRepo(db)
	jobPostingLocationRepo := postgres.NewJobPostingLocationRepo(db)
	jobPostingContractOptionRepo := postgres.NewJobPostingContractOptionRepo(db)
	jobPostingSkillRepo := postgres.NewJobPostingSkillRepo(db)
	locationRepo := postgres.NewLocationRepo(db)
	skillRepo := postgres.NewSkillRepo(db)
	jobPostingCategoryRepo := postgres.NewJobPostingCategoryRepo(db)
	categoryRepo := postgres.NewCategoryRepo(db)
	createJobPosting := usecase.NewCreateJobPosting(
		db,
		jobPostingRepo,
		jobPostingLocationRepo,
		jobPostingContractOptionRepo,
		jobPostingSkillRepo,
		jobPostingCategoryRepo,
		locationRepo,
		skillRepo,
		categoryRepo,
		uuidGen,
		publicIDGen,
	)
	getJobPosting := usecase.NewGetJobPosting(
		db,
		jobPostingRepo,
		jobPostingLocationRepo,
		jobPostingContractOptionRepo,
		jobPostingSkillRepo,
		jobPostingCategoryRepo,
	)
	handler := rest.NewHandler(createJobPosting, getJobPosting)

	return Handlers{
		CreateJobPosting: handler.CreateJobPosting,
		GetJobPosting:    handler.GetJobPosting,
	}
}
