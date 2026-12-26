CREATE TABLE IF NOT EXISTS lists (
                                     id         BIGSERIAL PRIMARY KEY,
                                     name       TEXT   NOT NULL,
                                     notes      TEXT   NOT NULL DEFAULT '',
                                     created_at BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS items (
                                     id         BIGSERIAL PRIMARY KEY,
                                     list_id    BIGINT NOT NULL REFERENCES lists(id) ON DELETE CASCADE,
    name       TEXT   NOT NULL,
    notes      TEXT   NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL
    );