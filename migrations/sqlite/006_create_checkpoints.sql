-- +migrate Up
CREATE TABLE IF NOT EXISTS checkpoints (
    id TEXT PRIMARY KEY,
    graph_execution_id TEXT NOT NULL,
    thread_id TEXT NOT NULL,
    step_number INTEGER NOT NULL,
    state TEXT NOT NULL,
    metadata TEXT,
    parent_id TEXT,
    created_at DATETIME NOT NULL,
    FOREIGN KEY (graph_execution_id) REFERENCES graph_executions(id) ON DELETE CASCADE,
    FOREIGN KEY (parent_id) REFERENCES checkpoints(id) ON DELETE SET NULL
);

-- +migrate Down
DROP TABLE IF EXISTS checkpoints;
