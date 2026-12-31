-- A small world to practice in. Run this file again to start from the beginning.
DROP SCHEMA IF EXISTS practice CASCADE;
CREATE SCHEMA practice;
SET search_path TO practice;

CREATE TABLE users (
    id    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email text   NOT NULL UNIQUE
);

CREATE TABLE galleries (
    id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    title   text   NOT NULL
);

CREATE TABLE favorites (
    user_id    bigint REFERENCES users ON DELETE CASCADE,
    gallery_id bigint REFERENCES galleries ON DELETE CASCADE,
    PRIMARY KEY (user_id, gallery_id)
);

INSERT INTO users (email) VALUES ('dewi@mail.example'), ('budi@mail.example'), ('citra@mail.example');
INSERT INTO galleries (user_id, title) VALUES (1, 'A day at the sea'), (1, 'Birthday'), (2, 'Mountains');
INSERT INTO favorites (user_id, gallery_id) VALUES (2, 1), (3, 1), (3, 3);
