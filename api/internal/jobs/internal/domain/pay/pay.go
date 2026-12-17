package pay

import (
	"slices"

	"pracujta/internal/jobs/internal/domain/validation"
)

type Period string

const (
	PeriodHour  Period = "hour"
	PeriodDay   Period = "day"
	PeriodWeek  Period = "week"
	PeriodMonth Period = "month"
	PeriodYear  Period = "year"
)

func payPeriods() []Period {
	return []Period{PeriodHour, PeriodDay, PeriodWeek, PeriodMonth, PeriodYear}
}

func (p Period) isSupported() bool {
	return slices.Contains(payPeriods(), p)
}

type Basis string

const (
	BasisGross Basis = "gross"
	BasisNet   Basis = "net"
)

func payBases() []Basis {
	return []Basis{BasisGross, BasisNet}
}

func (b Basis) isSupported() bool {
	return slices.Contains(payBases(), b)
}

// Input holds the amounts as decimal strings. Pay is all or nothing, so
// every field is required once a Input is given.
type Input struct {
	Min      string
	Max      string
	Currency string
	Period   string
	Basis    string
}

// Pay holds amounts in the minor units of Currency. Equal Min and Max mean an
// exact amount.
type Pay struct {
	Min      int64
	Max      int64
	Currency Currency
	Period   Period
	Basis    Basis
}

// New names its errors after field, such as "contractOptions[0].pay". The
// order of the amounts is checked only when both are valid.
func New(in Input, field string) (*Pay, []validation.FieldError) {
	currency := NewCurrency(in.Currency)
	currencySupported := currency.isSupported()

	var problems []validation.FieldError
	var minimum, maximum int64
	if currencySupported {
		var problem string
		if minimum, problem = newAmount(in.Min, currency); problem != "" {
			problems = append(problems, validation.FieldError{Field: field + ".min", Code: problem})
		}
		if maximum, problem = newAmount(in.Max, currency); problem != "" {
			problems = append(problems, validation.FieldError{Field: field + ".max", Code: problem})
		}
		if len(problems) == 0 && maximum < minimum {
			problems = append(problems, validation.FieldError{Field: field + ".max", Code: validation.CodeOutOfRange})
		}
	} else {
		// The decimals are unknown, so an amount is checked only when it is missing.
		if in.Min == "" {
			problems = append(problems, validation.FieldError{Field: field + ".min", Code: validation.CodeRequired})
		}
		if in.Max == "" {
			problems = append(problems, validation.FieldError{Field: field + ".max", Code: validation.CodeRequired})
		}
	}

	switch {
	case in.Currency == "":
		problems = append(problems, validation.FieldError{Field: field + ".currency", Code: validation.CodeRequired})
	case !currencySupported:
		problems = append(problems, validation.FieldError{Field: field + ".currency", Code: validation.CodeUnknownValue})
	}

	period := Period(in.Period)
	switch {
	case in.Period == "":
		problems = append(problems, validation.FieldError{Field: field + ".period", Code: validation.CodeRequired})
	case !period.isSupported():
		problems = append(problems, validation.FieldError{Field: field + ".period", Code: validation.CodeUnknownValue})
	}

	basis := Basis(in.Basis)
	switch {
	case in.Basis == "":
		problems = append(problems, validation.FieldError{Field: field + ".basis", Code: validation.CodeRequired})
	case !basis.isSupported():
		problems = append(problems, validation.FieldError{Field: field + ".basis", Code: validation.CodeUnknownValue})
	}

	if len(problems) > 0 {
		return nil, problems
	}

	return &Pay{Min: minimum, Max: maximum, Currency: currency, Period: period, Basis: basis}, nil
}

// newAmount returns an error code, or "".
func newAmount(text string, currency Currency) (int64, string) {
	if text == "" {
		return 0, validation.CodeRequired
	}

	return parseMinorUnits(text, currency.Decimals)
}
