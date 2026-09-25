-- +goose Up
ALTER TABLE absences ADD COLUMN IF NOT EXISTS comment NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE absences DROP COLUMN IF NOT EXISTS comment;