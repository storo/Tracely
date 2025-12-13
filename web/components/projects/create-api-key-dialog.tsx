'use client'

import { useState } from 'react'
import { Copy, Check, AlertTriangle } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogBody,
  DialogFooter,
} from '@/components/ui/dialog'
import { api, type CreateAPIKeyResponse } from '@/lib/api'

interface CreateAPIKeyDialogProps {
  projectId: string
  open: boolean
  onOpenChange: (open: boolean) => void
  onSuccess: () => void
}

export function CreateAPIKeyDialog({
  projectId,
  open,
  onOpenChange,
  onSuccess,
}: CreateAPIKeyDialogProps) {
  const [step, setStep] = useState<'form' | 'result'>('form')
  const [name, setName] = useState('')
  const [keyType, setKeyType] = useState<'PUBLIC' | 'SECRET'>('PUBLIC')
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [createdKey, setCreatedKey] = useState<CreateAPIKeyResponse | null>(null)
  const [copied, setCopied] = useState(false)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()

    if (!name.trim()) {
      setError('Key name is required')
      return
    }

    setIsLoading(true)
    setError(null)

    try {
      const response = await api.createAPIKey(projectId, {
        name: name.trim(),
        key_type: keyType,
      })
      setCreatedKey(response)
      setStep('result')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create API key')
    } finally {
      setIsLoading(false)
    }
  }

  const handleClose = () => {
    setStep('form')
    setName('')
    setKeyType('PUBLIC')
    setError(null)
    setCreatedKey(null)
    setCopied(false)
    onOpenChange(false)
    if (step === 'result') {
      onSuccess()
    }
  }

  const copyKey = async () => {
    if (createdKey) {
      const keyToCopy = createdKey.secret_key || createdKey.public_key
      await navigator.clipboard.writeText(keyToCopy)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleClose}>
      <DialogContent onClose={handleClose} className="max-w-lg">
        {step === 'form' ? (
          <>
            <DialogHeader>
              <DialogTitle>Create API Key</DialogTitle>
              <DialogDescription>
                Create a new API key to access this project programmatically.
              </DialogDescription>
            </DialogHeader>
            <form onSubmit={handleSubmit}>
              <DialogBody>
                <div className="space-y-4">
                  <div className="space-y-2">
                    <label htmlFor="keyName" className="text-sm font-medium">
                      Name <span className="text-destructive">*</span>
                    </label>
                    <Input
                      id="keyName"
                      value={name}
                      onChange={(e) => setName(e.target.value)}
                      placeholder="Production API Key"
                      disabled={isLoading}
                    />
                  </div>
                  <div className="space-y-2">
                    <label htmlFor="keyType" className="text-sm font-medium">
                      Key Type
                    </label>
                    <Select
                      value={keyType}
                      onValueChange={(value) => setKeyType(value as 'PUBLIC' | 'SECRET')}
                      disabled={isLoading}
                    >
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="PUBLIC">Public (Write operations)</SelectItem>
                        <SelectItem value="SECRET">Secret (Read operations)</SelectItem>
                      </SelectContent>
                    </Select>
                    <p className="text-xs text-muted-foreground">
                      Public keys start with <code>pk_</code>, secret keys with <code>sk_</code>
                    </p>
                  </div>
                  {error && <div className="text-sm text-destructive">{error}</div>}
                </div>
              </DialogBody>
              <DialogFooter>
                <Button type="button" variant="outline" onClick={handleClose} disabled={isLoading}>
                  Cancel
                </Button>
                <Button type="submit" disabled={isLoading}>
                  {isLoading ? 'Creating...' : 'Create Key'}
                </Button>
              </DialogFooter>
            </form>
          </>
        ) : (
          <>
            <DialogHeader>
              <DialogTitle>API Key Created</DialogTitle>
              <DialogDescription>
                Your API key has been created successfully.
              </DialogDescription>
            </DialogHeader>
            <DialogBody>
              <div className="space-y-4">
                <div className="p-4 bg-yellow-500/10 border border-yellow-500/30 rounded-lg">
                  <div className="flex items-start gap-2">
                    <AlertTriangle className="h-5 w-5 text-yellow-500 flex-shrink-0 mt-0.5" />
                    <div>
                      <div className="font-medium text-yellow-500">Important</div>
                      <div className="text-sm text-muted-foreground">
                        {createdKey?.secret_key
                          ? 'This is your secret key. Copy it now - you will not be able to see it again!'
                          : 'Make sure to copy your API key now. You can view it again later.'}
                      </div>
                    </div>
                  </div>
                </div>

                <div className="space-y-2">
                  <div className="text-sm font-medium">Your API Key</div>
                  <div className="flex items-center gap-2">
                    <code className="flex-1 text-sm bg-muted px-3 py-2 rounded font-mono break-all">
                      {createdKey?.secret_key || createdKey?.public_key}
                    </code>
                    <Button variant="outline" size="icon" onClick={copyKey}>
                      {copied ? (
                        <Check className="h-4 w-4 text-green-500" />
                      ) : (
                        <Copy className="h-4 w-4" />
                      )}
                    </Button>
                  </div>
                </div>
              </div>
            </DialogBody>
            <DialogFooter>
              <Button onClick={handleClose}>Done</Button>
            </DialogFooter>
          </>
        )}
      </DialogContent>
    </Dialog>
  )
}
