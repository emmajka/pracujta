package domain

// Five office days a week is office work, not hybrid work.
const (
	maxHybridDaysPerWeek  = 4
	maxHybridDaysPerMonth = 16
)

type HybridAttendanceKind string

const (
	// HybridAttendanceSchedule is a set number of office days per period.
	HybridAttendanceSchedule HybridAttendanceKind = "schedule"
	// HybridAttendanceAgreed is "to be agreed": no number is given.
	HybridAttendanceAgreed HybridAttendanceKind = "agreed"
)

// HybridPeriod is the span that HybridAttendance.Days is counted in.
type HybridPeriod string

const (
	HybridPeriodWeek  HybridPeriod = "week"
	HybridPeriodMonth HybridPeriod = "month"
)

// HybridAttendance says how often a hybrid job needs the office: Days per
// Period, or "to be agreed". Days and Period are zero when it is agreed.
type HybridAttendance struct {
	Kind   HybridAttendanceKind
	Days   int
	Period HybridPeriod
}

type HybridAttendanceInput struct {
	Type   string
	Days   *int
	Period string
}

func newHybridAttendance(in *HybridAttendanceInput) (HybridAttendance, []FieldError) {
	if in == nil {
		return HybridAttendance{}, nil
	}

	switch HybridAttendanceKind(in.Type) {
	case "":
		return HybridAttendance{}, []FieldError{{Field: "hybridAttendance.type", Code: CodeRequired}}
	case HybridAttendanceAgreed:
		return newAgreedAttendance(in)
	case HybridAttendanceSchedule:
		return newScheduledAttendance(in)
	default:
		return HybridAttendance{}, []FieldError{{Field: "hybridAttendance.type", Code: CodeUnknownValue}}
	}
}

func newAgreedAttendance(in *HybridAttendanceInput) (HybridAttendance, []FieldError) {
	var problems []FieldError
	if in.Days != nil {
		// "To be agreed" has no number of days, so sending one contradicts it.
		problems = append(problems, FieldError{Field: "hybridAttendance.days", Code: CodeNotAllowed})
	}
	if in.Period != "" {
		// "To be agreed" has no period, so sending one contradicts it.
		problems = append(problems, FieldError{Field: "hybridAttendance.period", Code: CodeNotAllowed})
	}
	if len(problems) > 0 {
		return HybridAttendance{}, problems
	}

	return HybridAttendance{Kind: HybridAttendanceAgreed}, nil
}

func newScheduledAttendance(in *HybridAttendanceInput) (HybridAttendance, []FieldError) {
	var problems []FieldError
	period := HybridPeriod(in.Period)
	// maxDays stays 0 without a known period, so only the lower bound applies.
	maxDays := 0
	switch period {
	case HybridPeriodWeek:
		maxDays = maxHybridDaysPerWeek
	case HybridPeriodMonth:
		maxDays = maxHybridDaysPerMonth
	}

	switch {
	case in.Days == nil:
		problems = append(problems, FieldError{Field: "hybridAttendance.days", Code: CodeRequired})
	case *in.Days < 1 || (maxDays > 0 && *in.Days > maxDays):
		problems = append(problems, FieldError{Field: "hybridAttendance.days", Code: CodeOutOfRange})
	}
	switch {
	case period == "":
		problems = append(problems, FieldError{Field: "hybridAttendance.period", Code: CodeRequired})
	case maxDays == 0:
		problems = append(problems, FieldError{Field: "hybridAttendance.period", Code: CodeUnknownValue})
	}
	if len(problems) > 0 {
		return HybridAttendance{}, problems
	}

	return HybridAttendance{Kind: HybridAttendanceSchedule, Days: *in.Days, Period: period}, nil
}
