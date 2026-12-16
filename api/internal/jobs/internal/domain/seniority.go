package domain

type Seniority string

const (
	SeniorityIntern  Seniority = "intern"
	SeniorityJunior  Seniority = "junior"
	SeniorityMid     Seniority = "mid"
	SenioritySenior  Seniority = "senior"
	SeniorityLead    Seniority = "lead"
	SeniorityManager Seniority = "manager"
)

// newSeniority treats nil as absent. A pointer to "" is an unknown value.
func newSeniority(s *string) (Seniority, []FieldError) {
	if s == nil {
		return "", nil
	}

	switch seniority := Seniority(*s); seniority {
	case SeniorityIntern, SeniorityJunior, SeniorityMid,
		SenioritySenior, SeniorityLead, SeniorityManager:
		return seniority, nil
	default:
		return "", []FieldError{{Field: "seniority", Code: CodeUnknownValue}}
	}
}
