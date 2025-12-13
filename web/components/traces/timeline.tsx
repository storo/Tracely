'use client'

import { useState, useMemo } from 'react'
import { ChevronRight, ChevronDown, Clock, Cpu, Zap, MessageSquare } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Badge } from '@/components/ui/badge'
import { formatDuration } from '@/lib/utils'
import type { Observation } from '@/lib/api'

interface TimelineProps {
  observations: Observation[]
  traceStartTime: string
  traceEndTime?: string
  selectedId?: string
  onSelect: (observation: Observation) => void
}

interface TreeNode extends Observation {
  children: TreeNode[]
  depth: number
}

function buildTree(observations: Observation[]): TreeNode[] {
  const nodeMap = new Map<string, TreeNode>()
  const roots: TreeNode[] = []

  // Create nodes
  observations.forEach((obs) => {
    nodeMap.set(obs.id, { ...obs, children: [], depth: 0 })
  })

  // Build tree
  observations.forEach((obs) => {
    const node = nodeMap.get(obs.id)!
    if (obs.parent_id && nodeMap.has(obs.parent_id)) {
      const parent = nodeMap.get(obs.parent_id)!
      node.depth = parent.depth + 1
      parent.children.push(node)
    } else {
      roots.push(node)
    }
  })

  // Sort by start time
  const sortNodes = (nodes: TreeNode[]) => {
    nodes.sort((a, b) => new Date(a.started_at).getTime() - new Date(b.started_at).getTime())
    nodes.forEach((node) => sortNodes(node.children))
  }
  sortNodes(roots)

  return roots
}

export function Timeline({
  observations,
  traceStartTime,
  traceEndTime,
  selectedId,
  onSelect,
}: TimelineProps) {
  const [expandedIds, setExpandedIds] = useState<Set<string>>(new Set(observations.map((o) => o.id)))

  const tree = useMemo(() => buildTree(observations), [observations])

  const traceStart = new Date(traceStartTime).getTime()
  const traceEnd = traceEndTime
    ? new Date(traceEndTime).getTime()
    : Math.max(...observations.map((o) => new Date(o.ended_at || o.started_at).getTime()))
  const totalDuration = traceEnd - traceStart

  const toggleExpand = (id: string) => {
    setExpandedIds((prev) => {
      const next = new Set(prev)
      if (next.has(id)) {
        next.delete(id)
      } else {
        next.add(id)
      }
      return next
    })
  }

  const renderNode = (node: TreeNode) => {
    const hasChildren = node.children.length > 0
    const isExpanded = expandedIds.has(node.id)
    const isSelected = selectedId === node.id

    const startOffset = new Date(node.started_at).getTime() - traceStart
    const endTime = node.ended_at ? new Date(node.ended_at).getTime() : traceEnd
    const duration = endTime - new Date(node.started_at).getTime()

    const leftPercent = totalDuration > 0 ? (startOffset / totalDuration) * 100 : 0
    const widthPercent = totalDuration > 0 ? (duration / totalDuration) * 100 : 100

    return (
      <div key={node.id}>
        <div
          className={cn(
            'group flex items-center gap-2 py-1.5 px-2 hover:bg-muted/50 cursor-pointer rounded',
            isSelected && 'bg-muted'
          )}
          style={{ paddingLeft: `${node.depth * 20 + 8}px` }}
          onClick={() => onSelect(node)}
        >
          {/* Expand/collapse button */}
          <button
            className={cn(
              'p-0.5 rounded hover:bg-muted',
              !hasChildren && 'invisible'
            )}
            onClick={(e) => {
              e.stopPropagation()
              toggleExpand(node.id)
            }}
          >
            {isExpanded ? (
              <ChevronDown className="h-4 w-4" />
            ) : (
              <ChevronRight className="h-4 w-4" />
            )}
          </button>

          {/* Type icon */}
          <ObservationIcon type={node.type} />

          {/* Name */}
          <span className="flex-shrink-0 font-medium text-sm truncate max-w-[200px]">
            {node.name}
          </span>

          {/* Status badge */}
          <ObservationBadge status={node.status} type={node.type} />

          {/* Duration bar */}
          <div className="flex-1 h-6 relative mx-2">
            <div className="absolute inset-0 bg-muted/30 rounded" />
            <div
              className={cn(
                'absolute h-full rounded',
                getDurationBarColor(node.type, node.status)
              )}
              style={{
                left: `${leftPercent}%`,
                width: `${Math.max(widthPercent, 1)}%`,
              }}
            />
          </div>

          {/* Duration text */}
          <span className="flex-shrink-0 text-xs text-muted-foreground font-mono w-20 text-right">
            {formatDuration(duration)}
          </span>

          {/* Tokens (if generation) */}
          {node.type === 'GENERATION' && node.total_tokens && (
            <span className="flex-shrink-0 text-xs text-muted-foreground">
              {node.total_tokens} tokens
            </span>
          )}
        </div>

        {/* Children */}
        {hasChildren && isExpanded && (
          <div>{node.children.map(renderNode)}</div>
        )}
      </div>
    )
  }

  if (observations.length === 0) {
    return (
      <div className="flex items-center justify-center h-32 text-muted-foreground">
        No observations found
      </div>
    )
  }

  return (
    <div className="space-y-1">
      {tree.map(renderNode)}
    </div>
  )
}

function ObservationIcon({ type }: { type: string }) {
  switch (type) {
    case 'SPAN':
      return <Clock className="h-4 w-4 text-blue-500" />
    case 'GENERATION':
      return <Cpu className="h-4 w-4 text-purple-500" />
    case 'EVENT':
      return <Zap className="h-4 w-4 text-yellow-500" />
    default:
      return <MessageSquare className="h-4 w-4 text-gray-500" />
  }
}

function ObservationBadge({ status, type }: { status: string; type: string }) {
  let variant: 'success' | 'error' | 'info' | 'warning' | 'secondary' = 'secondary'

  if (status === 'COMPLETED') variant = 'success'
  else if (status === 'ERROR') variant = 'error'
  else if (status === 'RUNNING') variant = 'info'

  return (
    <Badge variant={variant} className="text-xs">
      {type}
    </Badge>
  )
}

function getDurationBarColor(type: string, status: string): string {
  if (status === 'ERROR') return 'bg-red-500/70'

  switch (type) {
    case 'SPAN':
      return 'bg-blue-500/70'
    case 'GENERATION':
      return 'bg-purple-500/70'
    case 'EVENT':
      return 'bg-yellow-500/70'
    default:
      return 'bg-gray-500/70'
  }
}
