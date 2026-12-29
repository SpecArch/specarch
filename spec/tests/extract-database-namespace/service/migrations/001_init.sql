CREATE SCHEMA lending;
CREATE SCHEMA membership;

CREATE TABLE settings (
    id   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(60) NOT NULL
);

CREATE TABLE membership.members (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name VARCHAR(200) NOT NULL
);

CREATE TABLE membership.notes (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    member_id UUID NOT NULL REFERENCES membership.members (id) ON DELETE RESTRICT,
    body      TEXT NOT NULL
);

CREATE TABLE lending.loans (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    member_id UUID NOT NULL REFERENCES membership.members (id) ON DELETE RESTRICT,
    label     VARCHAR(40) NOT NULL,
    due_on    DATE NOT NULL
);

CREATE INDEX ix_loans_due_on ON lending.loans (due_on);
CREATE INDEX loans_by_label ON lending.loans (label);

CREATE TABLE lending.notes (
    id      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    loan_id UUID NOT NULL REFERENCES lending.loans (id) ON DELETE CASCADE,
    body    TEXT NOT NULL
);
