'use client'

import { useRouter } from 'next/navigation'
import { Trash2, Eye, Key } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatDate } from '@/lib/utils'
import type { Project } from '@/lib/api'

interface ProjectTableProps {
  projects: Project[]
  onDelete: (project: Project) => void
}

export function ProjectTable({ projects, onDelete }: ProjectTableProps) {
  const router = useRouter()

  if (projects.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center h-64 text-muted-foreground">
        <div className="text-lg font-medium">No projects yet</div>
        <div className="text-sm mt-1">Create your first project to get started</div>
      </div>
    )
  }

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>Name</TableHead>
          <TableHead>Description</TableHead>
          <TableHead>API Keys</TableHead>
          <TableHead>Created</TableHead>
          <TableHead className="w-[100px]">Actions</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {projects.map((project) => (
          <TableRow
            key={project.id}
            className="cursor-pointer"
            onClick={() => router.push(`/projects/${project.id}`)}
          >
            <TableCell className="font-medium">{project.name}</TableCell>
            <TableCell className="text-muted-foreground">
              {project.description || '-'}
            </TableCell>
            <TableCell>
              <div className="flex items-center gap-1">
                <Key className="h-3 w-3 text-muted-foreground" />
                <span>{project.api_keys?.length || 0}</span>
              </div>
            </TableCell>
            <TableCell className="text-muted-foreground">
              {formatDate(project.created_at)}
            </TableCell>
            <TableCell>
              <div className="flex items-center gap-1" onClick={(e) => e.stopPropagation()}>
                <Button
                  variant="ghost"
                  size="icon"
                  onClick={() => router.push(`/projects/${project.id}`)}
                >
                  <Eye className="h-4 w-4" />
                </Button>
                <Button
                  variant="ghost"
                  size="icon"
                  onClick={() => onDelete(project)}
                >
                  <Trash2 className="h-4 w-4 text-destructive" />
                </Button>
              </div>
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}
