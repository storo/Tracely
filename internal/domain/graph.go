package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// GraphExecution represents a LangGraph graph execution.
type GraphExecution struct {
	// ID is the unique identifier for the graph execution.
	ID string `json:"id"`

	// TraceID is the ID of the trace this graph execution belongs to.
	TraceID string `json:"trace_id"`

	// GraphName is the name of the graph being executed.
	GraphName string `json:"graph_name"`

	// GraphDefinition is the serialized graph structure (nodes, edges).
	GraphDefinition map[string]any `json:"graph_definition,omitempty"`

	// ThreadID is the thread identifier for this execution.
	ThreadID string `json:"thread_id"`

	// InitialState is the state at the start of the execution.
	InitialState map[string]any `json:"initial_state,omitempty"`

	// FinalState is the state at the end of the execution.
	FinalState map[string]any `json:"final_state,omitempty"`

	// NodeExecutions is a list of node executions in this graph run.
	NodeExecutions []NodeExecution `json:"node_executions,omitempty"`

	// EdgeTransitions is a list of edge transitions during execution.
	EdgeTransitions []EdgeTransition `json:"edge_transitions,omitempty"`

	// Checkpoints is a list of checkpoints saved during execution.
	Checkpoints []Checkpoint `json:"checkpoints,omitempty"`

	// Subgraphs is a list of nested graph executions.
	Subgraphs []GraphExecution `json:"subgraphs,omitempty"`

	// StartedAt is when the graph execution started.
	StartedAt time.Time `json:"started_at"`

	// EndedAt is when the graph execution ended (nil if still running).
	EndedAt *time.Time `json:"ended_at,omitempty"`

	// Error contains error information if the execution failed.
	Error *string `json:"error,omitempty"`
}

// Validate checks if the graph execution has all required fields.
func (g *GraphExecution) Validate() error {
	if g.ID == "" {
		return fmt.Errorf("graph execution ID is required")
	}
	if g.TraceID == "" {
		return fmt.Errorf("graph execution trace ID is required")
	}
	return nil
}

// AddNodeExecution adds a node execution to this graph execution.
func (g *GraphExecution) AddNodeExecution(node NodeExecution) {
	g.NodeExecutions = append(g.NodeExecutions, node)
}

// AddCheckpoint adds a checkpoint to this graph execution.
func (g *GraphExecution) AddCheckpoint(checkpoint Checkpoint) {
	g.Checkpoints = append(g.Checkpoints, checkpoint)
}

// Duration returns the duration of the graph execution.
// Returns 0 if the execution hasn't ended yet.
func (g *GraphExecution) Duration() time.Duration {
	if g.EndedAt == nil {
		return 0
	}
	return g.EndedAt.Sub(g.StartedAt)
}

// Complete marks the graph execution as completed with the final state.
func (g *GraphExecution) Complete(finalState map[string]any) {
	g.FinalState = finalState
	now := time.Now().UTC()
	g.EndedAt = &now
}

// Fail marks the graph execution as failed with an error.
func (g *GraphExecution) Fail(errorMsg string) {
	g.Error = &errorMsg
	now := time.Now().UTC()
	g.EndedAt = &now
}

// NodeExecution represents the execution of a single node in a graph.
type NodeExecution struct {
	// ID is the unique identifier for this node execution.
	ID string `json:"id"`

	// NodeName is the name of the node that was executed.
	NodeName string `json:"node_name"`

	// StartedAt is when the node started executing.
	StartedAt time.Time `json:"started_at"`

	// EndedAt is when the node finished executing.
	EndedAt *time.Time `json:"ended_at,omitempty"`

	// InputState is the state passed into this node.
	InputState map[string]any `json:"input_state,omitempty"`

	// OutputState is the state returned by this node.
	OutputState map[string]any `json:"output_state,omitempty"`

	// StateDeltas describes how this node changed the state.
	StateDeltas []StateDelta `json:"state_deltas,omitempty"`

	// Error contains error information if the node failed.
	Error *string `json:"error,omitempty"`
}

// Duration returns the duration of the node execution.
// Returns 0 if the node hasn't ended yet.
func (n *NodeExecution) Duration() time.Duration {
	if n.EndedAt == nil {
		return 0
	}
	return n.EndedAt.Sub(n.StartedAt)
}

// Complete marks the node execution as completed with the output state.
func (n *NodeExecution) Complete(outputState map[string]any) {
	n.OutputState = outputState
	now := time.Now().UTC()
	n.EndedAt = &now
}

// Fail marks the node execution as failed with an error.
func (n *NodeExecution) Fail(errorMsg string) {
	n.Error = &errorMsg
	now := time.Now().UTC()
	n.EndedAt = &now
}

// EdgeTransition represents a transition between nodes in a graph.
type EdgeTransition struct {
	// Source is the name of the source node.
	Source string `json:"source"`

	// Target is the name of the target node.
	Target string `json:"target"`

	// ConditionResult is the result of a conditional edge evaluation (if applicable).
	ConditionResult *string `json:"condition_result,omitempty"`

	// Timestamp is when the transition occurred.
	Timestamp time.Time `json:"timestamp"`
}

// StateDelta represents a change to the graph state.
type StateDelta struct {
	// Key is the state key that was modified.
	Key string `json:"key"`

	// Operation describes how the key was modified (set, append, remove).
	Operation string `json:"operation"`

	// OldValue is the value before the change.
	OldValue any `json:"old_value,omitempty"`

	// NewValue is the value after the change.
	NewValue any `json:"new_value"`
}

// String returns a human-readable representation of the state delta.
func (d StateDelta) String() string {
	return fmt.Sprintf("%s: %s", d.Key, d.Operation)
}

// Checkpoint represents a saved state in a LangGraph execution.
type Checkpoint struct {
	// ID is the unique identifier for this checkpoint.
	ID string `json:"id"`

	// ThreadID is the thread this checkpoint belongs to.
	ThreadID string `json:"thread_id"`

	// StepNumber is the step number in the execution.
	StepNumber int `json:"step_number"`

	// State is the serialized graph state at this checkpoint.
	State map[string]any `json:"state"`

	// Metadata contains additional checkpoint metadata.
	Metadata map[string]any `json:"metadata,omitempty"`

	// CreatedAt is when the checkpoint was created.
	CreatedAt time.Time `json:"created_at"`

	// ParentID is the ID of the parent checkpoint (for branching).
	ParentID *string `json:"parent_id,omitempty"`
}

// HasParent returns true if this checkpoint has a parent.
func (c *Checkpoint) HasParent() bool {
	return c.ParentID != nil
}

// NodeDefinition describes a node in a graph.
type NodeDefinition struct {
	// Name is the name of the node.
	Name string `json:"name"`

	// Type is the type of node (agent, tool, conditional, subgraph).
	Type string `json:"type"`

	// Config contains node-specific configuration.
	Config map[string]any `json:"config,omitempty"`
}

// EdgeDefinition describes an edge in a graph.
type EdgeDefinition struct {
	// Source is the source node name.
	Source string `json:"source"`

	// Target is the target node name.
	Target string `json:"target"`

	// Condition is the condition expression for conditional edges.
	Condition *string `json:"condition,omitempty"`
}

// NewGraphExecution creates a new GraphExecution.
func NewGraphExecution(traceID, graphName, threadID string, initialState map[string]any) *GraphExecution {
	return &GraphExecution{
		ID:           uuid.New().String(),
		TraceID:      traceID,
		GraphName:    graphName,
		ThreadID:     threadID,
		InitialState: initialState,
		StartedAt:    time.Now().UTC(),
	}
}

// NewNodeExecution creates a new NodeExecution.
func NewNodeExecution(nodeName string, inputState map[string]any) *NodeExecution {
	return &NodeExecution{
		ID:         uuid.New().String(),
		NodeName:   nodeName,
		InputState: inputState,
		StartedAt:  time.Now().UTC(),
	}
}

// NewCheckpoint creates a new Checkpoint.
func NewCheckpoint(threadID string, stepNumber int, state map[string]any, parentID *string) *Checkpoint {
	return &Checkpoint{
		ID:         uuid.New().String(),
		ThreadID:   threadID,
		StepNumber: stepNumber,
		State:      state,
		ParentID:   parentID,
		CreatedAt:  time.Now().UTC(),
	}
}
