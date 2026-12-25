-- +goose Up
ALTER TABLE task_time_entries
  DROP COLUMN duration_seconds,
  ADD COLUMN duration_seconds INTEGER GENERATED ALWAYS AS (
    CASE WHEN ended_at IS NOT NULL THEN trunc(EXTRACT(EPOCH FROM (ended_at - started_at)))::INTEGER END
  ) STORED;

-- +goose Down
ALTER TABLE task_time_entries
  DROP COLUMN duration_seconds,
  ADD COLUMN duration_seconds INTEGER GENERATED ALWAYS AS (
    CASE WHEN ended_at IS NOT NULL THEN EXTRACT(EPOCH FROM (ended_at - started_at))::INTEGER END
  ) STORED;
