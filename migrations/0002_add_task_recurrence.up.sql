ALTER TABLE tasks
ADD COLUMN IF NOT EXISTS recurrence_type TEXT NOT NULL DEFAULT 'none',
ADD COLUMN IF NOT EXISTS recurrence_start_date DATE NULL,
ADD COLUMN IF NOT EXISTS recurrence_daily_interval INTEGER NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS recurrence_monthly_day INTEGER NOT NULL DEFAULT 0,
ADD COLUMN IF NOT EXISTS recurrence_specific_dates JSONB NOT NULL DEFAULT '[]'::jsonb,
ADD COLUMN IF NOT EXISTS recurrence_month_day_parity TEXT NULL;

CREATE INDEX IF NOT EXISTS idx_tasks_recurrence_type ON tasks (recurrence_type);
