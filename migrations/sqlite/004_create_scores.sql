-- +migrate Up
CREATE TABLE IF NOT EXISTS scores (
    id TEXT PRIMARY KEY,
    trace_id TEXT,
    observation_id TEXT,
    name TEXT NOT NULL,
    value TEXT NOT NULL,
    value_type TEXT NOT NULL,
    source TEXT NOT NULL DEFAULT 'API',
    comment TEXT,
    created_at DATETIME NOT NULL,
    FOREIGN KEY (trace_id) REFERENCES traces(id) ON DELETE CASCADE,
    FOREIGN KEY (observation_id) REFERENCES observations(id) ON DELETE CASCADE
);

-- +migrate Down
DROP TABLE IF EXISTS scores;
