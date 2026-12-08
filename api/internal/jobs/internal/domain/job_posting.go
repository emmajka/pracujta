package domain

import (
	"strings"
	"unicode/utf8"
)

type JobPostingID string

type JobPostingPublicID string

type Status string

const StatusDraft Status = "draft"

const maxTitleRunes = 200

type JobPosting struct {
	ID       JobPostingID
	PublicID JobPostingPublicID
	Title    string
	Status   Status
}

// NewDraft trims the title and returns a *ValidationError if a rule fails.
func NewDraft(id JobPostingID, publicID JobPostingPublicID, title string) (JobPosting, error) {
	title = strings.TrimSpace(title)

	var fields []FieldError
	switch {
	case title == "":
		fields = append(fields, FieldError{Field: "title", Code: CodeRequired})
	case utf8.RuneCountInString(title) > maxTitleRunes:
		fields = append(fields, FieldError{Field: "title", Code: CodeTooLong})
	}
	if len(fields) > 0 {
		return JobPosting{}, &ValidationError{Fields: fields}
	}

	return JobPosting{ID: id, PublicID: publicID, Title: title, Status: StatusDraft}, nil
}
