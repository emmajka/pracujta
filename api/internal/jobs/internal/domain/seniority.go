package domain

import (
	"slices"

	"pracujta/internal/jobs/internal/domain/validation"
)

type Seniority string

const (
	SeniorityIntern  Seniority = "intern"
	SeniorityJunior  Seniority = "junior"
	SeniorityMid     Seniority = "mid"
	SenioritySenior  Seniority = "senior"
	SeniorityLead    Seniority = "lead"
	SeniorityManager Seniority = "manager"
)

func seniorities() []Seniority {
	return []Seniority{
		SeniorityIntern, SeniorityJunior, SeniorityMid,
		SenioritySenior, SeniorityLead, SeniorityManager,
	}
}

func (s Seniority) isSupported() bool {
	return slices.Contains(seniorities(), s)
}

// newSeniority treats nil as absent. A pointer to "" is an unknown value.
func newSeniority(s *string) (Seniority, []validation.FieldError) {
	if s == nil {
		return "", nil
	}

	seniority := Seniority(*s)
	if !seniority.isSupported() {
		return "", []validation.FieldError{{Field: "seniority", Code: validation.CodeUnknownValue}}
	}

	return seniority, nil
}
