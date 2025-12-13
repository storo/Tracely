'use client'

import { Activity, Layers, AlertTriangle, Coins } from 'lucide-react'
import { Card, CardContent } from '@/components/ui/card'
import { type ProjectStats } from '@/lib/api'
import { formatDuration } from '@/lib/utils'

interface StatsCardsProps {
  stats: ProjectStats | null
  isLoading: boolean
}

export function StatsCards({ stats, isLoading }: StatsCardsProps) {
  const cards = [
    {
      title: 'Total Traces',
      value: stats?.trace_count ?? 0,
      icon: Activity,
      color: 'text-blue-500',
      format: (v: number) => v.toLocaleString(),
    },
    {
      title: 'Observations',
      value: stats?.observation_count ?? 0,
      icon: Layers,
      color: 'text-green-500',
      format: (v: number) => v.toLocaleString(),
    },
    {
      title: 'Error Rate',
      value: stats?.error_rate ?? 0,
      icon: AlertTriangle,
      color: stats && stats.error_rate > 5 ? 'text-red-500' : 'text-yellow-500',
      format: (v: number) => `${v.toFixed(1)}%`,
    },
    {
      title: 'Tokens Used',
      value: stats?.tokens_used ?? 0,
      icon: Coins,
      color: 'text-purple-500',
      format: (v: number) => {
        if (v >= 1000000) return `${(v / 1000000).toFixed(1)}M`
        if (v >= 1000) return `${(v / 1000).toFixed(1)}K`
        return v.toLocaleString()
      },
    },
  ]

  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {cards.map((card) => (
        <Card key={card.title}>
          <CardContent className="p-6">
            <div className="flex items-center justify-between">
              <div>
                {isLoading ? (
                  <div className="h-8 w-16 animate-pulse rounded bg-muted" />
                ) : (
                  <div className="text-2xl font-bold">{card.format(card.value)}</div>
                )}
                <p className="text-sm text-muted-foreground">{card.title}</p>
              </div>
              <card.icon className={`h-8 w-8 ${card.color}`} />
            </div>
            {card.title === 'Error Rate' && stats && stats.error_count > 0 && (
              <p className="mt-2 text-xs text-muted-foreground">
                {stats.error_count} error{stats.error_count !== 1 ? 's' : ''} total
              </p>
            )}
            {card.title === 'Total Traces' && stats && stats.avg_duration_ms > 0 && (
              <p className="mt-2 text-xs text-muted-foreground">
                Avg: {formatDuration(stats.avg_duration_ms)}
              </p>
            )}
          </CardContent>
        </Card>
      ))}
    </div>
  )
}
