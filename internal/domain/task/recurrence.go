package task

import "time"

type RecurrenceType string

const (
	RecurrenceTypeNone          RecurrenceType = "none"
	RecurrenceTypeDaily         RecurrenceType = "daily"
	RecurrenceTypeMonthly       RecurrenceType = "monthly"
	RecurrenceTypeSpecificDates RecurrenceType = "specific_dates"
	RecurrenceTypeMonthParity   RecurrenceType = "month_day_parity"
)

type MonthDayParity string

const (
	MonthDayParityEven MonthDayParity = "even"
	MonthDayParityOdd  MonthDayParity = "odd"
)

type Recurrence struct {
	Type           RecurrenceType
	StartDate      *time.Time
	DailyInterval  int
	MonthlyDay     int
	SpecificDates  []time.Time
	MonthDayParity MonthDayParity
}

func (r RecurrenceType) Valid() bool {
	switch r {
	case RecurrenceTypeNone, RecurrenceTypeDaily, RecurrenceTypeMonthly, RecurrenceTypeSpecificDates, RecurrenceTypeMonthParity:
		return true
	default:
		return false
	}
}

func (p MonthDayParity) Valid() bool {
	switch p {
	case MonthDayParityEven, MonthDayParityOdd:
		return true
	default:
		return false
	}
}

func (r Recurrence) MatchesDate(date time.Time) bool {
	switch r.Type {
	case RecurrenceTypeNone:
		return true
	case RecurrenceTypeDaily:
		if r.StartDate == nil || r.DailyInterval <= 0 {
			return false
		}

		targetDate := dateOnlyUTC(date)
		startDate := dateOnlyUTC(*r.StartDate)
		if targetDate.Before(startDate) {
			return false
		}

		diffDays := int(targetDate.Sub(startDate).Hours() / 24)
		return diffDays%r.DailyInterval == 0
	case RecurrenceTypeMonthly:
		if r.MonthlyDay < 1 || r.MonthlyDay > 30 {
			return false
		}

		return dateOnlyUTC(date).Day() == r.MonthlyDay
	case RecurrenceTypeSpecificDates:
		targetDate := dateOnlyUTC(date)
		for _, d := range r.SpecificDates {
			if dateOnlyUTC(d).Equal(targetDate) {
				return true
			}
		}

		return false
	case RecurrenceTypeMonthParity:
		day := dateOnlyUTC(date).Day()
		if r.MonthDayParity == MonthDayParityEven {
			return day%2 == 0
		}

		if r.MonthDayParity == MonthDayParityOdd {
			return day%2 != 0
		}

		return false
	default:
		return false
	}
}

func dateOnlyUTC(t time.Time) time.Time {
	utc := t.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}
