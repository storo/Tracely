'use client'

import { useState, useEffect } from 'react'
import { Moon, Sun, Key } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

export function Header() {
  const [isDark, setIsDark] = useState(false)
  const [showApiKeyInput, setShowApiKeyInput] = useState(false)
  const [apiKey, setApiKey] = useState('')

  useEffect(() => {
    // Check system preference
    const isDarkMode = document.documentElement.classList.contains('dark')
    setIsDark(isDarkMode)

    // Load saved API key
    const savedKey = api.getAPIKey()
    if (savedKey) {
      setApiKey(savedKey)
    }
  }, [])

  const toggleTheme = () => {
    const newIsDark = !isDark
    setIsDark(newIsDark)
    if (newIsDark) {
      document.documentElement.classList.add('dark')
      localStorage.setItem('theme', 'dark')
    } else {
      document.documentElement.classList.remove('dark')
      localStorage.setItem('theme', 'light')
    }
  }

  const handleApiKeySubmit = () => {
    if (apiKey.trim()) {
      api.setAPIKey(apiKey.trim())
      setShowApiKeyInput(false)
    }
  }

  return (
    <header className="flex h-16 items-center justify-between border-b bg-card px-6">
      <div className="flex items-center gap-4">
        <h1 className="text-lg font-semibold">LLM Observability</h1>
      </div>

      <div className="flex items-center gap-2">
        {showApiKeyInput ? (
          <div className="flex items-center gap-2">
            <Input
              type="password"
              placeholder="Enter API Key"
              value={apiKey}
              onChange={(e) => setApiKey(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && handleApiKeySubmit()}
              className="w-64"
            />
            <Button size="sm" onClick={handleApiKeySubmit}>
              Save
            </Button>
            <Button
              size="sm"
              variant="ghost"
              onClick={() => setShowApiKeyInput(false)}
            >
              Cancel
            </Button>
          </div>
        ) : (
          <Button
            variant="ghost"
            size="icon"
            onClick={() => setShowApiKeyInput(true)}
            title={api.getAPIKey() ? 'API Key configured' : 'Set API Key'}
          >
            <Key
              className={`h-5 w-5 ${api.getAPIKey() ? 'text-green-500' : ''}`}
            />
          </Button>
        )}

        <Button variant="ghost" size="icon" onClick={toggleTheme}>
          {isDark ? (
            <Sun className="h-5 w-5" />
          ) : (
            <Moon className="h-5 w-5" />
          )}
        </Button>
      </div>
    </header>
  )
}
