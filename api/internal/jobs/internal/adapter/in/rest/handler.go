// Package rest exposes the jobs module over HTTP.
package rest

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"pracujta/internal/jobs/internal/app/port/in"
)

// Handler serves the jobs HTTP routes by calling the inbound ports.
type Handler struct {
	create in.CreateJobPostingUseCase
}

// Routes returns the HTTP routes of the jobs module.
func Routes(create in.CreateJobPostingUseCase) http.Handler {
	h := &Handler{create: create}
	r := chi.NewRouter()
	r.Post("/", h.createJobPosting)

	return r
}

type createJobPostingResponse struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

func (h *Handler) createJobPosting(w http.ResponseWriter, r *http.Request) {
	cmd, err := decodeCreateJobPosting(w, r)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)

		return
	}

	posting, err := h.create.Create(r.Context(), cmd)
	if err != nil {
		slog.Error("create job posting", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return
	}

	resp := createJobPostingResponse{
		ID:     posting.ID,
		Title:  posting.Title,
		Status: string(posting.Status),
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("write create job posting response", "error", err)
	}
}
