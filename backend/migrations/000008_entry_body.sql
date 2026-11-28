-- +goose Up
ALTER TABLE entries ADD COLUMN body TEXT;

-- +goose Down
ALTER TABLE entries DROP COLUMN body;
