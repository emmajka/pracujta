package rest

import (
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/pay"
	"pracujta/internal/platform/httpresponse"
)

// Names and nesting match createJobPostingRequest, except employer, which
// replaces employerId. Every key is written: unset is null and a list is never
// null. The nested types are for responses only.
type getJobPostingResponse struct {
	ID              string                   `json:"id"`
	Status          string                   `json:"status"`
	Rev             int                      `json:"rev"`
	Rejection       *rejectionResponse       `json:"rejection"`
	Title           string                   `json:"title"`
	Employer        employerResponse         `json:"employer"`
	Description     *string                  `json:"description"`
	Apply           *applyResponse           `json:"apply"`
	WorkTime        *string                  `json:"workTime"`
	Seniority       *string                  `json:"seniority"`
	Locations       []locationResponse       `json:"locations"`
	ContractOptions []contractOptionResponse `json:"contractOptions"`
	Skills          []string                 `json:"skills"`
	Categories      []string                 `json:"categories"`
}

type rejectionResponse struct {
	Reason     string                 `json:"reason"`
	RejectedAt httpresponse.Timestamp `json:"rejectedAt"`
}

type employerResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type applyResponse struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type locationResponse struct {
	Code             string                    `json:"code"`
	WorkModel        string                    `json:"workModel"`
	StreetAddress    *string                   `json:"streetAddress"`
	HybridAttendance *hybridAttendanceResponse `json:"hybridAttendance"`
}

type hybridAttendanceResponse struct {
	MinDays *int   `json:"minDays"`
	MaxDays *int   `json:"maxDays"`
	Period  string `json:"period"`
}

type contractOptionResponse struct {
	Type string       `json:"type"`
	Pay  *payResponse `json:"pay"`
}

type payResponse struct {
	Min      string `json:"min"`
	Max      string `json:"max"`
	Currency string `json:"currency"`
	Period   string `json:"period"`
	Basis    string `json:"basis"`
}

func newGetJobPostingResponse(view *domain.JobPostingView) getJobPostingResponse {
	posting := view.Posting
	response := getJobPostingResponse{
		ID:              string(posting.PublicID),
		Status:          string(posting.Status),
		Rev:             posting.Rev,
		Title:           posting.Title,
		Employer:        employerResponse{ID: string(view.Employer.PublicID), Name: view.Employer.Name},
		Description:     nullIfEmpty(posting.Description),
		WorkTime:        nullIfEmpty(string(posting.WorkTime)),
		Seniority:       nullIfEmpty(string(posting.Seniority)),
		Locations:       make([]locationResponse, 0, len(posting.Locations)),
		ContractOptions: make([]contractOptionResponse, 0, len(posting.ContractOptions)),
		Skills:          make([]string, 0, len(posting.Skills)),
		Categories:      make([]string, 0, len(posting.Categories)),
	}
	if view.Rejection != nil {
		response.Rejection = &rejectionResponse{
			Reason:     view.Rejection.Reason,
			RejectedAt: httpresponse.Timestamp(view.Rejection.RejectedAt),
		}
	}
	if posting.Apply != (domain.Apply{}) {
		response.Apply = &applyResponse{Type: string(posting.Apply.Kind), Value: posting.Apply.Value}
	}
	for _, row := range posting.Locations {
		response.Locations = append(response.Locations, locationResponse{
			Code:             string(row.Code),
			WorkModel:        string(row.WorkModel),
			StreetAddress:    nullIfEmpty(row.StreetAddress),
			HybridAttendance: newHybridAttendanceResponse(row.HybridAttendance),
		})
	}
	for _, option := range posting.ContractOptions {
		response.ContractOptions = append(response.ContractOptions, contractOptionResponse{
			Type: string(option.Type),
			Pay:  newPayResponse(option.Pay),
		})
	}
	for _, code := range posting.Skills {
		response.Skills = append(response.Skills, string(code))
	}
	for _, code := range posting.Categories {
		response.Categories = append(response.Categories, string(code))
	}

	return response
}

func newHybridAttendanceResponse(attendance location.HybridAttendance) *hybridAttendanceResponse {
	if attendance == (location.HybridAttendance{}) {
		return nil
	}
	response := &hybridAttendanceResponse{MinDays: &attendance.MinDays, Period: string(attendance.Period)}
	if attendance.MaxDays != 0 {
		response.MaxDays = &attendance.MaxDays
	}

	return response
}

func newPayResponse(payment *pay.Pay) *payResponse {
	if payment == nil {
		return nil
	}

	return &payResponse{
		Min:      pay.FormatMinorUnits(payment.Min, payment.Currency.Decimals),
		Max:      pay.FormatMinorUnits(payment.Max, payment.Currency.Decimals),
		Currency: payment.Currency.Code,
		Period:   string(payment.Period),
		Basis:    string(payment.Basis),
	}
}

func nullIfEmpty(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}
