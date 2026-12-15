-- +goose Up
CREATE TABLE source_pin_state (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    revision INTEGER NOT NULL DEFAULT 0 CHECK (revision >= 0)
);
INSERT INTO source_pin_state (id, revision) VALUES (1, 0);
CREATE TABLE source_pins (
    source_id TEXT PRIMARY KEY REFERENCES sources(id) ON DELETE CASCADE,
    position INTEGER NOT NULL UNIQUE CHECK (position >= 0 AND position < 10)
);

-- +goose Down
DROP TABLE source_pins;
DROP TABLE source_pin_state;
