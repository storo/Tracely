-- +migrate Up
CREATE TABLE IF NOT EXISTS observations (
    id TEXT PRIMARY KEY,
    trace_id TEXT NOT NULL,
    parent_id TEXT,
    type TEXT NOT NULL,
    name TEXT NOT NULL,
    level TEXT DEFAULT 'INFO',
    input TEXT,
    output TEXT,
    metadata TEXT,
    started_at DATETIME NOT NULL,
    ended_at DATETIME,
    model TEXT,
    model_parameters TEXT,
    usage_input_tokens INTEGER,
    usage_output_tokens INTEGER,
    usage_total_cost REAL,
    completion_start_time DATETIME,
    graph_node TEXT,
    graph_state TEXT,
    checkpoint_id TEXT,
    thread_id TEXT,
    step_number INTEGER,
    FOREIGN KEY (trace_id) REFERENCES traces(id) ON DELETE CASCADE,
    FOREIGN KEY (parent_id) REFERENCES observations(id) ON DELETE SET NULL
);

-- +migrate Down
DROP TABLE IF EXISTS observations;
