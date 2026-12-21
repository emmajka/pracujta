package jobs

import (
	"net/http"

	"pracujta/internal/employers"
	"pracujta/internal/jobs/internal/adapter/in/rest"
	"pracujta/internal/jobs/internal/adapter/out/inprocess"
	"pracujta/internal/jobs/internal/adapter/out/postgres"
	"pracujta/internal/jobs/internal/app/service"
	"pracujta/internal/jobs/internal/app/usecase"
	"pracujta/internal/jobs/internal/port/out"
	"pracujta/internal/platform/pg"
)

func NewEmployerClient(bridge *employers.Bridge) out.EmployerClient {
	return inprocess.NewEmployerClient(bridge)
}

// Module holds the module's endpoints. cmd/server registers each one under
// its method and path.
type Module struct {
	CreateJobPosting  http.HandlerFunc
	GetJobPosting     http.HandlerFunc
	SubmitJobPosting  http.HandlerFunc
	ApproveJobPosting http.HandlerFunc
	RejectJobPosting  http.HandlerFunc
}

func NewModule(
	db *pg.DB,
	employerClient out.EmployerClient,
	uuidGen out.UUIDGenerator,
	publicIDGen out.PublicIDGenerator,
) Module {
	jobPostingRepo := postgres.NewJobPostingRepo(db)
	jobPostingLocationRepo := postgres.NewJobPostingLocationRepo(db)
	jobPostingContractOptionRepo := postgres.NewJobPostingContractOptionRepo(db)
	jobPostingSkillRepo := postgres.NewJobPostingSkillRepo(db)
	locationRepo := postgres.NewLocationRepo(db)
	skillRepo := postgres.NewSkillRepo(db)
	jobPostingCategoryRepo := postgres.NewJobPostingCategoryRepo(db)
	categoryRepo := postgres.NewCategoryRepo(db)
	jobPostingLogRepo := postgres.NewJobPostingLogRepo(db)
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
		employerClient,
		uuidGen,
		publicIDGen,
	)
	jobPostingReader := service.NewJobPostingReader(
		jobPostingRepo,
		jobPostingLocationRepo,
		jobPostingContractOptionRepo,
		jobPostingSkillRepo,
		jobPostingCategoryRepo,
	)
	getJobPosting := usecase.NewGetJobPosting(db, jobPostingReader, jobPostingLogRepo, employerClient)
	submitJobPosting := usecase.NewSubmitJobPosting(
		db,
		jobPostingReader,
		jobPostingRepo,
		jobPostingLogRepo,
	)
	approveJobPosting := usecase.NewApproveJobPosting(db, jobPostingRepo, jobPostingLogRepo)
	rejectJobPosting := usecase.NewRejectJobPosting(db, jobPostingRepo, jobPostingLogRepo)
	handler := rest.NewHandler(createJobPosting, getJobPosting, submitJobPosting, approveJobPosting, rejectJobPosting)

	return Module{
		CreateJobPosting:  handler.CreateJobPosting,
		GetJobPosting:     handler.GetJobPosting,
		SubmitJobPosting:  handler.SubmitJobPosting,
		ApproveJobPosting: handler.ApproveJobPosting,
		RejectJobPosting:  handler.RejectJobPosting,
	}
}
