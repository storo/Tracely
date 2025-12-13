'use client'

import { useState } from 'react'
import { ChevronRight, ChevronDown, GitBranch, Clock } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { JsonViewer } from '@/components/ui/json-viewer'
import { formatDate } from '@/lib/utils'
import type { Checkpoint } from '@/lib/api'

interface CheckpointsTimelineProps {
  checkpoints: Checkpoint[]
  selectedId?: string
  onSelect?: (checkpoint: Checkpoint) => void
}

export function CheckpointsTimeline({ checkpoints, selectedId, onSelect }: CheckpointsTimelineProps) {
  const [expandedId, setExpandedId] = useState<string | null>(null)

  // Sort by step number
  const sortedCheckpoints = [...checkpoints].sort((a, b) => a.step_number - b.step_number)

  if (checkpoints.length === 0) {
    return (
      <div className="flex items-center justify-center h-32 text-muted-foreground">
        No checkpoints available
      </div>
    )
  }

  return (
    <div className="space-y-2">
      {sortedCheckpoints.map((checkpoint, index) => {
        const isSelected = selectedId === checkpoint.id
        const isExpanded = expandedId === checkpoint.id
        const isLast = index === sortedCheckpoints.length - 1

        return (
          <div key={checkpoint.id} className="relative">
            {/* Connection line */}
            {!isLast && (
              <div className="absolute left-4 top-10 w-0.5 h-full bg-border" />
            )}

            <div
              className={cn(
                'flex items-start gap-3 p-3 rounded-lg cursor-pointer transition-colors',
                isSelected ? 'bg-muted' : 'hover:bg-muted/50'
              )}
              onClick={() => onSelect?.(checkpoint)}
            >
              {/* Step indicator */}
              <div className={cn(
                'flex-shrink-0 w-8 h-8 rounded-full flex items-center justify-center text-sm font-medium z-10',
                isSelected ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground'
              )}>
                {checkpoint.step_number}
              </div>

              {/* Content */}
              <div className="flex-1 min-w-0">
                <div className="flex items-center gap-2">
                  <button
                    className="p-0.5 rounded hover:bg-muted"
                    onClick={(e) => {
                      e.stopPropagation()
                      setExpandedId(isExpanded ? null : checkpoint.id)
                    }}
                  >
                    {isExpanded ? (
                      <ChevronDown className="h-4 w-4" />
                    ) : (
                      <ChevronRight className="h-4 w-4" />
                    )}
                  </button>

                  <span className="font-medium text-sm">Step {checkpoint.step_number}</span>

                  {checkpoint.parent_id && (
                    <Badge variant="outline" className="text-xs">
                      <GitBranch className="h-3 w-3 mr-1" />
                      Branch
                    </Badge>
                  )}
                </div>

                <div className="flex items-center gap-2 mt-1 text-xs text-muted-foreground">
                  <Clock className="h-3 w-3" />
                  {formatDate(checkpoint.created_at)}
                </div>

                <div className="text-xs text-muted-foreground mt-1">
                  State keys: {Object.keys(checkpoint.state).length}
                </div>

                {/* Expanded state view */}
                {isExpanded && (
                  <div className="mt-3">
                    <Card>
                      <CardHeader className="py-2">
                        <CardTitle className="text-sm">State at Step {checkpoint.step_number}</CardTitle>
                      </CardHeader>
                      <CardContent className="py-2">
                        <JsonViewer data={checkpoint.state} expanded={false} />
                      </CardContent>
                    </Card>

                    {checkpoint.metadata && Object.keys(checkpoint.metadata).length > 0 && (
                      <Card className="mt-2">
                        <CardHeader className="py-2">
                          <CardTitle className="text-sm">Metadata</CardTitle>
                        </CardHeader>
                        <CardContent className="py-2">
                          <JsonViewer data={checkpoint.metadata} expanded={false} />
                        </CardContent>
                      </Card>
                    )}
                  </div>
                )}
              </div>
            </div>
          </div>
        )
      })}
    </div>
  )
}
