'use client'

import { useMemo } from 'react'
import { cn } from '@/lib/utils'
import { Badge } from '@/components/ui/badge'
import type { GraphExecution, NodeExecution, EdgeTransition } from '@/lib/api'

interface GraphViewProps {
  execution: GraphExecution
  selectedNodeId?: string
  onNodeSelect?: (node: NodeExecution) => void
}

interface NodePosition {
  x: number
  y: number
  node: NodeExecution
}

export function GraphView({ execution, selectedNodeId, onNodeSelect }: GraphViewProps) {
  const { nodePositions, edges } = useMemo(() => {
    const nodes = execution.node_executions || []
    const transitions = execution.edge_transitions || []

    // Build adjacency list
    const adjacency = new Map<string, string[]>()
    const inDegree = new Map<string, number>()

    nodes.forEach((n) => {
      adjacency.set(n.node_name, [])
      inDegree.set(n.node_name, 0)
    })

    transitions.forEach((t) => {
      const targets = adjacency.get(t.source) || []
      targets.push(t.target)
      adjacency.set(t.source, targets)
      inDegree.set(t.target, (inDegree.get(t.target) || 0) + 1)
    })

    // Topological sort for layering
    const layers: string[][] = []
    const remaining = new Set(nodes.map((n) => n.node_name))
    const currentInDegree = new Map(inDegree)

    while (remaining.size > 0) {
      const layer: string[] = []
      remaining.forEach((name) => {
        if ((currentInDegree.get(name) || 0) === 0) {
          layer.push(name)
        }
      })

      if (layer.length === 0) {
        // Cycle detected, just add remaining nodes
        layer.push(...remaining)
        remaining.clear()
      } else {
        layer.forEach((name) => {
          remaining.delete(name)
          const targets = adjacency.get(name) || []
          targets.forEach((target) => {
            currentInDegree.set(target, (currentInDegree.get(target) || 0) - 1)
          })
        })
      }

      layers.push(layer)
    }

    // Calculate positions
    const nodeMap = new Map(nodes.map((n) => [n.node_name, n]))
    const positions: NodePosition[] = []
    const nodeWidth = 160
    const nodeHeight = 60
    const horizontalGap = 80
    const verticalGap = 100

    layers.forEach((layer, layerIndex) => {
      const layerWidth = layer.length * nodeWidth + (layer.length - 1) * horizontalGap
      const startX = (600 - layerWidth) / 2

      layer.forEach((nodeName, nodeIndex) => {
        const node = nodeMap.get(nodeName)
        if (node) {
          positions.push({
            x: startX + nodeIndex * (nodeWidth + horizontalGap),
            y: 40 + layerIndex * (nodeHeight + verticalGap),
            node,
          })
        }
      })
    })

    // Create edge paths
    const positionMap = new Map(positions.map((p) => [p.node.node_name, p]))
    const edgePaths = transitions.map((t) => {
      const source = positionMap.get(t.source)
      const target = positionMap.get(t.target)
      if (!source || !target) return null

      const startX = source.x + nodeWidth / 2
      const startY = source.y + nodeHeight
      const endX = target.x + nodeWidth / 2
      const endY = target.y

      return {
        transition: t,
        path: `M ${startX} ${startY} C ${startX} ${startY + 40}, ${endX} ${endY - 40}, ${endX} ${endY}`,
        labelX: (startX + endX) / 2,
        labelY: (startY + endY) / 2,
      }
    }).filter(Boolean) as { transition: EdgeTransition; path: string; labelX: number; labelY: number }[]

    return { nodePositions: positions, edges: edgePaths }
  }, [execution])

  const svgHeight = Math.max(400, nodePositions.reduce((max, p) => Math.max(max, p.y + 100), 0))

  return (
    <div className="w-full overflow-auto">
      <svg width="600" height={svgHeight} className="mx-auto">
        <defs>
          <marker
            id="arrowhead"
            markerWidth="10"
            markerHeight="7"
            refX="9"
            refY="3.5"
            orient="auto"
          >
            <polygon points="0 0, 10 3.5, 0 7" className="fill-muted-foreground" />
          </marker>
        </defs>

        {/* Edges */}
        {edges.map((edge, i) => (
          <g key={i}>
            <path
              d={edge.path}
              fill="none"
              className="stroke-muted-foreground"
              strokeWidth="2"
              markerEnd="url(#arrowhead)"
            />
            {edge.transition.condition_result && (
              <text
                x={edge.labelX}
                y={edge.labelY}
                textAnchor="middle"
                className="fill-muted-foreground text-xs"
              >
                {edge.transition.condition_result}
              </text>
            )}
          </g>
        ))}

        {/* Nodes */}
        {nodePositions.map((pos) => {
          const isSelected = selectedNodeId === pos.node.id
          const hasError = !!pos.node.error

          return (
            <g
              key={pos.node.id}
              transform={`translate(${pos.x}, ${pos.y})`}
              className="cursor-pointer"
              onClick={() => onNodeSelect?.(pos.node)}
            >
              <rect
                width="160"
                height="60"
                rx="8"
                className={cn(
                  'fill-background stroke-2',
                  isSelected ? 'stroke-primary' : hasError ? 'stroke-destructive' : 'stroke-border'
                )}
              />
              <text
                x="80"
                y="25"
                textAnchor="middle"
                className="fill-foreground text-sm font-medium"
              >
                {pos.node.node_name.length > 18
                  ? pos.node.node_name.slice(0, 18) + '...'
                  : pos.node.node_name}
              </text>
              <text
                x="80"
                y="45"
                textAnchor="middle"
                className={cn(
                  'text-xs',
                  hasError ? 'fill-destructive' : 'fill-muted-foreground'
                )}
              >
                {hasError ? 'Error' : pos.node.ended_at ? 'Completed' : 'Running'}
              </text>
            </g>
          )
        })}
      </svg>

      {/* Graph info */}
      <div className="mt-4 flex items-center justify-center gap-4 text-sm text-muted-foreground">
        <div className="flex items-center gap-2">
          <Badge variant="outline">{execution.graph_name}</Badge>
        </div>
        <div>Thread: <code className="text-xs bg-muted px-1 rounded">{execution.thread_id.slice(0, 8)}...</code></div>
        {execution.error && (
          <Badge variant="error">Error</Badge>
        )}
      </div>
    </div>
  )
}
