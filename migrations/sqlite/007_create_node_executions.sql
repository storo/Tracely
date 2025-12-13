-- +migrate Up
CREATE TABLE IF NOT EXISTS node_executions (
    id TEXT PRIMARY KEY,
    graph_execution_id TEXT NOT NULL,
    node_name TEXT NOT NULL,
    input_state TEXT,
    output_state TEXT,
    state_deltas TEXT,
    started_at DATETIME NOT NULL,
    ended_at DATETIME,
    error TEXT,
    FOREIGN KEY (graph_execution_id) REFERENCES graph_executions(id) ON DELETE CASCADE
);

-- +migrate Down
DROP TABLE IF EXISTS node_executions;
