'use client'

import { useState, useEffect } from 'react'
import { Key, Moon, Sun, Info, Check } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

export default function SettingsPage() {
  const [apiKey, setApiKey] = useState('')
  const [savedApiKey, setSavedApiKey] = useState<string | null>(null)
  const [isSaved, setIsSaved] = useState(false)
  const [theme, setTheme] = useState<'light' | 'dark' | 'system'>('system')

  useEffect(() => {
    // Load saved API key
    const key = api.getAPIKey()
    if (key) {
      setSavedApiKey(key)
      setApiKey(key)
    }

    // Load theme preference
    if (typeof window !== 'undefined') {
      const savedTheme = localStorage.getItem('theme') as 'light' | 'dark' | 'system' | null
      if (savedTheme) {
        setTheme(savedTheme)
      }
    }
  }, [])

  const handleSaveApiKey = () => {
    if (apiKey.trim()) {
      api.setAPIKey(apiKey.trim())
      setSavedApiKey(apiKey.trim())
      setIsSaved(true)
      setTimeout(() => setIsSaved(false), 2000)
    }
  }

  const handleClearApiKey = () => {
    api.clearAPIKey()
    setApiKey('')
    setSavedApiKey(null)
  }

  const handleThemeChange = (newTheme: 'light' | 'dark' | 'system') => {
    setTheme(newTheme)
    if (typeof window !== 'undefined') {
      localStorage.setItem('theme', newTheme)

      // Apply theme
      const root = document.documentElement
      if (newTheme === 'dark') {
        root.classList.add('dark')
      } else if (newTheme === 'light') {
        root.classList.remove('dark')
      } else {
        // System preference
        if (window.matchMedia('(prefers-color-scheme: dark)').matches) {
          root.classList.add('dark')
        } else {
          root.classList.remove('dark')
        }
      }
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">Settings</h1>
        <p className="text-muted-foreground">
          Configure your Tracely dashboard preferences
        </p>
      </div>

      {/* API Key Configuration */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Key className="h-5 w-5" />
            API Key
          </CardTitle>
          <CardDescription>
            Configure your API key for authenticating with the Tracely backend
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex gap-2">
            <Input
              type="password"
              placeholder="Enter your API key"
              value={apiKey}
              onChange={(e) => setApiKey(e.target.value)}
              className="flex-1"
            />
            <Button onClick={handleSaveApiKey} disabled={!apiKey.trim()}>
              {isSaved ? (
                <>
                  <Check className="mr-2 h-4 w-4" />
                  Saved
                </>
              ) : (
                'Save'
              )}
            </Button>
          </div>
          {savedApiKey && (
            <div className="flex items-center justify-between rounded-lg bg-muted p-3">
              <div>
                <p className="text-sm font-medium">Current API Key</p>
                <p className="font-mono text-xs text-muted-foreground">
                  {savedApiKey.substring(0, 8)}...{savedApiKey.substring(savedApiKey.length - 4)}
                </p>
              </div>
              <Button variant="outline" size="sm" onClick={handleClearApiKey}>
                Clear
              </Button>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Theme Configuration */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            {theme === 'dark' ? <Moon className="h-5 w-5" /> : <Sun className="h-5 w-5" />}
            Appearance
          </CardTitle>
          <CardDescription>
            Choose your preferred color scheme
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="flex gap-2">
            <Button
              variant={theme === 'light' ? 'default' : 'outline'}
              onClick={() => handleThemeChange('light')}
            >
              <Sun className="mr-2 h-4 w-4" />
              Light
            </Button>
            <Button
              variant={theme === 'dark' ? 'default' : 'outline'}
              onClick={() => handleThemeChange('dark')}
            >
              <Moon className="mr-2 h-4 w-4" />
              Dark
            </Button>
            <Button
              variant={theme === 'system' ? 'default' : 'outline'}
              onClick={() => handleThemeChange('system')}
            >
              System
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* About */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Info className="h-5 w-5" />
            About Tracely
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-2">
          <div className="grid grid-cols-2 gap-4 text-sm">
            <div>
              <p className="font-medium">Version</p>
              <p className="text-muted-foreground">0.1.0</p>
            </div>
            <div>
              <p className="font-medium">License</p>
              <p className="text-muted-foreground">Open Source</p>
            </div>
          </div>
          <p className="mt-4 text-sm text-muted-foreground">
            Tracely is a self-hosted LLM observability platform with native LangGraph support.
            Track traces, observations, and metrics from your AI applications.
          </p>
        </CardContent>
      </Card>
    </div>
  )
}
