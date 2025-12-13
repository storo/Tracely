-- +migrate Up
CREATE INDEX IF NOT EXISTS idx_traces_project_id ON traces(project_id);
CREATE INDEX IF NOT EXISTS idx_traces_session_id ON traces(session_id);
CREATE INDEX IF NOT EXISTS idx_traces_status ON traces(status);
CREATE INDEX IF NOT EXISTS idx_traces_started_at ON traces(started_at);
CREATE INDEX IF NOT EXISTS idx_observations_trace_id ON observations(trace_id);
CREATE INDEX IF NOT EXISTS idx_observations_parent_id ON observations(parent_id);
CREATE INDEX IF NOT EXISTS idx_observations_type ON observations(type);
CREATE INDEX IF NOT EXISTS idx_scores_trace_id ON scores(trace_id);
CREATE INDEX IF NOT EXISTS idx_scores_observation_id ON scores(observation_id);
CREATE INDEX IF NOT EXISTS idx_graph_executions_trace_id ON graph_executions(trace_id);
CREATE INDEX IF NOT EXISTS idx_checkpoints_graph_execution_id ON checkpoints(graph_execution_id);
CREATE INDEX IF NOT EXISTS idx_node_executions_graph_execution_id ON node_executions(graph_execution_id);
CREATE INDEX IF NOT EXISTS idx_api_keys_project_id ON api_keys(project_id);
CREATE INDEX IF NOT EXISTS idx_api_keys_public_key ON api_keys(public_key);

-- +migrate Down
DROP INDEX IF EXISTS idx_traces_project_id;
DROP INDEX IF EXISTS idx_traces_session_id;
DROP INDEX IF EXISTS idx_traces_status;
DROP INDEX IF EXISTS idx_traces_started_at;
DROP INDEX IF EXISTS idx_observations_trace_id;
DROP INDEX IF EXISTS idx_observations_parent_id;
DROP INDEX IF EXISTS idx_observations_type;
DROP INDEX IF EXISTS idx_scores_trace_id;
DROP INDEX IF EXISTS idx_scores_observation_id;
DROP INDEX IF EXISTS idx_graph_executions_trace_id;
DROP INDEX IF EXISTS idx_checkpoints_graph_execution_id;
DROP INDEX IF EXISTS idx_node_executions_graph_execution_id;
DROP INDEX IF EXISTS idx_api_keys_project_id;
DROP INDEX IF EXISTS idx_api_keys_public_key;
