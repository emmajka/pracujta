package rest

import (
	"pracujta/internal/jobs/internal/port/in"
)

// maxBodyBytes limits the request body to 1 MiB.
const maxBodyBytes = 1 << 20

type Handler struct {
	createJobPostingUseCase  in.CreateJobPostingUseCase
	getJobPostingUseCase     in.GetJobPostingUseCase
	submitJobPostingUseCase  in.SubmitJobPostingUseCase
	approveJobPostingUseCase in.ApproveJobPostingUseCase
	rejectJobPostingUseCase  in.RejectJobPostingUseCase
}

func NewHandler(
	createJobPostingUseCase in.CreateJobPostingUseCase,
	getJobPostingUseCase in.GetJobPostingUseCase,
	submitJobPostingUseCase in.SubmitJobPostingUseCase,
	approveJobPostingUseCase in.ApproveJobPostingUseCase,
	rejectJobPostingUseCase in.RejectJobPostingUseCase,
) *Handler {
	return &Handler{
		createJobPostingUseCase:  createJobPostingUseCase,
		getJobPostingUseCase:     getJobPostingUseCase,
		submitJobPostingUseCase:  submitJobPostingUseCase,
		approveJobPostingUseCase: approveJobPostingUseCase,
		rejectJobPostingUseCase:  rejectJobPostingUseCase,
	}
}
