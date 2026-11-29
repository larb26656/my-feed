-- +goose Up
CREATE TABLE source_story_seen (
    source_id TEXT PRIMARY KEY REFERENCES sources(id) ON DELETE CASCADE,
    boundary INTEGER NOT NULL CHECK(boundary >= 0)
);

CREATE TABLE entry_record_sequence (
    sequence INTEGER PRIMARY KEY AUTOINCREMENT,
    entry_id TEXT NOT NULL UNIQUE,
    source_id TEXT NOT NULL
);
INSERT INTO entry_record_sequence(entry_id, source_id)
SELECT id, source_id FROM entries ORDER BY rowid;
-- +goose StatementBegin
CREATE TRIGGER entry_record_sequence_insert AFTER INSERT ON entries BEGIN
    INSERT INTO entry_record_sequence(entry_id, source_id) VALUES (NEW.id, NEW.source_id);
END;
-- +goose StatementEnd
CREATE INDEX entry_record_sequence_source ON entry_record_sequence(source_id, sequence);
CREATE INDEX entry_story_freshness ON entries(COALESCE(published_at, created_at));

-- +goose Down
DROP INDEX entry_story_freshness;
DROP TRIGGER entry_record_sequence_insert;
DROP TABLE entry_record_sequence;
DROP TABLE source_story_seen;
