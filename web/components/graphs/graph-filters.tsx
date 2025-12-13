'use client'

import { useState } from 'react'
import { Search, X } from 'lucide-react'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { GraphListFilter, Project } from '@/lib/api'

interface GraphFiltersProps {
  filters: GraphListFilter
  onFiltersChange: (filters: GraphListFilter) => void
  projects: Project[]
  isLoadingProjects?: boolean
}

export function GraphFilters({
  filters,
  onFiltersChange,
  projects,
  isLoadingProjects,
}: GraphFiltersProps) {
  const [search, setSearch] = useState(filters.graph_name || '')

  const handleSearchSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    onFiltersChange({ ...filters, graph_name: search || undefined, offset: 0 })
  }

  const handleProjectChange = (projectId: string) => {
    onFiltersChange({
      ...filters,
      project_id: projectId === 'all' ? undefined : projectId,
      offset: 0,
    })
  }

  const handleErrorFilterChange = (value: string) => {
    let hasError: boolean | undefined
    if (value === 'errors') {
      hasError = true
    } else if (value === 'success') {
      hasError = false
    }
    onFiltersChange({
      ...filters,
      has_error: hasError,
      offset: 0,
    })
  }

  const handleClearFilters = () => {
    setSearch('')
    onFiltersChange({ limit: filters.limit })
  }

  const hasActiveFilters = filters.graph_name || filters.project_id || filters.has_error !== undefined

  return (
    <div className="flex flex-wrap items-center gap-4">
      {/* Search */}
      <form onSubmit={handleSearchSubmit} className="flex gap-2">
        <div className="relative">
          <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            placeholder="Search graph name..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="w-64 pl-9"
          />
        </div>
        <Button type="submit" variant="secondary">
          Search
        </Button>
      </form>

      {/* Project Filter */}
      <Select
        value={filters.project_id || 'all'}
        onValueChange={handleProjectChange}
        disabled={isLoadingProjects}
      >
        <SelectTrigger className="w-48">
          <SelectValue placeholder="All Projects" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">All Projects</SelectItem>
          {projects.map((project) => (
            <SelectItem key={project.id} value={project.id}>
              {project.name}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

      {/* Error Filter */}
      <Select
        value={
          filters.has_error === true
            ? 'errors'
            : filters.has_error === false
            ? 'success'
            : 'all'
        }
        onValueChange={handleErrorFilterChange}
      >
        <SelectTrigger className="w-36">
          <SelectValue placeholder="Status" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">All Status</SelectItem>
          <SelectItem value="success">Success</SelectItem>
          <SelectItem value="errors">Errors Only</SelectItem>
        </SelectContent>
      </Select>

      {/* Clear Filters */}
      {hasActiveFilters && (
        <Button
          variant="ghost"
          size="sm"
          onClick={handleClearFilters}
          className="text-muted-foreground"
        >
          <X className="mr-1 h-4 w-4" />
          Clear filters
        </Button>
      )}
    </div>
  )
}
