package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (
			title, description, status,
			recurrence_type, recurrence_start_date, recurrence_daily_interval, recurrence_monthly_day, recurrence_specific_dates, recurrence_month_day_parity,
			created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, title, description, status, recurrence_type, recurrence_start_date, recurrence_daily_interval, recurrence_monthly_day, recurrence_specific_dates, recurrence_month_day_parity, created_at, updated_at
	`

	specificDates, err := marshalSpecificDates(task.Recurrence.SpecificDates)
	if err != nil {
		return nil, err
	}

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.Recurrence.Type,
		task.Recurrence.StartDate,
		task.Recurrence.DailyInterval,
		task.Recurrence.MonthlyDay,
		specificDates,
		task.Recurrence.MonthDayParity,
		task.CreatedAt,
		task.UpdatedAt,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, recurrence_type, recurrence_start_date, recurrence_daily_interval, recurrence_monthly_day, recurrence_specific_dates, recurrence_month_day_parity, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			recurrence_type = $4,
			recurrence_start_date = $5,
			recurrence_daily_interval = $6,
			recurrence_monthly_day = $7,
			recurrence_specific_dates = $8,
			recurrence_month_day_parity = $9,
			updated_at = $10
		WHERE id = $11
		RETURNING id, title, description, status, recurrence_type, recurrence_start_date, recurrence_daily_interval, recurrence_monthly_day, recurrence_specific_dates, recurrence_month_day_parity, created_at, updated_at
	`

	specificDates, err := marshalSpecificDates(task.Recurrence.SpecificDates)
	if err != nil {
		return nil, err
	}

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.Recurrence.Type,
		task.Recurrence.StartDate,
		task.Recurrence.DailyInterval,
		task.Recurrence.MonthlyDay,
		specificDates,
		task.Recurrence.MonthDayParity,
		task.UpdatedAt,
		task.ID,
	)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, recurrence_type, recurrence_start_date, recurrence_daily_interval, recurrence_monthly_day, recurrence_specific_dates, recurrence_month_day_parity, created_at, updated_at
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task                  taskdomain.Task
		status                string
		recurrenceType        string
		recurrenceStartDate   *time.Time
		recurrenceSpecificRaw []byte
		recurrenceParity      *string
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&recurrenceType,
		&recurrenceStartDate,
		&task.Recurrence.DailyInterval,
		&task.Recurrence.MonthlyDay,
		&recurrenceSpecificRaw,
		&recurrenceParity,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.Recurrence.Type = taskdomain.RecurrenceType(recurrenceType)
	task.Recurrence.StartDate = recurrenceStartDate
	if recurrenceParity != nil {
		task.Recurrence.MonthDayParity = taskdomain.MonthDayParity(*recurrenceParity)
	}

	dates, err := unmarshalSpecificDates(recurrenceSpecificRaw)
	if err != nil {
		return nil, err
	}
	task.Recurrence.SpecificDates = dates

	return &task, nil
}

func marshalSpecificDates(dates []time.Time) ([]byte, error) {
	if len(dates) == 0 {
		return []byte("[]"), nil
	}

	encoded := make([]string, 0, len(dates))
	for _, d := range dates {
		encoded = append(encoded, d.UTC().Format(time.DateOnly))
	}

	return json.Marshal(encoded)
}

func unmarshalSpecificDates(raw []byte) ([]time.Time, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	var encoded []string
	if err := json.Unmarshal(raw, &encoded); err != nil {
		return nil, err
	}

	dates := make([]time.Time, 0, len(encoded))
	for _, item := range encoded {
		date, err := time.Parse(time.DateOnly, item)
		if err != nil {
			return nil, err
		}

		dates = append(dates, date)
	}

	return dates, nil
}
