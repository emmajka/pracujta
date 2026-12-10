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
	"pracujta/internal/platform/errs"
)

// maxBodyBytes limits the request body to 1 MiB.
const maxBodyBytes = 1 << 20

type Handler struct {
	createJobPostingUseCase in.CreateJobPostingUseCase
}

func NewHandler(createJobPostingUseCase in.CreateJobPostingUseCase) *Handler {
	return &Handler{createJobPostingUseCase: createJobPostingUseCase}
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

	posting, err := h.createJobPostingUseCase.Create(r.Context(), req.command())
	if err != nil {
		if invalid, ok := errors.AsType[*domain.ValidationError](err); ok {
			writeValidationError(r.Context(), w, invalid)

			return
		}
		if errors.Is(err, context.Canceled) {
			return
		}
		if errors.Is(err, errs.ErrUnavailable) {
			slog.WarnContext(r.Context(), "create job posting unavailable", "error", err)
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)

			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			slog.WarnContext(r.Context(), "create job posting timed out", "error", err)
			http.Error(w, "request timed out", http.StatusGatewayTimeout)

			return
		}
		slog.ErrorContext(r.Context(), "create job posting", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)

		return
	}

	writeJSON(r.Context(), w, http.StatusCreated, createJobPostingResponse{
		ID:     string(posting.PublicID),
		Title:  posting.Title,
		Status: string(posting.Status),
	})
}

type createJobPostingRequest struct {
	Title          string            `json:"title"`
	EmployerName   string            `json:"employerName"`
	WorkplaceType  string            `json:"workplaceType"`
	Locations      []locationRequest `json:"locations"`
	Seniority      string            `json:"seniority"`
	EmploymentType []string          `json:"employmentType"`
	Pay            []payRequest      `json:"pay"`
	Language       string            `json:"language"`
	Tags           []string          `json:"tags"`
}

type locationRequest struct {
	Country string `json:"country"`
	City    string `json:"city"`
}

// payRequest takes min and max as strings, so no float rounding can occur.
type payRequest struct {
	ContractType string `json:"contractType"`
	Min          string `json:"min"`
	Max          string `json:"max"`
	Currency     string `json:"currency"`
	Period       string `json:"period"`
}

func (req createJobPostingRequest) command() in.CreateJobPostingCommand {
	cmd := in.CreateJobPostingCommand{
		Title:          req.Title,
		EmployerName:   req.EmployerName,
		WorkplaceType:  req.WorkplaceType,
		Seniority:      req.Seniority,
		EmploymentType: req.EmploymentType,
		Language:       req.Language,
		Tags:           req.Tags,
	}
	for _, l := range req.Locations {
		cmd.Locations = append(cmd.Locations, in.CreateJobPostingLocation{
			Country: l.Country,
			City:    l.City,
		})
	}
	for _, p := range req.Pay {
		cmd.Pay = append(cmd.Pay, in.CreateJobPostingPay{
			ContractType: p.ContractType,
			Min:          p.Min,
			Max:          p.Max,
			Currency:     p.Currency,
			Period:       p.Period,
		})
	}

	return cmd
}

type createJobPostingResponse struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}
