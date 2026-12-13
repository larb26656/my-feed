-- +goose Up
-- Retain each Source's high-water mark when an Entry is removed, so a
-- previously issued snapshot watermark remains valid.
CREATE TABLE source_entry_sequence (
    source_id TEXT PRIMARY KEY REFERENCES sources(id) ON DELETE CASCADE,
    boundary INTEGER NOT NULL
);
INSERT INTO source_entry_sequence(source_id, boundary)
SELECT source_id, MAX(sequence) FROM entry_record_sequence
WHERE source_id IN (SELECT id FROM sources) GROUP BY source_id;
-- +goose StatementBegin
CREATE TRIGGER entry_record_sequence_watermark AFTER INSERT ON entry_record_sequence BEGIN
    INSERT INTO source_entry_sequence(source_id, boundary) VALUES (NEW.source_id, NEW.sequence)
    ON CONFLICT(source_id) DO UPDATE SET boundary = MAX(boundary, excluded.boundary);
END;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER entry_record_sequence_delete AFTER DELETE ON entries BEGIN
    DELETE FROM entry_record_sequence WHERE entry_id = OLD.id;
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER entry_record_sequence_delete;
DROP TRIGGER entry_record_sequence_watermark;
DROP TABLE source_entry_sequence;
