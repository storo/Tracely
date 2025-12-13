'use client'

import Link from 'next/link'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { formatDate, formatDuration } from '@/lib/utils'
import type { GraphExecution } from '@/lib/api'

interface GraphTableProps {
  graphs: GraphExecution[]
  isLoading?: boolean
}

function getStatusBadge(hasError: boolean) {
  if (hasError) {
    return <Badge variant="error">Error</Badge>
  }
  return <Badge variant="success">Success</Badge>
}

function getDuration(graph: GraphExecution): string {
  if (!graph.ended_at) {
    return 'Running...'
  }
  const start = new Date(graph.started_at).getTime()
  const end = new Date(graph.ended_at).getTime()
  return formatDuration(end - start)
}

export function GraphTable({ graphs, isLoading }: GraphTableProps) {
  if (isLoading) {
    return (
      <div className="flex h-64 items-center justify-center">
        <div className="text-muted-foreground">Loading graph executions...</div>
      </div>
    )
  }

  if (graphs.length === 0) {
    return (
      <div className="flex h-64 flex-col items-center justify-center gap-2">
        <div className="text-lg font-medium">No graph executions found</div>
        <div className="text-sm text-muted-foreground">
          Graph executions will appear here when LangGraph traces are recorded.
        </div>
      </div>
    )
  }

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Graph Name</TableHead>
          <TableHead>Status</TableHead>
          <TableHead>Duration</TableHead>
          <TableHead>Thread ID</TableHead>
          <TableHead>Started</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {graphs.map((graph) => (
          <TableRow key={graph.id}>
            <TableCell>
              <Link
                href={`/graphs/${graph.id}`}
                className="font-medium text-primary hover:underline"
              >
                {graph.graph_name}
              </Link>
              <div className="text-xs text-muted-foreground">
                <Link
                  href={`/traces/${graph.trace_id}`}
                  className="hover:underline"
                >
                  Trace: {graph.trace_id.slice(0, 8)}...
                </Link>
              </div>
            </TableCell>
            <TableCell>{getStatusBadge(!!graph.error)}</TableCell>
            <TableCell className="font-mono text-sm">
              {getDuration(graph)}
            </TableCell>
            <TableCell className="font-mono text-xs text-muted-foreground">
              {graph.thread_id ? `${graph.thread_id.slice(0, 12)}...` : '-'}
            </TableCell>
            <TableCell className="text-sm text-muted-foreground">
              {formatDate(graph.started_at)}
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}
