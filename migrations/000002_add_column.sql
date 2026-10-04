-- +goose Up
ALTER TABLE absences ADD COLUMN IF NOT EXISTS comment TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE absences DROP COLUMN IF EXISTS comment;