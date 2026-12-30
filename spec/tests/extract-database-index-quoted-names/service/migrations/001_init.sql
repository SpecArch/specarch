CREATE SCHEMA "Sales";
CREATE SCHEMA "user";

CREATE TABLE "Sales".orders (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    placed_on    DATE NOT NULL,
    "DueOn"      DATE NOT NULL,
    "unit price" INTEGER NOT NULL,
    label        VARCHAR(40) NOT NULL
);

CREATE INDEX ix_orders_placed_on ON "Sales".orders (placed_on);
CREATE INDEX orders_due ON "Sales".orders ("DueOn", placed_on);
CREATE INDEX "IX_Orders_Label" ON "Sales".orders (label);
CREATE INDEX orders_by_price ON "Sales".orders ("unit price");
CREATE INDEX orders_latest ON "Sales".orders (placed_on DESC);

CREATE TABLE "user"."order" (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    placed_on DATE NOT NULL,
    "DueOn"   DATE NOT NULL
);

CREATE INDEX ix_order_placed_on ON "user"."order" (placed_on);
CREATE INDEX "ix_order_DueOn" ON "user"."order" ("DueOn");
