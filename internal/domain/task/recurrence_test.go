package task

import (
	"testing"
	"time"
)

func TestRecurrenceMatchesDate(t *testing.T) {
	start := mustDate(t, "2026-04-01")

	tests := []struct {
		name       string
		recurrence Recurrence
		date       string
		want       bool
	}{
		{
			name:       "none matches all dates",
			recurrence: Recurrence{Type: RecurrenceTypeNone},
			date:       "2026-04-15",
			want:       true,
		},
		{
			name: "daily with interval",
			recurrence: Recurrence{
				Type:          RecurrenceTypeDaily,
				StartDate:     &start,
				DailyInterval: 2,
			},
			date: "2026-04-05",
			want: true,
		},
		{
			name: "daily before start date",
			recurrence: Recurrence{
				Type:          RecurrenceTypeDaily,
				StartDate:     &start,
				DailyInterval: 1,
			},
			date: "2026-03-31",
			want: false,
		},
		{
			name: "monthly day",
			recurrence: Recurrence{
				Type:       RecurrenceTypeMonthly,
				MonthlyDay: 15,
			},
			date: "2026-05-15",
			want: true,
		},
		{
			name: "specific dates",
			recurrence: Recurrence{
				Type: RecurrenceTypeSpecificDates,
				SpecificDates: []time.Time{
					mustDate(t, "2026-04-10"),
					mustDate(t, "2026-04-20"),
				},
			},
			date: "2026-04-20",
			want: true,
		},
		{
			name: "odd parity",
			recurrence: Recurrence{
				Type:           RecurrenceTypeMonthParity,
				MonthDayParity: MonthDayParityOdd,
			},
			date: "2026-04-11",
			want: true,
		},
		{
			name: "even parity false",
			recurrence: Recurrence{
				Type:           RecurrenceTypeMonthParity,
				MonthDayParity: MonthDayParityEven,
			},
			date: "2026-04-11",
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.recurrence.MatchesDate(mustDate(t, tc.date))
			if got != tc.want {
				t.Fatalf("MatchesDate() = %v, want %v", got, tc.want)
			}
		})
	}
}

func mustDate(t *testing.T, value string) time.Time {
	t.Helper()
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		t.Fatalf("parse date: %v", err)
	}

	return date
}
