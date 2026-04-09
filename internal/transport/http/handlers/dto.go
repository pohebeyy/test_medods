package handlers

import (
	"fmt"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  recurrenceDTO     `json:"recurrence"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  recurrenceDTO     `json:"recurrence"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type recurrenceDTO struct {
	Type           taskdomain.RecurrenceType `json:"type"`
	StartDate      string                    `json:"start_date,omitempty"`
	DailyInterval  int                       `json:"daily_interval,omitempty"`
	MonthlyDay     int                       `json:"monthly_day,omitempty"`
	SpecificDates  []string                  `json:"specific_dates,omitempty"`
	MonthDayParity taskdomain.MonthDayParity `json:"month_day_parity,omitempty"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		Recurrence:  newRecurrenceDTO(task.Recurrence),
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

func newRecurrenceDTO(recurrence taskdomain.Recurrence) recurrenceDTO {
	dto := recurrenceDTO{
		Type: recurrence.Type,
	}

	if recurrence.StartDate != nil {
		dto.StartDate = recurrence.StartDate.Format(time.DateOnly)
	}

	dto.DailyInterval = recurrence.DailyInterval
	dto.MonthlyDay = recurrence.MonthlyDay
	dto.MonthDayParity = recurrence.MonthDayParity

	if len(recurrence.SpecificDates) > 0 {
		dto.SpecificDates = make([]string, 0, len(recurrence.SpecificDates))
		for _, d := range recurrence.SpecificDates {
			dto.SpecificDates = append(dto.SpecificDates, d.Format(time.DateOnly))
		}
	}

	return dto
}

func (d recurrenceDTO) toInput() (input recurrenceInputDTO, err error) {
	input.Type = d.Type
	input.DailyInterval = d.DailyInterval
	input.MonthlyDay = d.MonthlyDay
	input.MonthDayParity = d.MonthDayParity

	if d.StartDate != "" {
		parsed, parseErr := time.Parse(time.DateOnly, d.StartDate)
		if parseErr != nil {
			return recurrenceInputDTO{}, fmt.Errorf("invalid recurrence.start_date, expected YYYY-MM-DD")
		}

		input.StartDate = &parsed
	}

	if len(d.SpecificDates) > 0 {
		input.SpecificDates = make([]time.Time, 0, len(d.SpecificDates))
		for i := range d.SpecificDates {
			parsed, parseErr := time.Parse(time.DateOnly, d.SpecificDates[i])
			if parseErr != nil {
				return recurrenceInputDTO{}, fmt.Errorf("invalid recurrence.specific_dates[%d], expected YYYY-MM-DD", i)
			}

			input.SpecificDates = append(input.SpecificDates, parsed)
		}
	}

	return input, nil
}

type recurrenceInputDTO struct {
	Type           taskdomain.RecurrenceType
	StartDate      *time.Time
	DailyInterval  int
	MonthlyDay     int
	SpecificDates  []time.Time
	MonthDayParity taskdomain.MonthDayParity
}
