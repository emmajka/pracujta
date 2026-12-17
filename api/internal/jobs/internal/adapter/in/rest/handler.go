package rest

import (
	"pracujta/internal/jobs/internal/port/in"
)

// maxBodyBytes limits the request body to 1 MiB.
const maxBodyBytes = 1 << 20

type Handler struct {
	createJobPostingUseCase in.CreateJobPostingUseCase
}

func NewHandler(createJobPostingUseCase in.CreateJobPostingUseCase) *Handler {
	return &Handler{createJobPostingUseCase: createJobPostingUseCase}
}
