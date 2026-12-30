CREATE TABLE notes (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    label      TEXT NOT NULL,
    shelf      TEXT NOT NULL,
    written_on DATE NOT NULL,
    tags       TEXT[] NOT NULL
);

CREATE INDEX notes_all ON notes (lower(label) COLLATE "C" text_pattern_ops DESC, shelf) INCLUDE (written_on) WITH (fillfactor = 70) WHERE shelf <> 'a) WITH (b';
CREATE INDEX notes_collation ON notes (label COLLATE "C");
CREATE INDEX notes_condition ON notes (label) WHERE shelf <> '';
CREATE INDEX notes_expression ON notes (lower(label));
CREATE INDEX notes_included ON notes (label) INCLUDE (shelf);
CREATE INDEX notes_method ON notes USING gin (tags);
CREATE INDEX notes_nulls ON notes (label) NULLS NOT DISTINCT;
CREATE INDEX notes_operator_class ON notes (label text_pattern_ops);
CREATE INDEX notes_order ON notes (written_on DESC);
CREATE INDEX notes_parameter ON notes (label) WITH (fillfactor = 70);
CREATE INDEX notes_plain ON notes (label, shelf);
