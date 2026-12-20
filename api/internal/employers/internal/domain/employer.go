package domain

import "pracujta/internal/shared/validation"

const maxNameRunes = 200

// EmployerID is the internal UUID. It never leaves the backend.
type EmployerID string

type EmployerPublicID string

type Employer struct {
	ID       EmployerID
	PublicID EmployerPublicID
	Name     string
}

// NewEmployer returns a *validation.Error when the name breaks a rule.
func NewEmployer(id EmployerID, publicID EmployerPublicID, name string) (*Employer, error) {
	checked, problems := validation.OptionalText("name", &name, maxNameRunes, false)
	if len(problems) == 0 && checked == "" {
		problems = []validation.FieldError{{Field: "name", Code: validation.CodeRequired}}
	}
	// An invisible character can make two different names look the same.
	if len(problems) == 0 && validation.HasFormatCharacter(checked) {
		problems = []validation.FieldError{{Field: "name", Code: validation.CodeInvalidCharacters}}
	}
	if len(problems) > 0 {
		return nil, &validation.Error{Fields: problems}
	}

	return &Employer{ID: id, PublicID: publicID, Name: checked}, nil
}
