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

-- Before this rule, each visit to a page saved its events again.
DELETE FROM events a USING events b
WHERE a.ctid > b.ctid
    AND (a.number, a.at, a.place, a.status) = (b.number, b.at, b.place, b.status);

CREATE UNIQUE INDEX IF NOT EXISTS events_once ON events (number, at, place, status);
