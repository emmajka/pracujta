package domain

import "pracujta/internal/shared/validation"

const maxEmployerPublicIDRunes = 64

// EmployerID is the employer's internal UUID. It never leaves the backend.
type EmployerID string

type EmployerPublicID string

// Employer is what a posting knows of the employer that posts it. The
// employers module owns the employer itself.
type Employer struct {
	ID       EmployerID
	PublicID EmployerPublicID
	Name     string
}

// EmployerSummary is what a posting view shows of its employer. It has no ID,
// so the UUID cannot be read from the view's employer by mistake.
type EmployerSummary struct {
	PublicID EmployerPublicID
	Name     string
}

// NewEmployerPublicID returns the ID trimmed, or the problems with the field
// employerId.
func NewEmployerPublicID(raw string) (EmployerPublicID, []validation.FieldError) {
	text, problems := validation.OptionalText("employerId", &raw, maxEmployerPublicIDRunes, false)
	if len(problems) > 0 {
		return "", problems
	}
	if text == "" {
		return "", []validation.FieldError{{Field: "employerId", Code: validation.CodeRequired}}
	}

	return EmployerPublicID(text), nil
}
