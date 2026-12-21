package rest

type rejectJobPostingRequest struct {
	Rev    int    `json:"rev"`
	Reason string `json:"reason"`
}
