package task

import (
	"context"
	"errors"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

func TestServiceCreate_RecurrenceValidation(t *testing.T) {
	svc := NewService(&repoStub{})
	svc.now = func() time.Time { return mustDate(t, "2026-04-09") }

	_, err := svc.Create(context.Background(), CreateInput{
		Title:  "Daily task",
		Status: taskdomain.StatusNew,
		Recurrence: RecurrenceInput{
			Type:          taskdomain.RecurrenceTypeDaily,
			DailyInterval: 0,
		},
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestServiceCreate_DailyDefaultStartDate(t *testing.T) {
	repo := &repoStub{}
	svc := NewService(repo)
	svc.now = func() time.Time { return mustDate(t, "2026-04-09") }

	_, err := svc.Create(context.Background(), CreateInput{
		Title:  "Daily task",
		Status: taskdomain.StatusNew,
		Recurrence: RecurrenceInput{
			Type:          taskdomain.RecurrenceTypeDaily,
			DailyInterval: 3,
		},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if repo.created == nil || repo.created.Recurrence.StartDate == nil {
		t.Fatalf("expected recurrence start date to be set")
	}

	if got, want := repo.created.Recurrence.StartDate.Format(time.DateOnly), "2026-04-09"; got != want {
		t.Fatalf("start_date = %s, want %s", got, want)
	}
}

func TestServiceList_FilterByDate(t *testing.T) {
	repo := &repoStub{
		list: []taskdomain.Task{
			{
				ID:    1,
				Title: "Monthly 10",
				Recurrence: taskdomain.Recurrence{
					Type:       taskdomain.RecurrenceTypeMonthly,
					MonthlyDay: 10,
				},
			},
			{
				ID:    2,
				Title: "Odd days",
				Recurrence: taskdomain.Recurrence{
					Type:           taskdomain.RecurrenceTypeMonthParity,
					MonthDayParity: taskdomain.MonthDayParityOdd,
				},
			},
		},
	}
	svc := NewService(repo)
	date := mustDate(t, "2026-04-10")

	tasks, err := svc.List(context.Background(), ListInput{OnDate: &date})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(tasks) != 1 || tasks[0].ID != 1 {
		t.Fatalf("unexpected filtered tasks: %+v", tasks)
	}
}

type repoStub struct {
	created *taskdomain.Task
	list    []taskdomain.Task
}

func (r *repoStub) Create(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	r.created = task
	created := *task
	created.ID = 1
	return &created, nil
}

func (r *repoStub) GetByID(_ context.Context, _ int64) (*taskdomain.Task, error) {
	return nil, taskdomain.ErrNotFound
}

func (r *repoStub) Update(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	updated := *task
	return &updated, nil
}

func (r *repoStub) Delete(_ context.Context, _ int64) error {
	return nil
}

func (r *repoStub) List(_ context.Context) ([]taskdomain.Task, error) {
	return r.list, nil
}

func mustDate(t *testing.T, value string) time.Time {
	t.Helper()
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		t.Fatalf("parse date: %v", err)
	}
	return date
}
