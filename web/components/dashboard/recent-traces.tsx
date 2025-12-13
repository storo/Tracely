'use client'

import Link from 'next/link'
import { Badge } from '@/components/ui/badge'
import { type Trace } from '@/lib/api'
import { formatDate, formatDuration } from '@/lib/utils'

interface RecentTracesProps {
  traces: Trace[]
  isLoading: boolean
}

function getStatusVariant(status: string) {
  switch (status) {
    case 'COMPLETED':
      return 'success'
    case 'RUNNING':
      return 'info'
    case 'ERROR':
      return 'destructive'
    case 'PENDING':
      return 'warning'
    default:
      return 'secondary'
  }
}

export function RecentTraces({ traces, isLoading }: RecentTracesProps) {
  if (isLoading) {
    return (
      <div className="space-y-3">
        {[...Array(5)].map((_, i) => (
          <div key={i} className="flex items-center justify-between rounded-lg border p-3">
            <div className="space-y-2">
              <div className="h-4 w-32 animate-pulse rounded bg-muted" />
              <div className="h-3 w-24 animate-pulse rounded bg-muted" />
            </div>
            <div className="h-5 w-20 animate-pulse rounded bg-muted" />
          </div>
        ))}
      </div>
    )
  }

  if (traces.length === 0) {
    return (
      <div className="flex h-32 items-center justify-center text-sm text-muted-foreground">
        No traces yet. Start sending data to see activity here.
      </div>
    )
  }

  return (
    <div className="space-y-2">
      {traces.map((trace) => {
        const duration =
          trace.ended_at && trace.started_at
            ? new Date(trace.ended_at).getTime() - new Date(trace.started_at).getTime()
            : null

        return (
          <Link
            key={trace.id}
            href={`/traces/${trace.id}/`}
            className="flex items-center justify-between rounded-lg border p-3 transition-colors hover:bg-muted/50"
          >
            <div className="min-w-0 flex-1">
              <div className="flex items-center gap-2">
                <span className="truncate font-medium">{trace.name}</span>
                <Badge variant={getStatusVariant(trace.status)} className="shrink-0">
                  {trace.status}
                </Badge>
              </div>
              <div className="flex items-center gap-2 text-xs text-muted-foreground">
                <span>{formatDate(trace.started_at)}</span>
                {duration !== null && (
                  <>
                    <span>•</span>
                    <span>{formatDuration(duration)}</span>
                  </>
                )}
              </div>
            </div>
          </Link>
        )
      })}
    </div>
  )
}
