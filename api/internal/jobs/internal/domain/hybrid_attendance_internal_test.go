package domain

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewHybridAttendance(t *testing.T) {
	t.Parallel()

	agreed := HybridAttendance{Kind: "agreed"}
	week := func(days int) HybridAttendance { return HybridAttendance{Kind: "schedule", Days: days, Period: "week"} }
	month := func(days int) HybridAttendance {
		return HybridAttendance{Kind: "schedule", Days: days, Period: "month"}
	}
	schedule := func(days int, period string) *HybridAttendanceInput {
		return &HybridAttendanceInput{Type: "schedule", Days: &days, Period: period}
	}
	tests := []struct {
		name     string
		in       *HybridAttendanceInput
		expected HybridAttendance
	}{
		{name: "nil is absent", in: nil, expected: HybridAttendance{}},
		{name: "to be agreed", in: &HybridAttendanceInput{Type: "agreed"}, expected: agreed},
		{name: "1 day a week", in: schedule(1, "week"), expected: week(1)},
		{name: "2 days a week", in: schedule(2, "week"), expected: week(2)},
		{name: "3 days a week", in: schedule(3, "week"), expected: week(3)},
		{name: "4 days a week", in: schedule(4, "week"), expected: week(4)},
		{name: "1 day a month", in: schedule(1, "month"), expected: month(1)},
		{name: "5 days a month is above the weekly limit", in: schedule(5, "month"), expected: month(5)},
		{name: "15 days a month", in: schedule(15, "month"), expected: month(15)},
		{name: "16 days a month", in: schedule(16, "month"), expected: month(16)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := newHybridAttendance(tt.in)

			// Then
			assert.Empty(t, problems)
			assert.Equal(t, tt.expected, actual)
		})
	}
}

func TestNewHybridAttendance_Rejects(t *testing.T) {
	t.Parallel()

	typeRequired := []FieldError{{Field: "hybridAttendance.type", Code: "required"}}
	typeUnknown := []FieldError{{Field: "hybridAttendance.type", Code: "unknown_value"}}
	daysRequired := FieldError{Field: "hybridAttendance.days", Code: "required"}
	daysOutOfRange := FieldError{Field: "hybridAttendance.days", Code: "out_of_range"}
	daysNotAllowed := FieldError{Field: "hybridAttendance.days", Code: "not_allowed"}
	periodRequired := FieldError{Field: "hybridAttendance.period", Code: "required"}
	periodUnknown := FieldError{Field: "hybridAttendance.period", Code: "unknown_value"}
	periodNotAllowed := FieldError{Field: "hybridAttendance.period", Code: "not_allowed"}
	agreed := func(days *int, period string) HybridAttendanceInput {
		return HybridAttendanceInput{Type: "agreed", Days: days, Period: period}
	}
	schedule := func(days *int, period string) HybridAttendanceInput {
		return HybridAttendanceInput{Type: "schedule", Days: days, Period: period}
	}
	tests := []struct {
		name     string
		in       HybridAttendanceInput
		expected []FieldError
	}{
		{name: "empty object", in: HybridAttendanceInput{}, expected: typeRequired},
		{name: "days and period without a type", in: HybridAttendanceInput{Days: new(2), Period: "week"}, expected: typeRequired},
		{name: "unknown type", in: HybridAttendanceInput{Type: "weekly"}, expected: typeUnknown},
		{name: "type in capitals", in: HybridAttendanceInput{Type: "Agreed"}, expected: typeUnknown},
		{name: "type with a leading space", in: HybridAttendanceInput{Type: " schedule"}, expected: typeUnknown},
		{name: "blank type", in: HybridAttendanceInput{Type: " "}, expected: typeUnknown},
		{name: "unknown type hides other problems", in: HybridAttendanceInput{Type: "x", Days: new(99), Period: "year"}, expected: typeUnknown},

		{name: "agreed with days", in: agreed(new(2), ""), expected: []FieldError{daysNotAllowed}},
		{name: "agreed with zero days", in: agreed(new(0), ""), expected: []FieldError{daysNotAllowed}},
		{name: "agreed with a period", in: agreed(nil, "week"), expected: []FieldError{periodNotAllowed}},
		{name: "agreed with an unknown period", in: agreed(nil, "year"), expected: []FieldError{periodNotAllowed}},
		{name: "agreed with days and period", in: agreed(new(2), "week"), expected: []FieldError{daysNotAllowed, periodNotAllowed}},

		{name: "schedule alone", in: schedule(nil, ""), expected: []FieldError{daysRequired, periodRequired}},
		{name: "schedule without days a week", in: schedule(nil, "week"), expected: []FieldError{daysRequired}},
		{name: "schedule without days a month", in: schedule(nil, "month"), expected: []FieldError{daysRequired}},
		{name: "schedule without a period", in: schedule(new(2), ""), expected: []FieldError{periodRequired}},
		{name: "unknown period", in: schedule(new(2), "year"), expected: []FieldError{periodUnknown}},
		{name: "day as a period", in: schedule(new(2), "day"), expected: []FieldError{periodUnknown}},
		{name: "period in capitals", in: schedule(new(2), "Week"), expected: []FieldError{periodUnknown}},
		{name: "period with a trailing space", in: schedule(new(2), "month "), expected: []FieldError{periodUnknown}},
		{name: "0 days a week", in: schedule(new(0), "week"), expected: []FieldError{daysOutOfRange}},
		{name: "0 days a month", in: schedule(new(0), "month"), expected: []FieldError{daysOutOfRange}},
		{name: "negative days", in: schedule(new(-1), "week"), expected: []FieldError{daysOutOfRange}},
		{name: "smallest number of days", in: schedule(new(math.MinInt), "month"), expected: []FieldError{daysOutOfRange}},
		{name: "5 days a week", in: schedule(new(5), "week"), expected: []FieldError{daysOutOfRange}},
		{name: "17 days a month", in: schedule(new(17), "month"), expected: []FieldError{daysOutOfRange}},
		{name: "largest number of days", in: schedule(new(math.MaxInt), "month"), expected: []FieldError{daysOutOfRange}},
		{name: "many days without a period", in: schedule(new(99), ""), expected: []FieldError{periodRequired}},
		{name: "many days with an unknown period", in: schedule(new(99), "year"), expected: []FieldError{periodUnknown}},
		{name: "0 days without a period", in: schedule(new(0), ""), expected: []FieldError{daysOutOfRange, periodRequired}},
		{name: "0 days with an unknown period", in: schedule(new(0), "year"), expected: []FieldError{daysOutOfRange, periodUnknown}},
		{name: "no days and an unknown period", in: schedule(nil, "year"), expected: []FieldError{daysRequired, periodUnknown}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// When
			actual, problems := newHybridAttendance(&tt.in)

			// Then
			assert.Equal(t, tt.expected, problems)
			assert.Equal(t, HybridAttendance{}, actual)
		})
	}
}
