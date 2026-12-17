package location

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"pracujta/internal/jobs/internal/domain/validation"
)

func TestNewHybridAttendance(t *testing.T) {
	t.Parallel()

	week := func(minDays, maxDays int) HybridAttendance {
		return HybridAttendance{MinDays: minDays, MaxDays: maxDays, Period: "week"}
	}
	month := func(minDays, maxDays int) HybridAttendance {
		return HybridAttendance{MinDays: minDays, MaxDays: maxDays, Period: "month"}
	}
	tests := []struct {
		name     string
		in       *HybridAttendanceInput
		expected HybridAttendance
	}{
		{name: "nil is to be agreed", in: nil, expected: HybridAttendance{}},
		{name: "empty object is to be agreed", in: &HybridAttendanceInput{}, expected: HybridAttendance{}},
		{name: "1 day a week", in: &HybridAttendanceInput{MinDays: new(1), Period: "week"}, expected: week(1, 0)},
		{name: "4 days a week", in: &HybridAttendanceInput{MinDays: new(4), Period: "week"}, expected: week(4, 0)},
		{name: "1 day a month", in: &HybridAttendanceInput{MinDays: new(1), Period: "month"}, expected: month(1, 0)},
		{name: "5 days a month is above the weekly limit", in: &HybridAttendanceInput{MinDays: new(5), Period: "month"}, expected: month(5, 0)},
		{name: "16 days a month", in: &HybridAttendanceInput{MinDays: new(16), Period: "month"}, expected: month(16, 0)},
		{name: "1 to 2 days a week", in: &HybridAttendanceInput{MinDays: new(1), MaxDays: new(2), Period: "week"}, expected: week(1, 2)},
		{name: "1 to 4 days a week", in: &HybridAttendanceInput{MinDays: new(1), MaxDays: new(4), Period: "week"}, expected: week(1, 4)},
		{name: "15 to 16 days a month", in: &HybridAttendanceInput{MinDays: new(15), MaxDays: new(16), Period: "month"}, expected: month(15, 16)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := newHybridAttendance(tt.in, "locations[0].hybridAttendance")

			// Then
			assert.Empty(t, problems)
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestNewHybridAttendance_Rejects(t *testing.T) {
	t.Parallel()

	minRequired := validation.FieldError{Field: "locations[2].hybridAttendance.minDays", Code: "required"}
	minOutOfRange := validation.FieldError{Field: "locations[2].hybridAttendance.minDays", Code: "out_of_range"}
	maxOutOfRange := validation.FieldError{Field: "locations[2].hybridAttendance.maxDays", Code: "out_of_range"}
	periodRequired := validation.FieldError{Field: "locations[2].hybridAttendance.period", Code: "required"}
	periodUnknown := validation.FieldError{Field: "locations[2].hybridAttendance.period", Code: "unknown_value"}
	tests := []struct {
		name     string
		in       HybridAttendanceInput
		expected []validation.FieldError
	}{
		{name: "period without days", in: HybridAttendanceInput{Period: "week"}, expected: []validation.FieldError{minRequired}},
		{name: "days without a period", in: HybridAttendanceInput{MinDays: new(2)}, expected: []validation.FieldError{periodRequired}},
		{name: "maximum alone", in: HybridAttendanceInput{MaxDays: new(3)}, expected: []validation.FieldError{minRequired, periodRequired}},
		{name: "maximum and period without a minimum", in: HybridAttendanceInput{MaxDays: new(3), Period: "month"}, expected: []validation.FieldError{minRequired}},
		{name: "unknown period", in: HybridAttendanceInput{MinDays: new(2), Period: "year"}, expected: []validation.FieldError{periodUnknown}},
		{name: "day as a period", in: HybridAttendanceInput{MinDays: new(2), Period: "day"}, expected: []validation.FieldError{periodUnknown}},
		{name: "period in capitals", in: HybridAttendanceInput{MinDays: new(2), Period: "Week"}, expected: []validation.FieldError{periodUnknown}},
		{name: "period with a trailing space", in: HybridAttendanceInput{MinDays: new(2), Period: "month "}, expected: []validation.FieldError{periodUnknown}},
		{name: "0 days a week", in: HybridAttendanceInput{MinDays: new(0), Period: "week"}, expected: []validation.FieldError{minOutOfRange}},
		{name: "0 days a month", in: HybridAttendanceInput{MinDays: new(0), Period: "month"}, expected: []validation.FieldError{minOutOfRange}},
		{name: "negative days", in: HybridAttendanceInput{MinDays: new(-1), Period: "week"}, expected: []validation.FieldError{minOutOfRange}},
		{name: "smallest number of days", in: HybridAttendanceInput{MinDays: new(math.MinInt), Period: "month"}, expected: []validation.FieldError{minOutOfRange}},
		{name: "5 days a week", in: HybridAttendanceInput{MinDays: new(5), Period: "week"}, expected: []validation.FieldError{minOutOfRange}},
		{name: "17 days a month", in: HybridAttendanceInput{MinDays: new(17), Period: "month"}, expected: []validation.FieldError{minOutOfRange}},
		{name: "largest number of days", in: HybridAttendanceInput{MinDays: new(math.MaxInt), Period: "month"}, expected: []validation.FieldError{minOutOfRange}},
		{name: "many days with an unknown period", in: HybridAttendanceInput{MinDays: new(99), Period: "year"}, expected: []validation.FieldError{periodUnknown}},
		{name: "0 days without a period", in: HybridAttendanceInput{MinDays: new(0)}, expected: []validation.FieldError{minOutOfRange, periodRequired}},
		{name: "0 days with an unknown period", in: HybridAttendanceInput{MinDays: new(0), Period: "year"}, expected: []validation.FieldError{minOutOfRange, periodUnknown}},
		{name: "maximum equal to the minimum", in: HybridAttendanceInput{MinDays: new(2), MaxDays: new(2), Period: "week"}, expected: []validation.FieldError{maxOutOfRange}},
		{name: "maximum below the minimum", in: HybridAttendanceInput{MinDays: new(3), MaxDays: new(2), Period: "week"}, expected: []validation.FieldError{maxOutOfRange}},
		{name: "maximum of 0", in: HybridAttendanceInput{MinDays: new(1), MaxDays: new(0), Period: "week"}, expected: []validation.FieldError{maxOutOfRange}},
		{name: "negative maximum", in: HybridAttendanceInput{MinDays: new(1), MaxDays: new(-3), Period: "month"}, expected: []validation.FieldError{maxOutOfRange}},
		{name: "maximum of 5 days a week", in: HybridAttendanceInput{MinDays: new(1), MaxDays: new(5), Period: "week"}, expected: []validation.FieldError{maxOutOfRange}},
		{name: "maximum of 17 days a month", in: HybridAttendanceInput{MinDays: new(1), MaxDays: new(17), Period: "month"}, expected: []validation.FieldError{maxOutOfRange}},
		{name: "good maximum beside a bad minimum", in: HybridAttendanceInput{MinDays: new(0), MaxDays: new(3), Period: "week"}, expected: []validation.FieldError{minOutOfRange}},
		{name: "bad minimum and a maximum below it", in: HybridAttendanceInput{MinDays: new(5), MaxDays: new(3), Period: "week"}, expected: []validation.FieldError{minOutOfRange, maxOutOfRange}},
		{name: "unknown period hides the upper limit", in: HybridAttendanceInput{MinDays: new(1), MaxDays: new(99), Period: "year"}, expected: []validation.FieldError{periodUnknown}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := newHybridAttendance(&tt.in, "locations[2].hybridAttendance")

			// Then
			assert.Equal(t, tt.expected, problems)
			assert.Equal(t, HybridAttendance{}, actual)
		})
	}
}
