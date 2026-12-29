CREATE SCHEMA "Sales";
CREATE SCHEMA old__crm;

CREATE TABLE "Sales".orders (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    placed_on DATE NOT NULL
);

CREATE TABLE old__crm.contacts (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    called_on DATE NOT NULL
);

CREATE INDEX ix_contacts_called_on ON old__crm.contacts (called_on);

CREATE TABLE old__crm.visits (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    visited_on DATE NOT NULL
);
