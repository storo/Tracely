'use client'

import { useState, useEffect, useCallback } from 'react'
import Link from 'next/link'
import { ArrowRight } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { StatsCards } from '@/components/dashboard/stats-cards'
import { RecentTraces } from '@/components/dashboard/recent-traces'
import { ProjectSelector } from '@/components/dashboard/project-selector'
import { api, type Project, type Trace, type ProjectStats } from '@/lib/api'

export default function Dashboard() {
  const [projects, setProjects] = useState<Project[]>([])
  const [selectedProjectId, setSelectedProjectId] = useState<string | null>(null)
  const [stats, setStats] = useState<ProjectStats | null>(null)
  const [recentTraces, setRecentTraces] = useState<Trace[]>([])
  const [isLoadingProjects, setIsLoadingProjects] = useState(true)
  const [isLoadingStats, setIsLoadingStats] = useState(false)
  const [isLoadingTraces, setIsLoadingTraces] = useState(false)

  // Fetch projects on mount
  useEffect(() => {
    const fetchProjects = async () => {
      setIsLoadingProjects(true)
      try {
        const response = await api.listProjects(100)
        setProjects(response.data || [])
        // Select first project by default
        if (response.data && response.data.length > 0) {
          setSelectedProjectId(response.data[0].id)
        }
      } catch (err) {
        console.error('Failed to fetch projects:', err)
      } finally {
        setIsLoadingProjects(false)
      }
    }
    fetchProjects()
  }, [])

  // Fetch stats and traces when project changes
  const fetchProjectData = useCallback(async (projectId: string) => {
    setIsLoadingStats(true)
    setIsLoadingTraces(true)

    try {
      const [statsResponse, tracesResponse] = await Promise.all([
        api.getProjectStats(projectId),
        api.listTraces({ project_id: projectId, limit: 5 }),
      ])
      setStats(statsResponse)
      setRecentTraces(tracesResponse.data || [])
    } catch (err) {
      console.error('Failed to fetch project data:', err)
      setStats(null)
      setRecentTraces([])
    } finally {
      setIsLoadingStats(false)
      setIsLoadingTraces(false)
    }
  }, [])

  useEffect(() => {
    if (selectedProjectId) {
      fetchProjectData(selectedProjectId)
    }
  }, [selectedProjectId, fetchProjectData])

  const handleProjectSelect = (id: string) => {
    setSelectedProjectId(id)
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold">Dashboard</h1>
          <p className="text-muted-foreground">
            Overview of your LLM observability metrics
          </p>
        </div>
        <ProjectSelector
          projects={projects}
          selectedId={selectedProjectId}
          onSelect={handleProjectSelect}
          isLoading={isLoadingProjects}
        />
      </div>

      {/* Stats Cards */}
      <StatsCards stats={stats} isLoading={isLoadingStats} />

      {/* Recent Traces */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between pb-2">
          <CardTitle className="text-lg">Recent Traces</CardTitle>
          <Link href="/traces/">
            <Button variant="ghost" size="sm">
              View All
              <ArrowRight className="ml-2 h-4 w-4" />
            </Button>
          </Link>
        </CardHeader>
        <CardContent>
          <RecentTraces traces={recentTraces} isLoading={isLoadingTraces} />
        </CardContent>
      </Card>

      {/* Quick Actions */}
      {projects.length === 0 && !isLoadingProjects && (
        <Card>
          <CardContent className="flex flex-col items-center justify-center py-8">
            <h3 className="text-lg font-medium">Get Started</h3>
            <p className="mt-1 text-sm text-muted-foreground">
              Create a project to start tracking your LLM applications
            </p>
            <Link href="/projects/" className="mt-4">
              <Button>Create Project</Button>
            </Link>
          </CardContent>
        </Card>
      )}
    </div>
  )
}
