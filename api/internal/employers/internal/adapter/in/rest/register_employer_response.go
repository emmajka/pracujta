package rest

import "pracujta/internal/employers/internal/domain"

type registerEmployerResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func newRegisterEmployerResponse(employer *domain.Employer) registerEmployerResponse {
	return registerEmployerResponse{ID: string(employer.PublicID), Name: employer.Name}
}
