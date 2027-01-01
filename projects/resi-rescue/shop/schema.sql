CREATE TABLE IF NOT EXISTS parcels (
    number     text PRIMARY KEY,
    name       text NOT NULL,
    address    text NOT NULL,
    grams      integer NOT NULL,
    express    boolean NOT NULL,
    status     text NOT NULL,
    created_at timestamptz NOT NULL
);

CREATE TABLE IF NOT EXISTS events (
    number text NOT NULL REFERENCES parcels,
    at     timestamptz NOT NULL,
    place  text NOT NULL,
    status text NOT NULL
);
