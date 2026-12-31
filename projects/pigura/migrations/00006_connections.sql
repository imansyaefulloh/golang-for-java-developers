-- +goose Up
CREATE TABLE connections (
    user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    service    text   NOT NULL,
    account_id text   NOT NULL, -- at the service
    name       text   NOT NULL,
    PRIMARY KEY (user_id, service),
    UNIQUE (service, account_id)
);

-- +goose Down
DROP TABLE connections;
