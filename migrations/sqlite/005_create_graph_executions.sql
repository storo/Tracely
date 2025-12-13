-- +migrate Up
CREATE TABLE IF NOT EXISTS graph_executions (
    id TEXT PRIMARY KEY,
    trace_id TEXT NOT NULL,
    graph_name TEXT NOT NULL,
    graph_definition TEXT,
    thread_id TEXT,
    initial_state TEXT,
    final_state TEXT,
    started_at DATETIME NOT NULL,
    ended_at DATETIME,
    error TEXT,
    FOREIGN KEY (trace_id) REFERENCES traces(id) ON DELETE CASCADE
);

-- +migrate Down
DROP TABLE IF EXISTS graph_executions;
