package rest

import (
	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/pay"
	"pracujta/internal/jobs/internal/port/in"
)

type createJobPostingRequest struct {
	Title           string                  `json:"title"`
	EmployerID      string                  `json:"employerId"`
	Description     *string                 `json:"description"`
	Apply           *applyRequest           `json:"apply"`
	WorkTime        *string                 `json:"workTime"`
	Seniority       *string                 `json:"seniority"`
	Locations       []locationRequest       `json:"locations"`
	ContractOptions []contractOptionRequest `json:"contractOptions"`
	Skills          []string                `json:"skills"`
	Categories      []string                `json:"categories"`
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
		Title:            req.Title,
		EmployerPublicID: req.EmployerID,
		Description:      req.Description,
		WorkTime:         req.WorkTime,
		Seniority:        req.Seniority,
		Skills:           req.Skills,
		Categories:       req.Categories,
	}
	if req.Apply != nil {
		cmd.Apply = &domain.ApplyInput{Type: req.Apply.Type, Value: req.Apply.Value}
	}
	for _, row := range req.Locations {
		cmd.Locations = append(cmd.Locations, row.input())
	}
	for _, option := range req.ContractOptions {
		cmd.ContractOptions = append(cmd.ContractOptions, option.input())
	}

	return cmd
}

func (req locationRequest) input() location.Input {
	input := location.Input{
		Code:          req.Code,
		WorkModel:     req.WorkModel,
		StreetAddress: req.StreetAddress,
	}
	if attendance := req.HybridAttendance; attendance != nil {
		input.HybridAttendance = &location.HybridAttendanceInput{
			MinDays: attendance.MinDays,
			MaxDays: attendance.MaxDays,
			Period:  attendance.Period,
		}
	}

	return input
}

func (req contractOptionRequest) input() domain.ContractOptionInput {
	input := domain.ContractOptionInput{Type: req.Type}
	if reqPay := req.Pay; reqPay != nil {
		input.Pay = &pay.Input{
			Min:      reqPay.Min,
			Max:      reqPay.Max,
			Currency: reqPay.Currency,
			Period:   reqPay.Period,
			Basis:    reqPay.Basis,
		}
	}

	return input
}
