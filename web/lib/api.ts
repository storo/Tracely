const API_BASE = '/api/v1'

// Types matching Go backend models
export interface Trace {
  id: string
  project_id: string
  session_id?: string
  user_id?: string
  name: string
  input?: Record<string, unknown>
  output?: Record<string, unknown>
  metadata?: Record<string, unknown>
  tags?: string[]
  status: 'PENDING' | 'RUNNING' | 'COMPLETED' | 'ERROR'
  started_at: string
  ended_at?: string
  created_at: string
  updated_at: string
}

export interface Observation {
  id: string
  trace_id: string
  parent_id?: string
  type: 'SPAN' | 'GENERATION' | 'EVENT'
  name: string
  input?: Record<string, unknown>
  output?: Record<string, unknown>
  metadata?: Record<string, unknown>
  level: 'DEBUG' | 'DEFAULT' | 'WARNING' | 'ERROR'
  status: 'PENDING' | 'RUNNING' | 'COMPLETED' | 'ERROR'
  started_at: string
  ended_at?: string
  model?: string
  model_parameters?: Record<string, unknown>
  prompt_tokens?: number
  completion_tokens?: number
  total_tokens?: number
}

export interface APIKey {
  id: string
  name: string
  public_key: string
  key_type: 'PUBLIC' | 'SECRET'
  created_at: string
  last_used_at?: string
  revoked_at?: string
}

export interface Project {
  id: string
  name: string
  description?: string
  settings?: Record<string, unknown>
  api_keys?: APIKey[]
  created_at: string
  updated_at: string
}

export interface CreateProjectInput {
  name: string
  description?: string
  settings?: Record<string, unknown>
}

export interface UpdateProjectInput {
  name?: string
  description?: string
  settings?: Record<string, unknown>
}

export interface CreateAPIKeyInput {
  name: string
  key_type: 'PUBLIC' | 'SECRET'
}

export interface CreateAPIKeyResponse {
  id: string
  name: string
  public_key: string
  key_type: 'PUBLIC' | 'SECRET'
  created_at: string
  secret_key?: string // Only returned on creation for SECRET keys
}

export interface ProjectStats {
  trace_count: number
  observation_count: number
  error_count: number
  error_rate: number
  avg_duration_ms: number
  tokens_used: number
}

// LangGraph types
export interface GraphExecution {
  id: string
  trace_id: string
  graph_name: string
  graph_definition?: Record<string, unknown>
  thread_id: string
  initial_state?: Record<string, unknown>
  final_state?: Record<string, unknown>
  node_executions?: NodeExecution[]
  edge_transitions?: EdgeTransition[]
  checkpoints?: Checkpoint[]
  started_at: string
  ended_at?: string
  error?: string
}

export interface NodeExecution {
  id: string
  node_name: string
  started_at: string
  ended_at?: string
  input_state?: Record<string, unknown>
  output_state?: Record<string, unknown>
  state_deltas?: StateDelta[]
  error?: string
}

export interface EdgeTransition {
  source: string
  target: string
  condition_result?: string
  timestamp: string
}

export interface StateDelta {
  key: string
  operation: string
  old_value?: unknown
  new_value: unknown
}

export interface Checkpoint {
  id: string
  thread_id: string
  step_number: number
  state: Record<string, unknown>
  metadata?: Record<string, unknown>
  created_at: string
  parent_id?: string
}

export interface TraceFilter {
  project_id?: string
  status?: string
  search?: string
  from_date?: string
  to_date?: string
  limit?: number
  offset?: number
}

export interface GraphListFilter {
  project_id?: string
  trace_id?: string
  graph_name?: string
  has_error?: boolean
  limit?: number
  offset?: number
}

export interface ListResponse<T> {
  data: T[]
  total: number
  limit: number
  offset: number
}

export interface APIError {
  error: {
    code: string
    message: string
  }
}

class APIClient {
  private apiKey: string | null = null

  setAPIKey(key: string) {
    this.apiKey = key
    if (typeof window !== 'undefined') {
      localStorage.setItem('tracely_api_key', key)
    }
  }

  getAPIKey(): string | null {
    if (this.apiKey) return this.apiKey
    if (typeof window !== 'undefined') {
      this.apiKey = localStorage.getItem('tracely_api_key')
    }
    return this.apiKey
  }

  clearAPIKey() {
    this.apiKey = null
    if (typeof window !== 'undefined') {
      localStorage.removeItem('tracely_api_key')
    }
  }

  private async request<T>(
    method: string,
    path: string,
    body?: unknown
  ): Promise<T> {
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
    }

    const apiKey = this.getAPIKey()
    if (apiKey) {
      headers['X-API-Key'] = apiKey
    }

    const response = await fetch(`${API_BASE}${path}`, {
      method,
      headers,
      body: body ? JSON.stringify(body) : undefined,
    })

    if (!response.ok) {
      const error = (await response.json()) as APIError
      throw new Error(error.error?.message || `HTTP ${response.status}`)
    }

    return response.json()
  }

  // Traces
  async listTraces(filter: TraceFilter = {}): Promise<ListResponse<Trace>> {
    const params = new URLSearchParams()
    if (filter.project_id) params.set('project_id', filter.project_id)
    if (filter.status) params.set('status', filter.status)
    if (filter.search) params.set('search', filter.search)
    if (filter.from_date) params.set('from_date', filter.from_date)
    if (filter.to_date) params.set('to_date', filter.to_date)
    if (filter.limit) params.set('limit', filter.limit.toString())
    if (filter.offset) params.set('offset', filter.offset.toString())

    const query = params.toString()
    return this.request<ListResponse<Trace>>(
      'GET',
      `/traces${query ? `?${query}` : ''}`
    )
  }

  async getTrace(id: string): Promise<Trace> {
    return this.request<Trace>('GET', `/traces/${id}`)
  }

  async getTraceObservations(traceId: string): Promise<Observation[]> {
    return this.request<Observation[]>('GET', `/traces/${traceId}/observations`)
  }

  async getTraceGraph(traceId: string): Promise<GraphExecution | null> {
    try {
      return await this.request<GraphExecution>('GET', `/traces/${traceId}/graph`)
    } catch {
      // Return null if no graph execution exists for this trace
      return null
    }
  }

  // Projects
  async listProjects(limit = 20, offset = 0): Promise<ListResponse<Project>> {
    const params = new URLSearchParams()
    params.set('limit', limit.toString())
    params.set('offset', offset.toString())
    return this.request<ListResponse<Project>>('GET', `/projects?${params}`)
  }

  async getProject(id: string): Promise<Project> {
    return this.request<Project>('GET', `/projects/${id}`)
  }

  async createProject(input: CreateProjectInput): Promise<Project> {
    return this.request<Project>('POST', '/projects', input)
  }

  async updateProject(id: string, input: UpdateProjectInput): Promise<Project> {
    return this.request<Project>('PATCH', `/projects/${id}`, input)
  }

  async deleteProject(id: string): Promise<void> {
    await this.request<void>('DELETE', `/projects/${id}`)
  }

  // API Keys
  async createAPIKey(projectId: string, input: CreateAPIKeyInput): Promise<CreateAPIKeyResponse> {
    return this.request<CreateAPIKeyResponse>('POST', `/projects/${projectId}/api-keys`, input)
  }

  async revokeAPIKey(projectId: string, keyId: string): Promise<void> {
    await this.request<void>('DELETE', `/projects/${projectId}/api-keys/${keyId}`)
  }

  async getProjectStats(projectId: string): Promise<ProjectStats> {
    return this.request<ProjectStats>('GET', `/projects/${projectId}/stats`)
  }

  // Graph Executions
  async listGraphs(filter: GraphListFilter = {}): Promise<ListResponse<GraphExecution>> {
    const params = new URLSearchParams()
    if (filter.project_id) params.set('project_id', filter.project_id)
    if (filter.trace_id) params.set('trace_id', filter.trace_id)
    if (filter.graph_name) params.set('graph_name', filter.graph_name)
    if (filter.has_error !== undefined) params.set('has_error', filter.has_error.toString())
    if (filter.limit) params.set('limit', filter.limit.toString())
    if (filter.offset) params.set('offset', filter.offset.toString())

    const query = params.toString()
    return this.request<ListResponse<GraphExecution>>(
      'GET',
      `/graph-executions${query ? `?${query}` : ''}`
    )
  }

  async getGraphById(id: string): Promise<GraphExecution> {
    return this.request<GraphExecution>('GET', `/graph-executions/${id}`)
  }

  // Health check (no auth required)
  async healthCheck(): Promise<{ status: string }> {
    const response = await fetch('/health')
    return response.json()
  }
}

export const api = new APIClient()
