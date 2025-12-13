'use client'

import { useState, useEffect, useCallback } from 'react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { TraceTable } from '@/components/traces/trace-table'
import { TraceFilters } from '@/components/traces/trace-filters'
import { Pagination } from '@/components/traces/pagination'
import { api, type Trace, type TraceFilter } from '@/lib/api'

const DEFAULT_LIMIT = 20

export default function TracesPage() {
  const [traces, setTraces] = useState<Trace[]>([])
  const [total, setTotal] = useState(0)
  const [isLoading, setIsLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [filters, setFilters] = useState<TraceFilter>({
    limit: DEFAULT_LIMIT,
    offset: 0,
  })

  const fetchTraces = useCallback(async () => {
    setIsLoading(true)
    setError(null)

    try {
      const response = await api.listTraces(filters)
      setTraces(response.data || [])
      setTotal(response.total || 0)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch traces')
      setTraces([])
      setTotal(0)
    } finally {
      setIsLoading(false)
    }
  }, [filters])

  useEffect(() => {
    fetchTraces()
  }, [fetchTraces])

  const handleFiltersChange = (newFilters: TraceFilter) => {
    setFilters({ ...newFilters, limit: DEFAULT_LIMIT })
  }

  const handleOffsetChange = (offset: number) => {
    setFilters({ ...filters, offset })
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">Traces</h1>
      </div>

      <Card>
        <CardHeader className="pb-4">
          <div className="flex items-center justify-between">
            <CardTitle className="text-lg">All Traces</CardTitle>
            <TraceFilters filters={filters} onFiltersChange={handleFiltersChange} />
          </div>
        </CardHeader>
        <CardContent className="p-0">
          {error ? (
            <div className="flex h-64 flex-col items-center justify-center gap-2 text-destructive">
              <div className="font-medium">Error loading traces</div>
              <div className="text-sm">{error}</div>
              <button
                onClick={fetchTraces}
                className="mt-2 text-sm text-primary hover:underline"
              >
                Try again
              </button>
            </div>
          ) : (
            <>
              <TraceTable traces={traces} isLoading={isLoading} />
              <Pagination
                total={total}
                limit={filters.limit || DEFAULT_LIMIT}
                offset={filters.offset || 0}
                onOffsetChange={handleOffsetChange}
              />
            </>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
