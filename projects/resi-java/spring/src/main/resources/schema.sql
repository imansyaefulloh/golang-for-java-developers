CREATE TABLE IF NOT EXISTS parcels (
    number     text PRIMARY KEY,
    name       text NOT NULL,
    status     text NOT NULL,
    created_at timestamptz NOT NULL
);
