-- +migrate Up
CREATE TABLE IF NOT EXISTS traces (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL,
    session_id TEXT,
    user_id TEXT,
    name TEXT NOT NULL,
    input TEXT,
    output TEXT,
    metadata TEXT,
    tags TEXT,
    status TEXT NOT NULL DEFAULT 'RUNNING',
    started_at DATETIME NOT NULL,
    ended_at DATETIME,
    FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

-- +migrate Down
DROP TABLE IF EXISTS traces;
