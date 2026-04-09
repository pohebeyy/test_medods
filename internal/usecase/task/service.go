package task

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input, s.now)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  toDomainRecurrence(normalized.Recurrence),
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input, s.now)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  toDomainRecurrence(normalized.Recurrence),
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context, input ListInput) ([]taskdomain.Task, error) {
	tasks, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	if input.OnDate == nil {
		return tasks, nil
	}

	targetDate := dateOnlyUTC(*input.OnDate)
	filtered := make([]taskdomain.Task, 0, len(tasks))
	for i := range tasks {
		if tasks[i].Recurrence.MatchesDate(targetDate) {
			filtered = append(filtered, tasks[i])
		}
	}

	return filtered, nil
}

func validateCreateInput(input CreateInput, now func() time.Time) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	recurrence, err := validateRecurrenceInput(input.Recurrence, now)
	if err != nil {
		return CreateInput{}, err
	}
	input.Recurrence = recurrence

	return input, nil
}

func validateUpdateInput(input UpdateInput, now func() time.Time) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	recurrence, err := validateRecurrenceInput(input.Recurrence, now)
	if err != nil {
		return UpdateInput{}, err
	}
	input.Recurrence = recurrence

	return input, nil
}

func validateRecurrenceInput(input RecurrenceInput, now func() time.Time) (RecurrenceInput, error) {
	if input.Type == "" {
		input.Type = taskdomain.RecurrenceTypeNone
	}

	if !input.Type.Valid() {
		return RecurrenceInput{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	switch input.Type {
	case taskdomain.RecurrenceTypeNone:
		return RecurrenceInput{Type: taskdomain.RecurrenceTypeNone}, nil
	case taskdomain.RecurrenceTypeDaily:
		if input.DailyInterval <= 0 {
			return RecurrenceInput{}, fmt.Errorf("%w: daily_interval must be positive", ErrInvalidInput)
		}

		startDate := input.StartDate
		if startDate == nil {
			date := dateOnlyUTC(now())
			startDate = &date
		} else {
			date := dateOnlyUTC(*startDate)
			startDate = &date
		}

		return RecurrenceInput{
			Type:          taskdomain.RecurrenceTypeDaily,
			StartDate:     startDate,
			DailyInterval: input.DailyInterval,
		}, nil
	case taskdomain.RecurrenceTypeMonthly:
		if input.MonthlyDay < 1 || input.MonthlyDay > 30 {
			return RecurrenceInput{}, fmt.Errorf("%w: monthly_day must be between 1 and 30", ErrInvalidInput)
		}

		return RecurrenceInput{
			Type:       taskdomain.RecurrenceTypeMonthly,
			MonthlyDay: input.MonthlyDay,
		}, nil
	case taskdomain.RecurrenceTypeSpecificDates:
		if len(input.SpecificDates) == 0 {
			return RecurrenceInput{}, fmt.Errorf("%w: specific_dates must not be empty", ErrInvalidInput)
		}

		unique := make(map[time.Time]struct{}, len(input.SpecificDates))
		normalizedDates := make([]time.Time, 0, len(input.SpecificDates))
		for _, d := range input.SpecificDates {
			normalized := dateOnlyUTC(d)
			if _, exists := unique[normalized]; exists {
				continue
			}

			unique[normalized] = struct{}{}
			normalizedDates = append(normalizedDates, normalized)
		}

		sort.Slice(normalizedDates, func(i, j int) bool {
			return normalizedDates[i].Before(normalizedDates[j])
		})

		return RecurrenceInput{
			Type:          taskdomain.RecurrenceTypeSpecificDates,
			SpecificDates: normalizedDates,
		}, nil
	case taskdomain.RecurrenceTypeMonthParity:
		if !input.MonthDayParity.Valid() {
			return RecurrenceInput{}, fmt.Errorf("%w: month_day_parity must be 'even' or 'odd'", ErrInvalidInput)
		}

		return RecurrenceInput{
			Type:           taskdomain.RecurrenceTypeMonthParity,
			MonthDayParity: input.MonthDayParity,
		}, nil
	default:
		return RecurrenceInput{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}
}

func toDomainRecurrence(input RecurrenceInput) taskdomain.Recurrence {
	return taskdomain.Recurrence{
		Type:           input.Type,
		StartDate:      input.StartDate,
		DailyInterval:  input.DailyInterval,
		MonthlyDay:     input.MonthlyDay,
		SpecificDates:  input.SpecificDates,
		MonthDayParity: input.MonthDayParity,
	}
}

func dateOnlyUTC(t time.Time) time.Time {
	utc := t.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}
