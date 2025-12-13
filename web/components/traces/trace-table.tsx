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
import type { Trace } from '@/lib/api'

interface TraceTableProps {
  traces: Trace[]
  isLoading?: boolean
}

function getStatusBadge(status: string) {
  switch (status) {
    case 'COMPLETED':
      return <Badge variant="success">Completed</Badge>
    case 'RUNNING':
      return <Badge variant="info">Running</Badge>
    case 'ERROR':
      return <Badge variant="error">Error</Badge>
    case 'PENDING':
      return <Badge variant="warning">Pending</Badge>
    default:
      return <Badge variant="secondary">{status}</Badge>
  }
}

function getDuration(trace: Trace): string {
  if (!trace.ended_at) {
    return 'Running...'
  }
  const start = new Date(trace.started_at).getTime()
  const end = new Date(trace.ended_at).getTime()
  return formatDuration(end - start)
}

export function TraceTable({ traces, isLoading }: TraceTableProps) {
  if (isLoading) {
    return (
      <div className="flex h-64 items-center justify-center">
        <div className="text-muted-foreground">Loading traces...</div>
      </div>
    )
  }

  if (traces.length === 0) {
    return (
      <div className="flex h-64 flex-col items-center justify-center gap-2">
        <div className="text-lg font-medium">No traces found</div>
        <div className="text-sm text-muted-foreground">
          Traces will appear here when you start sending data.
        </div>
      </div>
    )
  }

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Name</TableHead>
          <TableHead>Status</TableHead>
          <TableHead>Duration</TableHead>
          <TableHead>Tags</TableHead>
          <TableHead>Started</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {traces.map((trace) => (
          <TableRow key={trace.id}>
            <TableCell>
              <Link
                href={`/traces/${trace.id}/`}
                className="font-medium text-primary hover:underline"
              >
                {trace.name || trace.id.slice(0, 8)}
              </Link>
              <div className="text-xs text-muted-foreground">
                {trace.id.slice(0, 8)}...
              </div>
            </TableCell>
            <TableCell>{getStatusBadge(trace.status)}</TableCell>
            <TableCell className="font-mono text-sm">
              {getDuration(trace)}
            </TableCell>
            <TableCell>
              <div className="flex flex-wrap gap-1">
                {trace.tags?.slice(0, 3).map((tag) => (
                  <Badge key={tag} variant="outline" className="text-xs">
                    {tag}
                  </Badge>
                ))}
                {trace.tags && trace.tags.length > 3 && (
                  <Badge variant="outline" className="text-xs">
                    +{trace.tags.length - 3}
                  </Badge>
                )}
              </div>
            </TableCell>
            <TableCell className="text-sm text-muted-foreground">
              {formatDate(trace.started_at)}
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}
