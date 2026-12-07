package rest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"pracujta/internal/jobs/internal/app/port/in"
	"pracujta/internal/jobs/internal/domain"
)

type Handler struct {
	create in.CreateJobPostingUseCase
}

func NewHandler(create in.CreateJobPostingUseCase) *Handler {
	return &Handler{create: create}
}

type createJobPostingResponse struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

func (h *Handler) CreateJobPosting(w http.ResponseWriter, r *http.Request) {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()

	var req createJobPostingRequest
	if err := dec.Decode(&req); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)

			return
		}
		http.Error(w, "invalid request body", http.StatusBadRequest)

		return
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "invalid request body", http.StatusBadRequest)

		return
	}

	posting, err := h.create.Create(r.Context(), req.command())
	if err != nil {
		if invalid, ok := errors.AsType[*domain.ValidationError](err); ok {
			writeValidationError(r.Context(), w, invalid)

			return
		}
		if errors.Is(err, context.Canceled) {
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			slog.WarnContext(r.Context(), "create job posting timed out", "error", err)
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)

			return
		}
		slog.ErrorContext(r.Context(), "create job posting", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return
	}

	writeJSON(r.Context(), w, http.StatusCreated, createJobPostingResponse{
		ID:     posting.ID,
		Title:  posting.Title,
		Status: string(posting.Status),
	})
}
