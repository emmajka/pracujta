package rest

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"pracujta/internal/jobs/internal/app/port/in"
)

// maxBodyBytes limits the request body to 1 MiB.
const maxBodyBytes = 1 << 20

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

// decodeCreateJobPosting reads the body into a command. It rejects unknown
// fields, trailing data and bodies over maxBodyBytes.
func decodeCreateJobPosting(w http.ResponseWriter, r *http.Request) (in.CreateJobPostingCommand, error) {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()

	var req createJobPostingRequest
	if err := dec.Decode(&req); err != nil {
		return in.CreateJobPostingCommand{}, err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return in.CreateJobPostingCommand{}, errors.New("unexpected data after JSON body")
	}

	return req.command(), nil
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
