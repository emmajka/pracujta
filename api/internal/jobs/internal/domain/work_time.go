package domain

// WorkTime is how many hours the position takes. It says nothing about the
// contract type.
type WorkTime string

const (
	WorkTimeFull WorkTime = "full_time" // the standard working week
	WorkTimePart WorkTime = "part_time" // fewer hours than a full week
)

// newWorkTime treats nil as absent. A pointer to "" is an unknown value.
func newWorkTime(s *string) (WorkTime, []FieldError) {
	if s == nil {
		return "", nil
	}

	switch workTime := WorkTime(*s); workTime {
	case WorkTimeFull, WorkTimePart:
		return workTime, nil
	default:
		return "", []FieldError{{Field: "workTime", Code: CodeUnknownValue}}
	}
}
