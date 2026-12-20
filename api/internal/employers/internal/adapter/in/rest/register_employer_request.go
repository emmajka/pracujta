package rest

import "pracujta/internal/employers/internal/port/in"

type registerEmployerRequest struct {
	Name string `json:"name"`
}

func (req registerEmployerRequest) command() in.RegisterEmployerCommand {
	return in.RegisterEmployerCommand{Name: req.Name}
}
