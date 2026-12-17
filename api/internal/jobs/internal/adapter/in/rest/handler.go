package rest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/port/in"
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
	Title           string                  `json:"title"`
	CompanyName     *string                 `json:"companyName"`
	Description     *string                 `json:"description"`
	Apply           *applyRequest           `json:"apply"`
	WorkTime        *string                 `json:"workTime"`
	Seniority       *string                 `json:"seniority"`
	Locations       []locationRequest       `json:"locations"`
	ContractOptions []contractOptionRequest `json:"contractOptions"`
}

type applyRequest struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type locationRequest struct {
	Code             string                   `json:"code"`
	WorkModel        string                   `json:"workModel"`
	StreetAddress    *string                  `json:"streetAddress"`
	HybridAttendance *hybridAttendanceRequest `json:"hybridAttendance"`
}

type hybridAttendanceRequest struct {
	MinDays *int   `json:"minDays"`
	MaxDays *int   `json:"maxDays"`
	Period  string `json:"period"`
}

type contractOptionRequest struct {
	Type string      `json:"type"`
	Pay  *payRequest `json:"pay"`
}

type payRequest struct {
	Min      string `json:"min"`
	Max      string `json:"max"`
	Currency string `json:"currency"`
	Period   string `json:"period"`
	Basis    string `json:"basis"`
}

func (req createJobPostingRequest) command() in.CreateJobPostingCommand {
	cmd := in.CreateJobPostingCommand{
		Title:       req.Title,
		CompanyName: req.CompanyName,
		Description: req.Description,
		WorkTime:    req.WorkTime,
		Seniority:   req.Seniority,
	}
	if req.Apply != nil {
		cmd.Apply = &domain.ApplyInput{Type: req.Apply.Type, Value: req.Apply.Value}
	}
	for _, location := range req.Locations {
		cmd.Locations = append(cmd.Locations, location.input())
	}
	for _, option := range req.ContractOptions {
		cmd.ContractOptions = append(cmd.ContractOptions, option.input())
	}

	return cmd
}

func (req locationRequest) input() domain.LocationInput {
	input := domain.LocationInput{
		Code:          req.Code,
		WorkModel:     req.WorkModel,
		StreetAddress: req.StreetAddress,
	}
	if attendance := req.HybridAttendance; attendance != nil {
		input.HybridAttendance = &domain.HybridAttendanceInput{
			MinDays: attendance.MinDays,
			MaxDays: attendance.MaxDays,
			Period:  attendance.Period,
		}
	}

	return input
}

func (req contractOptionRequest) input() domain.ContractOptionInput {
	input := domain.ContractOptionInput{Type: req.Type}
	if pay := req.Pay; pay != nil {
		input.Pay = &domain.PayInput{
			Min:      pay.Min,
			Max:      pay.Max,
			Currency: pay.Currency,
			Period:   pay.Period,
			Basis:    pay.Basis,
		}
	}

	return input
}

type createJobPostingResponse struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}
