-- +migrate Up
CREATE TABLE IF NOT EXISTS projects (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    settings TEXT,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);

-- +migrate Down
DROP TABLE IF EXISTS projects;
