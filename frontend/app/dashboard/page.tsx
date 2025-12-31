'use client'

import { useEffect, useState } from 'react'
import { useRouter } from 'next/navigation'
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from '@/components/ui/card'
import { Button } from '@/components/ui/button'

interface User {
  id: string
  email: string
  username: string
  role: string
  tier: string
  points: number
  rank: number
  streak_count: number
}

export default function DashboardPage() {
  const router = useRouter()
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const token = localStorage.getItem('token')
    if (!token) {
      router.push('/login')
      return
    }

    fetch('http://localhost:8080/api/auth/me', {
      headers: {
        'Authorization': `Bearer ${token}`,
      },
    })
      .then(res => {
        if (!res.ok) {
          throw new Error('Unauthorized')
        }
        return res.json()
      })
      .then(data => {
        setUser(data)
        setLoading(false)
      })
      .catch(err => {
        console.error('Error fetching user:', err)
        localStorage.removeItem('token')
        router.push('/login')
      })
  }, [router])

  const handleLogout = () => {
    const token = localStorage.getItem('token')
    if (token) {
      fetch('http://localhost:8080/api/auth/logout', {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${token}`,
        },
      })
    }
    localStorage.removeItem('token')
    router.push('/login')
  }

  if (loading) {
    return (
      <div className="min-h-screen relative flex items-center justify-center">
        <div className="bg-gradient-mesh" />
        <div className="grid-overlay" />
        <div className="text-center relative z-10">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-blue mx-auto mb-4"></div>
          <p className="text-text-secondary">Loading...</p>
        </div>
      </div>
    )
  }

  if (!user) {
    return null
  }

  return (
    <div className="min-h-screen relative">
      <div className="bg-gradient-mesh" />
      <div className="grid-overlay" />
      
      <nav className="relative z-20 border-b border-bg-tertiary glass">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between items-center h-16">
            <div className="flex items-center">
              <h1 className="text-xl font-display font-bold gradient-text">
                GethukSec
              </h1>
            </div>
            <div className="flex items-center gap-4">
              <span className="text-sm text-text-secondary">{user.username}</span>
              <Button variant="ghost" size="sm" onClick={handleLogout}>
                Logout
              </Button>
            </div>
          </div>
        </div>
      </nav>

      <main className="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div className="mb-8">
          <h2 className="text-3xl font-display font-bold mb-2">Welcome back, {user.username}!</h2>
          <p className="text-text-secondary">Continue your cybersecurity journey</p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">Points</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="text-3xl font-bold text-primary-blue">{user.points}</div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="text-lg">Rank</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="text-3xl font-bold text-accent-cyan">#{user.rank || 'N/A'}</div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="text-lg">Streak</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="text-3xl font-bold text-accent-cyan">{user.streak_count} days</div>
            </CardContent>
          </Card>
        </div>

        <Card>
          <CardHeader>
            <CardTitle>Profile Information</CardTitle>
            <CardDescription>Your account details</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              <div>
                <label className="text-sm font-medium text-text-muted">Email</label>
                <p className="text-text-primary">{user.email}</p>
              </div>
              <div>
                <label className="text-sm font-medium text-text-muted">Username</label>
                <p className="text-text-primary">{user.username}</p>
              </div>
              <div>
                <label className="text-sm font-medium text-text-muted">Tier</label>
                <p className="text-text-primary capitalize">{user.tier}</p>
              </div>
              <div>
                <label className="text-sm font-medium text-text-muted">Role</label>
                <p className="text-text-primary capitalize">{user.role}</p>
              </div>
            </div>
          </CardContent>
        </Card>
      </main>
    </div>
  )
}

