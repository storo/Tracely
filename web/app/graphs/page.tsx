'use client'

import { useState, useEffect, useCallback } from 'react'
import { ChevronLeft, ChevronRight } from 'lucide-react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { GraphTable } from '@/components/graphs/graph-table'
import { GraphFilters } from '@/components/graphs/graph-filters'
import { api, type GraphExecution, type GraphListFilter, type Project } from '@/lib/api'

const DEFAULT_LIMIT = 20

function GraphPagination({
  total,
  limit,
  offset,
  onOffsetChange,
}: {
  total: number
  limit: number
  offset: number
  onOffsetChange: (offset: number) => void
}) {
  const currentPage = Math.floor(offset / limit) + 1
  const totalPages = Math.ceil(total / limit)

  const canGoPrevious = offset > 0
  const canGoNext = offset + limit < total

  const handlePrevious = () => {
    if (canGoPrevious) {
      onOffsetChange(Math.max(0, offset - limit))
    }
  }

  const handleNext = () => {
    if (canGoNext) {
      onOffsetChange(offset + limit)
    }
  }

  if (total === 0) return null

  return (
    <div className="flex items-center justify-between border-t px-4 py-3">
      <div className="text-sm text-muted-foreground">
        Showing {offset + 1} to {Math.min(offset + limit, total)} of {total}{' '}
        graph executions
      </div>
      <div className="flex items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          onClick={handlePrevious}
          disabled={!canGoPrevious}
        >
          <ChevronLeft className="h-4 w-4" />
          Previous
        </Button>
        <span className="text-sm text-muted-foreground">
          Page {currentPage} of {totalPages}
        </span>
        <Button
          variant="outline"
          size="sm"
          onClick={handleNext}
          disabled={!canGoNext}
        >
          Next
          <ChevronRight className="h-4 w-4" />
        </Button>
      </div>
    </div>
  )
}

export default function GraphsPage() {
  const [graphs, setGraphs] = useState<GraphExecution[]>([])
  const [projects, setProjects] = useState<Project[]>([])
  const [total, setTotal] = useState(0)
  const [isLoading, setIsLoading] = useState(true)
  const [isLoadingProjects, setIsLoadingProjects] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [filters, setFilters] = useState<GraphListFilter>({
    limit: DEFAULT_LIMIT,
    offset: 0,
  })

  // Fetch projects for filter dropdown
  useEffect(() => {
    const fetchProjects = async () => {
      setIsLoadingProjects(true)
      try {
        const response = await api.listProjects(100)
        setProjects(response.data || [])
      } catch (err) {
        console.error('Failed to fetch projects:', err)
      } finally {
        setIsLoadingProjects(false)
      }
    }
    fetchProjects()
  }, [])

  const fetchGraphs = useCallback(async () => {
    setIsLoading(true)
    setError(null)

    try {
      const response = await api.listGraphs(filters)
      setGraphs(response.data || [])
      setTotal(response.total || 0)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch graph executions')
      setGraphs([])
      setTotal(0)
    } finally {
      setIsLoading(false)
    }
  }, [filters])

  useEffect(() => {
    fetchGraphs()
  }, [fetchGraphs])

  const handleFiltersChange = (newFilters: GraphListFilter) => {
    setFilters({ ...newFilters, limit: DEFAULT_LIMIT })
  }

  const handleOffsetChange = (offset: number) => {
    setFilters({ ...filters, offset })
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold">Graphs</h1>
          <p className="text-muted-foreground">
            Browse LangGraph executions across all projects
          </p>
        </div>
      </div>

      <Card>
        <CardHeader className="pb-4">
          <div className="flex flex-col gap-4">
            <CardTitle className="text-lg">All Graph Executions</CardTitle>
            <GraphFilters
              filters={filters}
              onFiltersChange={handleFiltersChange}
              projects={projects}
              isLoadingProjects={isLoadingProjects}
            />
          </div>
        </CardHeader>
        <CardContent className="p-0">
          {error ? (
            <div className="flex h-64 flex-col items-center justify-center gap-2 text-destructive">
              <div className="font-medium">Error loading graph executions</div>
              <div className="text-sm">{error}</div>
              <button
                onClick={fetchGraphs}
                className="mt-2 text-sm text-primary hover:underline"
              >
                Try again
              </button>
            </div>
          ) : (
            <>
              <GraphTable graphs={graphs} isLoading={isLoading} />
              <GraphPagination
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
