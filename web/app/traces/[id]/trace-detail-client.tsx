'use client'

import { useState, useEffect, useCallback } from 'react'
import { useParams, useRouter } from 'next/navigation'
import { ArrowLeft, Clock, Hash, Calendar, Tag } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { JsonViewer } from '@/components/ui/json-viewer'
import { Timeline } from '@/components/traces/timeline'
import { ObservationDetail } from '@/components/traces/observation-detail'
import { api, type Trace, type Observation, type GraphExecution, type NodeExecution } from '@/lib/api'
import { GraphView } from '@/components/graphs/graph-view'
import { CheckpointsTimeline } from '@/components/graphs/checkpoints-timeline'
import { NodeExecutions } from '@/components/graphs/node-executions'
import { formatDate, formatDuration } from '@/lib/utils'

export default function TraceDetailClient() {
  const params = useParams()
  const router = useRouter()
  const traceId = params.id as string

  const [trace, setTrace] = useState<Trace | null>(null)
  const [observations, setObservations] = useState<Observation[]>([])
  const [graphExecution, setGraphExecution] = useState<GraphExecution | null>(null)
  const [selectedObservation, setSelectedObservation] = useState<Observation | null>(null)
  const [selectedNode, setSelectedNode] = useState<NodeExecution | null>(null)
  const [isLoading, setIsLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const fetchData = useCallback(async () => {
    setIsLoading(true)
    setError(null)

    try {
      const [traceData, obsData, graphData] = await Promise.all([
        api.getTrace(traceId),
        api.getTraceObservations(traceId),
        api.getTraceGraph(traceId),
      ])
      setTrace(traceData)
      setObservations(obsData || [])
      setGraphExecution(graphData)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch trace')
    } finally {
      setIsLoading(false)
    }
  }, [traceId])

  useEffect(() => {
    fetchData()
  }, [fetchData])

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-muted-foreground">Loading trace...</div>
      </div>
    )
  }

  if (error || !trace) {
    return (
      <div className="flex flex-col items-center justify-center h-64 gap-4">
        <div className="text-destructive">{error || 'Trace not found'}</div>
        <Button variant="outline" onClick={() => router.push('/traces/')}>
          <ArrowLeft className="mr-2 h-4 w-4" />
          Back to traces
        </Button>
      </div>
    )
  }

  const duration = trace.ended_at
    ? new Date(trace.ended_at).getTime() - new Date(trace.started_at).getTime()
    : null

  return (
    <div className="space-y-6 h-full flex flex-col">
      {/* Header */}
      <div className="flex items-start justify-between">
        <div className="space-y-2">
          <div className="flex items-center gap-2">
            <Button variant="ghost" size="sm" onClick={() => router.push('/traces/')}>
              <ArrowLeft className="mr-1 h-4 w-4" />
              Back
            </Button>
          </div>
          <h1 className="text-2xl font-bold">{trace.name}</h1>
          <div className="flex items-center gap-4 text-sm text-muted-foreground">
            <div className="flex items-center gap-1">
              <Hash className="h-4 w-4" />
              <code className="text-xs">{trace.id.slice(0, 12)}...</code>
            </div>
            <div className="flex items-center gap-1">
              <Calendar className="h-4 w-4" />
              {formatDate(trace.started_at)}
            </div>
            <div className="flex items-center gap-1">
              <Clock className="h-4 w-4" />
              {duration !== null ? formatDuration(duration) : 'Running...'}
            </div>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <Badge variant={getStatusVariant(trace.status)} className="text-sm">
            {trace.status}
          </Badge>
          {trace.tags?.map((tag) => (
            <Badge key={tag} variant="outline">
              <Tag className="mr-1 h-3 w-3" />
              {tag}
            </Badge>
          ))}
        </div>
      </div>

      {/* Main content */}
      <div className="flex-1 flex gap-4 min-h-0">
        {/* Left side - Tabs */}
        <div className="flex-1 min-w-0">
          <Tabs defaultValue="timeline" className="h-full flex flex-col">
            <TabsList>
              <TabsTrigger value="timeline">
                Timeline ({observations.length})
              </TabsTrigger>
              {graphExecution && (
                <TabsTrigger value="graph">
                  Graph
                </TabsTrigger>
              )}
              <TabsTrigger value="input">Input</TabsTrigger>
              <TabsTrigger value="output">Output</TabsTrigger>
              <TabsTrigger value="raw">Raw JSON</TabsTrigger>
            </TabsList>

            <TabsContent value="timeline" className="flex-1 mt-4 overflow-auto">
              <Card className="h-full">
                <CardHeader className="py-3">
                  <CardTitle className="text-base">Observations Timeline</CardTitle>
                </CardHeader>
                <CardContent className="overflow-auto max-h-[calc(100vh-400px)]">
                  <Timeline
                    observations={observations}
                    traceStartTime={trace.started_at}
                    traceEndTime={trace.ended_at}
                    selectedId={selectedObservation?.id}
                    onSelect={setSelectedObservation}
                  />
                </CardContent>
              </Card>
            </TabsContent>

            {graphExecution && (
              <TabsContent value="graph" className="flex-1 mt-4 overflow-auto">
                <div className="space-y-4">
                  {/* Graph Visualization */}
                  <Card>
                    <CardHeader className="py-3">
                      <CardTitle className="text-base">Graph Visualization</CardTitle>
                    </CardHeader>
                    <CardContent>
                      <GraphView
                        execution={graphExecution}
                        selectedNodeId={selectedNode?.id}
                        onNodeSelect={setSelectedNode}
                      />
                    </CardContent>
                  </Card>

                  {/* Node Executions */}
                  {graphExecution.node_executions && graphExecution.node_executions.length > 0 && (
                    <Card>
                      <CardHeader className="py-3">
                        <CardTitle className="text-base">
                          Node Executions ({graphExecution.node_executions.length})
                        </CardTitle>
                      </CardHeader>
                      <CardContent className="overflow-auto max-h-80">
                        <NodeExecutions
                          nodes={graphExecution.node_executions}
                          selectedId={selectedNode?.id}
                          onSelect={setSelectedNode}
                        />
                      </CardContent>
                    </Card>
                  )}

                  {/* Checkpoints */}
                  {graphExecution.checkpoints && graphExecution.checkpoints.length > 0 && (
                    <Card>
                      <CardHeader className="py-3">
                        <CardTitle className="text-base">
                          Checkpoints ({graphExecution.checkpoints.length})
                        </CardTitle>
                      </CardHeader>
                      <CardContent className="overflow-auto max-h-80">
                        <CheckpointsTimeline checkpoints={graphExecution.checkpoints} />
                      </CardContent>
                    </Card>
                  )}

                  {/* Initial/Final State */}
                  <div className="grid grid-cols-2 gap-4">
                    <Card>
                      <CardHeader className="py-3">
                        <CardTitle className="text-base">Initial State</CardTitle>
                      </CardHeader>
                      <CardContent>
                        {graphExecution.initial_state ? (
                          <JsonViewer data={graphExecution.initial_state} expanded={false} />
                        ) : (
                          <div className="text-sm text-muted-foreground p-4 text-center">
                            No initial state
                          </div>
                        )}
                      </CardContent>
                    </Card>
                    <Card>
                      <CardHeader className="py-3">
                        <CardTitle className="text-base">Final State</CardTitle>
                      </CardHeader>
                      <CardContent>
                        {graphExecution.final_state ? (
                          <JsonViewer data={graphExecution.final_state} expanded={false} />
                        ) : (
                          <div className="text-sm text-muted-foreground p-4 text-center">
                            No final state
                          </div>
                        )}
                      </CardContent>
                    </Card>
                  </div>
                </div>
              </TabsContent>
            )}

            <TabsContent value="input" className="flex-1 mt-4 overflow-auto">
              <Card className="h-full">
                <CardHeader className="py-3">
                  <CardTitle className="text-base">Trace Input</CardTitle>
                </CardHeader>
                <CardContent>
                  {trace.input ? (
                    <JsonViewer data={trace.input} />
                  ) : (
                    <div className="text-sm text-muted-foreground p-4 text-center">
                      No input data
                    </div>
                  )}
                </CardContent>
              </Card>
            </TabsContent>

            <TabsContent value="output" className="flex-1 mt-4 overflow-auto">
              <Card className="h-full">
                <CardHeader className="py-3">
                  <CardTitle className="text-base">Trace Output</CardTitle>
                </CardHeader>
                <CardContent>
                  {trace.output ? (
                    <JsonViewer data={trace.output} />
                  ) : (
                    <div className="text-sm text-muted-foreground p-4 text-center">
                      No output data
                    </div>
                  )}
                </CardContent>
              </Card>
            </TabsContent>

            <TabsContent value="raw" className="flex-1 mt-4 overflow-auto">
              <Card className="h-full">
                <CardHeader className="py-3">
                  <CardTitle className="text-base">Raw Trace Data</CardTitle>
                </CardHeader>
                <CardContent>
                  <JsonViewer data={trace} expanded={false} />
                </CardContent>
              </Card>
            </TabsContent>
          </Tabs>
        </div>

        {/* Right side - Observation detail */}
        {selectedObservation && (
          <div className="w-[400px] flex-shrink-0">
            <ObservationDetail
              observation={selectedObservation}
              onClose={() => setSelectedObservation(null)}
            />
          </div>
        )}
      </div>
    </div>
  )
}

function getStatusVariant(status: string): 'success' | 'error' | 'info' | 'warning' | 'secondary' {
  switch (status) {
    case 'COMPLETED':
      return 'success'
    case 'ERROR':
      return 'error'
    case 'RUNNING':
      return 'info'
    case 'PENDING':
      return 'warning'
    default:
      return 'secondary'
  }
}
