'use client'

import { useState } from 'react'
import { Copy, Check, Trash2, Key, Plus } from 'lucide-react'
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
import type { APIKey } from '@/lib/api'

interface APIKeysListProps {
  apiKeys: APIKey[]
  onCreateKey: () => void
  onRevokeKey: (key: APIKey) => void
}

export function APIKeysList({ apiKeys, onCreateKey, onRevokeKey }: APIKeysListProps) {
  const [copiedId, setCopiedId] = useState<string | null>(null)

  const copyToClipboard = async (text: string, id: string) => {
    await navigator.clipboard.writeText(text)
    setCopiedId(id)
    setTimeout(() => setCopiedId(null), 2000)
  }

  const activeKeys = apiKeys.filter((key) => !key.revoked_at)
  const revokedKeys = apiKeys.filter((key) => key.revoked_at)

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div className="text-sm text-muted-foreground">
          {activeKeys.length} active key{activeKeys.length !== 1 ? 's' : ''}
        </div>
        <Button size="sm" onClick={onCreateKey}>
          <Plus className="mr-2 h-3 w-3" />
          Create API Key
        </Button>
      </div>

      {apiKeys.length === 0 ? (
        <div className="flex flex-col items-center justify-center h-32 text-muted-foreground">
          <Key className="h-8 w-8 mb-2" />
          <div>No API keys yet</div>
          <div className="text-sm">Create an API key to access this project</div>
        </div>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Name</TableHead>
              <TableHead>Type</TableHead>
              <TableHead>Key</TableHead>
              <TableHead>Created</TableHead>
              <TableHead>Last Used</TableHead>
              <TableHead>Status</TableHead>
              <TableHead className="w-[100px]">Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {apiKeys.map((key) => (
              <TableRow key={key.id} className={key.revoked_at ? 'opacity-50' : ''}>
                <TableCell className="font-medium">{key.name}</TableCell>
                <TableCell>
                  <Badge variant={key.key_type === 'SECRET' ? 'secondary' : 'outline'}>
                    {key.key_type}
                  </Badge>
                </TableCell>
                <TableCell>
                  <div className="flex items-center gap-2">
                    <code className="text-xs bg-muted px-2 py-1 rounded">
                      {key.public_key.slice(0, 12)}...
                    </code>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="h-6 w-6"
                      onClick={() => copyToClipboard(key.public_key, key.id)}
                      disabled={!!key.revoked_at}
                    >
                      {copiedId === key.id ? (
                        <Check className="h-3 w-3 text-green-500" />
                      ) : (
                        <Copy className="h-3 w-3" />
                      )}
                    </Button>
                  </div>
                </TableCell>
                <TableCell className="text-muted-foreground text-sm">
                  {formatDate(key.created_at)}
                </TableCell>
                <TableCell className="text-muted-foreground text-sm">
                  {key.last_used_at ? formatDate(key.last_used_at) : 'Never'}
                </TableCell>
                <TableCell>
                  {key.revoked_at ? (
                    <Badge variant="error">Revoked</Badge>
                  ) : (
                    <Badge variant="success">Active</Badge>
                  )}
                </TableCell>
                <TableCell>
                  {!key.revoked_at && (
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => onRevokeKey(key)}
                    >
                      <Trash2 className="h-4 w-4 text-destructive" />
                    </Button>
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </div>
  )
}
