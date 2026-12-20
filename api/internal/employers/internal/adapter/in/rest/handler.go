package rest

import "pracujta/internal/employers/internal/port/in"

// maxBodyBytes limits the request body to 1 MiB.
const maxBodyBytes = 1 << 20

type Handler struct {
	registerEmployerUseCase in.RegisterEmployerUseCase
}

func NewHandler(registerEmployerUseCase in.RegisterEmployerUseCase) *Handler {
	return &Handler{registerEmployerUseCase: registerEmployerUseCase}
}
