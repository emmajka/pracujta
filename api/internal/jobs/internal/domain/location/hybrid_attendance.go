package location

import "pracujta/internal/jobs/internal/domain/validation"

// Five office days a week is office work, not hybrid work.
const (
	maxHybridDaysPerWeek  = 4
	maxHybridDaysPerMonth = 16
)

// HybridPeriod is the span that the days of HybridAttendance are counted in.
type HybridPeriod string

const (
	HybridPeriodWeek  HybridPeriod = "week"
	HybridPeriodMonth HybridPeriod = "month"
)

// HybridAttendance says how often a hybrid job needs the office. The zero
// value is "to be agreed". MaxDays is zero when there is one number.
type HybridAttendance struct {
	MinDays int
	MaxDays int
	Period  HybridPeriod
}

// HybridAttendanceInput with no field set means "to be agreed".
type HybridAttendanceInput struct {
	MinDays *int
	MaxDays *int
	Period  string
}

// newHybridAttendance names its errors after field, such as
// "locations[0].hybridAttendance".
func newHybridAttendance(in *HybridAttendanceInput, field string) (HybridAttendance, []validation.FieldError) {
	if in == nil || (in.MinDays == nil && in.MaxDays == nil && in.Period == "") {
		return HybridAttendance{}, nil
	}

	period := HybridPeriod(in.Period)
	// limit stays 0 without a known period, so only the lower bound applies.
	limit := 0
	switch period {
	case HybridPeriodWeek:
		limit = maxHybridDaysPerWeek
	case HybridPeriodMonth:
		limit = maxHybridDaysPerMonth
	}

	var problems []validation.FieldError
	switch {
	case in.MinDays == nil:
		problems = append(problems, validation.FieldError{Field: field + ".minDays", Code: validation.CodeRequired})
	case *in.MinDays < 1 || (limit > 0 && *in.MinDays > limit):
		problems = append(problems, validation.FieldError{Field: field + ".minDays", Code: validation.CodeOutOfRange})
	}
	// The maximum is checked against the minimum, so it waits for one.
	if in.MinDays != nil && in.MaxDays != nil &&
		(*in.MaxDays <= *in.MinDays || (limit > 0 && *in.MaxDays > limit)) {
		problems = append(problems, validation.FieldError{Field: field + ".maxDays", Code: validation.CodeOutOfRange})
	}
	switch {
	case period == "":
		problems = append(problems, validation.FieldError{Field: field + ".period", Code: validation.CodeRequired})
	case limit == 0:
		problems = append(problems, validation.FieldError{Field: field + ".period", Code: validation.CodeUnknownValue})
	}
	if len(problems) > 0 {
		return HybridAttendance{}, problems
	}

	attendance := HybridAttendance{MinDays: *in.MinDays, Period: period}
	if in.MaxDays != nil {
		attendance.MaxDays = *in.MaxDays
	}

	return attendance, nil
}
