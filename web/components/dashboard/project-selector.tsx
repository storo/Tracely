'use client'

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { type Project } from '@/lib/api'

interface ProjectSelectorProps {
  projects: Project[]
  selectedId: string | null
  onSelect: (id: string) => void
  isLoading?: boolean
}

export function ProjectSelector({
  projects,
  selectedId,
  onSelect,
  isLoading,
}: ProjectSelectorProps) {
  if (isLoading) {
    return (
      <div className="h-10 w-[200px] animate-pulse rounded-md bg-muted" />
    )
  }

  if (projects.length === 0) {
    return (
      <div className="text-sm text-muted-foreground">
        No projects. Create one to get started.
      </div>
    )
  }

  return (
    <Select value={selectedId ?? undefined} onValueChange={onSelect}>
      <SelectTrigger className="w-[200px]">
        <SelectValue placeholder="Select a project" />
      </SelectTrigger>
      <SelectContent>
        {projects.map((project) => (
          <SelectItem key={project.id} value={project.id}>
            {project.name}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
