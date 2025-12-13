'use client'

import { useState, useEffect, useCallback } from 'react'
import { useParams, useRouter } from 'next/navigation'
import { ArrowLeft, Clock, Hash, Calendar, GitBranch, ExternalLink } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { JsonViewer } from '@/components/ui/json-viewer'
import { GraphView } from '@/components/graphs/graph-view'
import { CheckpointsTimeline } from '@/components/graphs/checkpoints-timeline'
import { NodeExecutions } from '@/components/graphs/node-executions'
import { api, type GraphExecution, type NodeExecution } from '@/lib/api'
import { formatDate, formatDuration } from '@/lib/utils'
import Link from 'next/link'

export default function GraphDetailClient() {
  const params = useParams()
  const router = useRouter()
  const graphId = params.id as string

  const [graph, setGraph] = useState<GraphExecution | null>(null)
  const [selectedNode, setSelectedNode] = useState<NodeExecution | null>(null)
  const [isLoading, setIsLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const fetchData = useCallback(async () => {
    setIsLoading(true)
    setError(null)

    try {
      const graphData = await api.getGraphById(graphId)
      setGraph(graphData)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch graph execution')
    } finally {
      setIsLoading(false)
    }
  }, [graphId])

  useEffect(() => {
    fetchData()
  }, [fetchData])

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-muted-foreground">Loading graph execution...</div>
      </div>
    )
  }

  if (error || !graph) {
    return (
      <div className="flex flex-col items-center justify-center h-64 gap-4">
        <div className="text-destructive">{error || 'Graph execution not found'}</div>
        <Button variant="outline" onClick={() => router.push('/graphs/')}>
          <ArrowLeft className="mr-2 h-4 w-4" />
          Back to graphs
        </Button>
      </div>
    )
  }

  const duration = graph.ended_at
    ? new Date(graph.ended_at).getTime() - new Date(graph.started_at).getTime()
    : null

  return (
    <div className="space-y-6 h-full flex flex-col">
      {/* Header */}
      <div className="flex items-start justify-between">
        <div className="space-y-2">
          <div className="flex items-center gap-2">
            <Button variant="ghost" size="sm" onClick={() => router.push('/graphs/')}>
              <ArrowLeft className="mr-1 h-4 w-4" />
              Back
            </Button>
          </div>
          <h1 className="text-2xl font-bold flex items-center gap-2">
            <GitBranch className="h-6 w-6" />
            {graph.graph_name}
          </h1>
          <div className="flex items-center gap-4 text-sm text-muted-foreground">
            <div className="flex items-center gap-1">
              <Hash className="h-4 w-4" />
              <code className="text-xs">{graph.id.slice(0, 12)}...</code>
            </div>
            <div className="flex items-center gap-1">
              <Calendar className="h-4 w-4" />
              {formatDate(graph.started_at)}
            </div>
            {duration !== null && (
              <div className="flex items-center gap-1">
                <Clock className="h-4 w-4" />
                {formatDuration(duration)}
              </div>
            )}
          </div>
        </div>
        <div className="flex items-center gap-2">
          {graph.error ? (
            <Badge variant="destructive">Error</Badge>
          ) : graph.ended_at ? (
            <Badge variant="default">Completed</Badge>
          ) : (
            <Badge variant="secondary">Running</Badge>
          )}
          <Link href={`/traces/${graph.trace_id}`}>
            <Button variant="outline" size="sm">
              <ExternalLink className="mr-1 h-4 w-4" />
              View Trace
            </Button>
          </Link>
        </div>
      </div>

      {/* Content */}
      <Tabs defaultValue="graph" className="flex-1">
        <TabsList>
          <TabsTrigger value="graph">Graph</TabsTrigger>
          <TabsTrigger value="nodes">
            Nodes {graph.node_executions && `(${graph.node_executions.length})`}
          </TabsTrigger>
          <TabsTrigger value="checkpoints">
            Checkpoints {graph.checkpoints && `(${graph.checkpoints.length})`}
          </TabsTrigger>
          <TabsTrigger value="state">State</TabsTrigger>
        </TabsList>

        <TabsContent value="graph" className="mt-4">
          <Card>
            <CardHeader>
              <CardTitle>Execution Graph</CardTitle>
            </CardHeader>
            <CardContent>
              <GraphView
                execution={graph}
                selectedNodeId={selectedNode?.id}
                onNodeSelect={setSelectedNode}
              />
            </CardContent>
          </Card>

          {selectedNode && (
            <Card className="mt-4">
              <CardHeader>
                <CardTitle>Node: {selectedNode.node_name}</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  <div className="grid grid-cols-2 gap-4 text-sm">
                    <div>
                      <span className="text-muted-foreground">Started:</span>{' '}
                      {selectedNode.started_at ? formatDate(selectedNode.started_at) : 'N/A'}
                    </div>
                    <div>
                      <span className="text-muted-foreground">Ended:</span>{' '}
                      {selectedNode.ended_at ? formatDate(selectedNode.ended_at) : 'Running'}
                    </div>
                  </div>
                  {selectedNode.error && (
                    <div className="p-3 bg-destructive/10 rounded-md">
                      <span className="text-destructive font-medium">Error: </span>
                      <span className="text-destructive">{selectedNode.error}</span>
                    </div>
                  )}
                  {selectedNode.input_state && (
                    <div>
                      <h4 className="font-medium mb-2">Input State</h4>
                      <JsonViewer data={selectedNode.input_state} />
                    </div>
                  )}
                  {selectedNode.output_state && (
                    <div>
                      <h4 className="font-medium mb-2">Output State</h4>
                      <JsonViewer data={selectedNode.output_state} />
                    </div>
                  )}
                </div>
              </CardContent>
            </Card>
          )}
        </TabsContent>

        <TabsContent value="nodes" className="mt-4">
          <NodeExecutions
            nodes={graph.node_executions || []}
            selectedId={selectedNode?.id}
            onSelect={setSelectedNode}
          />
        </TabsContent>

        <TabsContent value="checkpoints" className="mt-4">
          <CheckpointsTimeline checkpoints={graph.checkpoints || []} />
        </TabsContent>

        <TabsContent value="state" className="mt-4">
          <div className="grid gap-4 md:grid-cols-2">
            <Card>
              <CardHeader>
                <CardTitle>Initial State</CardTitle>
              </CardHeader>
              <CardContent>
                {graph.initial_state ? (
                  <JsonViewer data={graph.initial_state} />
                ) : (
                  <div className="text-muted-foreground">No initial state</div>
                )}
              </CardContent>
            </Card>
            <Card>
              <CardHeader>
                <CardTitle>Final State</CardTitle>
              </CardHeader>
              <CardContent>
                {graph.final_state ? (
                  <JsonViewer data={graph.final_state} />
                ) : (
                  <div className="text-muted-foreground">No final state yet</div>
                )}
              </CardContent>
            </Card>
          </div>

          {graph.error && (
            <Card className="mt-4">
              <CardHeader>
                <CardTitle className="text-destructive">Error</CardTitle>
              </CardHeader>
              <CardContent>
                <pre className="whitespace-pre-wrap text-sm text-destructive">
                  {graph.error}
                </pre>
              </CardContent>
            </Card>
          )}

          {graph.graph_definition && (
            <Card className="mt-4">
              <CardHeader>
                <CardTitle>Graph Definition</CardTitle>
              </CardHeader>
              <CardContent>
                <JsonViewer data={graph.graph_definition} />
              </CardContent>
            </Card>
          )}
        </TabsContent>
      </Tabs>
    </div>
  )
}
