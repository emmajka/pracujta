package rest

import (
	"pracujta/internal/jobs/internal/port/in"
)

// maxBodyBytes limits the request body to 1 MiB.
const maxBodyBytes = 1 << 20

type Handler struct {
	createJobPostingUseCase in.CreateJobPostingUseCase
	getJobPostingUseCase    in.GetJobPostingUseCase
}

func NewHandler(
	createJobPostingUseCase in.CreateJobPostingUseCase,
	getJobPostingUseCase in.GetJobPostingUseCase,
) *Handler {
	return &Handler{
		createJobPostingUseCase: createJobPostingUseCase,
		getJobPostingUseCase:    getJobPostingUseCase,
	}
}
