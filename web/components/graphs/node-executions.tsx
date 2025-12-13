'use client'

import { useState } from 'react'
import { ChevronRight, ChevronDown, Clock, AlertCircle, ArrowRight } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { JsonViewer } from '@/components/ui/json-viewer'
import { formatDate, formatDuration } from '@/lib/utils'
import type { NodeExecution, StateDelta } from '@/lib/api'

interface NodeExecutionsProps {
  nodes: NodeExecution[]
  selectedId?: string
  onSelect?: (node: NodeExecution) => void
}

export function NodeExecutions({ nodes, selectedId, onSelect }: NodeExecutionsProps) {
  const [expandedId, setExpandedId] = useState<string | null>(null)

  // Sort by start time
  const sortedNodes = [...nodes].sort(
    (a, b) => new Date(a.started_at).getTime() - new Date(b.started_at).getTime()
  )

  if (nodes.length === 0) {
    return (
      <div className="flex items-center justify-center h-32 text-muted-foreground">
        No node executions available
      </div>
    )
  }

  return (
    <div className="space-y-2">
      {sortedNodes.map((node) => {
        const isSelected = selectedId === node.id
        const isExpanded = expandedId === node.id
        const hasError = !!node.error

        const duration = node.ended_at
          ? new Date(node.ended_at).getTime() - new Date(node.started_at).getTime()
          : null

        return (
          <div
            key={node.id}
            className={cn(
              'border rounded-lg transition-colors',
              isSelected ? 'border-primary' : 'border-border',
              hasError && 'border-destructive'
            )}
          >
            <div
              className={cn(
                'flex items-center gap-3 p-3 cursor-pointer',
                isSelected ? 'bg-muted' : 'hover:bg-muted/50'
              )}
              onClick={() => {
                onSelect?.(node)
                setExpandedId(isExpanded ? null : node.id)
              }}
            >
              <button className="p-0.5 rounded hover:bg-muted">
                {isExpanded ? (
                  <ChevronDown className="h-4 w-4" />
                ) : (
                  <ChevronRight className="h-4 w-4" />
                )}
              </button>

              <div className="flex-1 min-w-0">
                <div className="flex items-center gap-2">
                  <span className="font-medium text-sm truncate">{node.node_name}</span>
                  <Badge variant={hasError ? 'error' : node.ended_at ? 'success' : 'info'}>
                    {hasError ? 'Error' : node.ended_at ? 'Completed' : 'Running'}
                  </Badge>
                </div>

                <div className="flex items-center gap-4 mt-1 text-xs text-muted-foreground">
                  <div className="flex items-center gap-1">
                    <Clock className="h-3 w-3" />
                    {duration !== null ? formatDuration(duration) : 'Running...'}
                  </div>
                  {node.state_deltas && node.state_deltas.length > 0 && (
                    <div className="flex items-center gap-1">
                      <ArrowRight className="h-3 w-3" />
                      {node.state_deltas.length} state change{node.state_deltas.length !== 1 ? 's' : ''}
                    </div>
                  )}
                </div>
              </div>

              {hasError && <AlertCircle className="h-4 w-4 text-destructive flex-shrink-0" />}
            </div>

            {/* Expanded details */}
            {isExpanded && (
              <div className="border-t p-3">
                {hasError && (
                  <div className="mb-3 p-2 bg-destructive/10 text-destructive text-sm rounded">
                    {node.error}
                  </div>
                )}

                <Tabs defaultValue="input">
                  <TabsList>
                    <TabsTrigger value="input">Input State</TabsTrigger>
                    <TabsTrigger value="output">Output State</TabsTrigger>
                    {node.state_deltas && node.state_deltas.length > 0 && (
                      <TabsTrigger value="deltas">State Deltas</TabsTrigger>
                    )}
                  </TabsList>

                  <TabsContent value="input" className="mt-2">
                    {node.input_state ? (
                      <JsonViewer data={node.input_state} expanded={false} />
                    ) : (
                      <div className="text-sm text-muted-foreground p-4 text-center">
                        No input state
                      </div>
                    )}
                  </TabsContent>

                  <TabsContent value="output" className="mt-2">
                    {node.output_state ? (
                      <JsonViewer data={node.output_state} expanded={false} />
                    ) : (
                      <div className="text-sm text-muted-foreground p-4 text-center">
                        No output state
                      </div>
                    )}
                  </TabsContent>

                  {node.state_deltas && node.state_deltas.length > 0 && (
                    <TabsContent value="deltas" className="mt-2">
                      <StateDeltasList deltas={node.state_deltas} />
                    </TabsContent>
                  )}
                </Tabs>

                <div className="mt-3 text-xs text-muted-foreground">
                  Started: {formatDate(node.started_at)}
                  {node.ended_at && ` | Ended: ${formatDate(node.ended_at)}`}
                </div>
              </div>
            )}
          </div>
        )
      })}
    </div>
  )
}

function StateDeltasList({ deltas }: { deltas: StateDelta[] }) {
  return (
    <div className="space-y-2">
      {deltas.map((delta, index) => (
        <Card key={index}>
          <CardHeader className="py-2">
            <div className="flex items-center gap-2">
              <Badge variant="outline" className="text-xs">
                {delta.operation}
              </Badge>
              <code className="text-sm font-medium">{delta.key}</code>
            </div>
          </CardHeader>
          <CardContent className="py-2">
            <div className="grid grid-cols-2 gap-4">
              <div>
                <div className="text-xs text-muted-foreground mb-1">Old Value</div>
                {delta.old_value !== undefined ? (
                  <JsonViewer data={delta.old_value} expanded={false} />
                ) : (
                  <span className="text-xs text-muted-foreground italic">undefined</span>
                )}
              </div>
              <div>
                <div className="text-xs text-muted-foreground mb-1">New Value</div>
                <JsonViewer data={delta.new_value} expanded={false} />
              </div>
            </div>
          </CardContent>
        </Card>
      ))}
    </div>
  )
}
