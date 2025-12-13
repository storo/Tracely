'use client'

import { X, Clock, Cpu, Hash, Tag } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { JsonViewer } from '@/components/ui/json-viewer'
import { formatDate, formatDuration } from '@/lib/utils'
import type { Observation } from '@/lib/api'

interface ObservationDetailProps {
  observation: Observation
  onClose: () => void
}

export function ObservationDetail({ observation, onClose }: ObservationDetailProps) {
  const duration = observation.ended_at
    ? new Date(observation.ended_at).getTime() - new Date(observation.started_at).getTime()
    : null

  return (
    <Card className="h-full flex flex-col">
      <CardHeader className="flex-shrink-0 pb-3">
        <div className="flex items-start justify-between">
          <div className="space-y-1">
            <CardTitle className="text-lg">{observation.name}</CardTitle>
            <div className="flex items-center gap-2">
              <Badge variant={getStatusVariant(observation.status)}>
                {observation.status}
              </Badge>
              <Badge variant="outline">{observation.type}</Badge>
            </div>
          </div>
          <Button variant="ghost" size="icon" onClick={onClose}>
            <X className="h-4 w-4" />
          </Button>
        </div>
      </CardHeader>

      <CardContent className="flex-1 overflow-auto space-y-4">
        {/* Metadata */}
        <div className="grid grid-cols-2 gap-4 text-sm">
          <div className="flex items-center gap-2">
            <Hash className="h-4 w-4 text-muted-foreground" />
            <span className="text-muted-foreground">ID:</span>
            <code className="text-xs bg-muted px-1 rounded">
              {observation.id.slice(0, 8)}...
            </code>
          </div>
          <div className="flex items-center gap-2">
            <Clock className="h-4 w-4 text-muted-foreground" />
            <span className="text-muted-foreground">Duration:</span>
            <span className="font-mono">
              {duration !== null ? formatDuration(duration) : 'Running...'}
            </span>
          </div>
          <div className="flex items-center gap-2">
            <Tag className="h-4 w-4 text-muted-foreground" />
            <span className="text-muted-foreground">Started:</span>
            <span className="text-xs">{formatDate(observation.started_at)}</span>
          </div>
          {observation.ended_at && (
            <div className="flex items-center gap-2">
              <Tag className="h-4 w-4 text-muted-foreground" />
              <span className="text-muted-foreground">Ended:</span>
              <span className="text-xs">{formatDate(observation.ended_at)}</span>
            </div>
          )}
        </div>

        {/* Model info for generations */}
        {observation.type === 'GENERATION' && (
          <div className="rounded-md border p-3 space-y-2">
            <div className="flex items-center gap-2 text-sm font-medium">
              <Cpu className="h-4 w-4" />
              Model Information
            </div>
            <div className="grid grid-cols-2 gap-2 text-sm">
              {observation.model && (
                <div>
                  <span className="text-muted-foreground">Model: </span>
                  <code className="text-xs bg-muted px-1 rounded">{observation.model}</code>
                </div>
              )}
              {observation.prompt_tokens !== undefined && (
                <div>
                  <span className="text-muted-foreground">Prompt tokens: </span>
                  <span className="font-mono">{observation.prompt_tokens}</span>
                </div>
              )}
              {observation.completion_tokens !== undefined && (
                <div>
                  <span className="text-muted-foreground">Completion tokens: </span>
                  <span className="font-mono">{observation.completion_tokens}</span>
                </div>
              )}
              {observation.total_tokens !== undefined && (
                <div>
                  <span className="text-muted-foreground">Total tokens: </span>
                  <span className="font-mono font-medium">{observation.total_tokens}</span>
                </div>
              )}
            </div>
          </div>
        )}

        {/* Input/Output tabs */}
        <Tabs defaultValue="input" className="flex-1">
          <TabsList>
            <TabsTrigger value="input">Input</TabsTrigger>
            <TabsTrigger value="output">Output</TabsTrigger>
            {observation.metadata && Object.keys(observation.metadata).length > 0 && (
              <TabsTrigger value="metadata">Metadata</TabsTrigger>
            )}
            {observation.model_parameters &&
              Object.keys(observation.model_parameters).length > 0 && (
                <TabsTrigger value="params">Params</TabsTrigger>
              )}
          </TabsList>

          <TabsContent value="input" className="mt-2">
            {observation.input ? (
              <JsonViewer data={observation.input} />
            ) : (
              <div className="text-sm text-muted-foreground p-4 text-center">
                No input data
              </div>
            )}
          </TabsContent>

          <TabsContent value="output" className="mt-2">
            {observation.output ? (
              <JsonViewer data={observation.output} />
            ) : (
              <div className="text-sm text-muted-foreground p-4 text-center">
                No output data
              </div>
            )}
          </TabsContent>

          {observation.metadata && Object.keys(observation.metadata).length > 0 && (
            <TabsContent value="metadata" className="mt-2">
              <JsonViewer data={observation.metadata} />
            </TabsContent>
          )}

          {observation.model_parameters &&
            Object.keys(observation.model_parameters).length > 0 && (
              <TabsContent value="params" className="mt-2">
                <JsonViewer data={observation.model_parameters} />
              </TabsContent>
            )}
        </Tabs>
      </CardContent>
    </Card>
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
