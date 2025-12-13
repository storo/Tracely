'use client'

import { useState } from 'react'
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogAction,
  AlertDialogCancel,
} from '@/components/ui/alert-dialog'
import { api, type APIKey } from '@/lib/api'

interface RevokeAPIKeyDialogProps {
  projectId: string
  apiKey: APIKey | null
  open: boolean
  onOpenChange: (open: boolean) => void
  onSuccess: () => void
}

export function RevokeAPIKeyDialog({
  projectId,
  apiKey,
  open,
  onOpenChange,
  onSuccess,
}: RevokeAPIKeyDialogProps) {
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const handleRevoke = async () => {
    if (!apiKey) return

    setIsLoading(true)
    setError(null)

    try {
      await api.revokeAPIKey(projectId, apiKey.id)
      onOpenChange(false)
      onSuccess()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to revoke API key')
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Revoke API Key</AlertDialogTitle>
          <AlertDialogDescription>
            Are you sure you want to revoke <strong>{apiKey?.name}</strong>? This action cannot be undone.
            Any applications using this key will no longer be able to access the API.
          </AlertDialogDescription>
        </AlertDialogHeader>
        {error && (
          <div className="text-sm text-destructive mt-2">{error}</div>
        )}
        <AlertDialogFooter>
          <AlertDialogCancel onClick={() => onOpenChange(false)} disabled={isLoading}>
            Cancel
          </AlertDialogCancel>
          <AlertDialogAction
            onClick={handleRevoke}
            variant="destructive"
            disabled={isLoading}
          >
            {isLoading ? 'Revoking...' : 'Revoke Key'}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
