'use client'

import { useState } from 'react'
import { ChevronRight, ChevronDown, Copy, Check } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Button } from './button'

interface JsonViewerProps {
  data: unknown
  expanded?: boolean
  className?: string
}

export function JsonViewer({ data, expanded = true, className }: JsonViewerProps) {
  const [copied, setCopied] = useState(false)

  const handleCopy = async () => {
    await navigator.clipboard.writeText(JSON.stringify(data, null, 2))
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  return (
    <div className={cn('relative rounded-md border bg-muted/50 p-4', className)}>
      <Button
        variant="ghost"
        size="icon"
        className="absolute right-2 top-2 h-8 w-8"
        onClick={handleCopy}
      >
        {copied ? (
          <Check className="h-4 w-4 text-green-500" />
        ) : (
          <Copy className="h-4 w-4" />
        )}
      </Button>
      <div className="overflow-auto font-mono text-sm">
        <JsonNode data={data} expanded={expanded} />
      </div>
    </div>
  )
}

interface JsonNodeProps {
  data: unknown
  expanded?: boolean
  depth?: number
}

function JsonNode({ data, expanded = true, depth = 0 }: JsonNodeProps) {
  const [isExpanded, setIsExpanded] = useState(expanded)

  if (data === null) {
    return <span className="text-muted-foreground">null</span>
  }

  if (typeof data === 'undefined') {
    return <span className="text-muted-foreground">undefined</span>
  }

  if (typeof data === 'boolean') {
    return <span className="text-blue-600 dark:text-blue-400">{data.toString()}</span>
  }

  if (typeof data === 'number') {
    return <span className="text-green-600 dark:text-green-400">{data}</span>
  }

  if (typeof data === 'string') {
    // Check if it's a long string
    if (data.length > 100) {
      return (
        <span className="text-amber-600 dark:text-amber-400">
          &quot;{data.slice(0, 100)}...&quot;
        </span>
      )
    }
    return <span className="text-amber-600 dark:text-amber-400">&quot;{data}&quot;</span>
  }

  if (Array.isArray(data)) {
    if (data.length === 0) {
      return <span className="text-muted-foreground">[]</span>
    }

    return (
      <span>
        <button
          onClick={() => setIsExpanded(!isExpanded)}
          className="inline-flex items-center hover:bg-muted rounded"
        >
          {isExpanded ? (
            <ChevronDown className="h-4 w-4" />
          ) : (
            <ChevronRight className="h-4 w-4" />
          )}
        </button>
        <span className="text-muted-foreground">[</span>
        {!isExpanded && (
          <span className="text-muted-foreground"> {data.length} items ]</span>
        )}
        {isExpanded && (
          <>
            <div className="ml-4">
              {data.map((item, index) => (
                <div key={index}>
                  <JsonNode data={item} expanded={depth < 2} depth={depth + 1} />
                  {index < data.length - 1 && <span className="text-muted-foreground">,</span>}
                </div>
              ))}
            </div>
            <span className="text-muted-foreground">]</span>
          </>
        )}
      </span>
    )
  }

  if (typeof data === 'object') {
    const entries = Object.entries(data as Record<string, unknown>)
    if (entries.length === 0) {
      return <span className="text-muted-foreground">{'{}'}</span>
    }

    return (
      <span>
        <button
          onClick={() => setIsExpanded(!isExpanded)}
          className="inline-flex items-center hover:bg-muted rounded"
        >
          {isExpanded ? (
            <ChevronDown className="h-4 w-4" />
          ) : (
            <ChevronRight className="h-4 w-4" />
          )}
        </button>
        <span className="text-muted-foreground">{'{'}</span>
        {!isExpanded && (
          <span className="text-muted-foreground"> {entries.length} keys {'}'}</span>
        )}
        {isExpanded && (
          <>
            <div className="ml-4">
              {entries.map(([key, value], index) => (
                <div key={key}>
                  <span className="text-purple-600 dark:text-purple-400">&quot;{key}&quot;</span>
                  <span className="text-muted-foreground">: </span>
                  <JsonNode data={value} expanded={depth < 1} depth={depth + 1} />
                  {index < entries.length - 1 && (
                    <span className="text-muted-foreground">,</span>
                  )}
                </div>
              ))}
            </div>
            <span className="text-muted-foreground">{'}'}</span>
          </>
        )}
      </span>
    )
  }

  return <span>{String(data)}</span>
}
