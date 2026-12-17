package domain

import (
	"slices"

	"pracujta/internal/jobs/internal/domain/validation"
)

// WorkTime is how many hours the position takes. It says nothing about the
// contract type.
type WorkTime string

const (
	WorkTimeFull WorkTime = "full_time" // the standard working week
	WorkTimePart WorkTime = "part_time" // fewer hours than a full week
)

func workTimes() []WorkTime {
	return []WorkTime{WorkTimeFull, WorkTimePart}
}

func (w WorkTime) isSupported() bool {
	return slices.Contains(workTimes(), w)
}

// newWorkTime treats nil as absent. A pointer to "" is an unknown value.
func newWorkTime(s *string) (WorkTime, []validation.FieldError) {
	if s == nil {
		return "", nil
	}

	workTime := WorkTime(*s)
	if !workTime.isSupported() {
		return "", []validation.FieldError{{Field: "workTime", Code: validation.CodeUnknownValue}}
	}

	return workTime, nil
}
