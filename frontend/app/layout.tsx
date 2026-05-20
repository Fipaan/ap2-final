'use client'

import './globals.css'
import Link from 'next/link'
import { useEffect, useState } from 'react'
import Cookies from 'js-cookie'

function Navbar() {
  const [user, setUser] = useState<{ username: string } | null>(null)

  useEffect(() => {
    const token = Cookies.get('token')
    if (!token) return
    fetch('/api/auth/me', { headers: { Authorization: `Bearer ${token}` } })
      .then(r => r.json())
      .then(d => { if (d.user) setUser(d.user) })
      .catch(() => {})
  }, [])

  const logout = () => {
    const token = Cookies.get('token')
    if (token) fetch('/api/auth/logout', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ token }) })
    Cookies.remove('token')
    setUser(null)
    window.location.href = '/'
  }

  return (
    <nav style={{
      background: 'var(--surface)',
      borderBottom: '1px solid var(--border)',
      position: 'sticky', top: 0, zIndex: 50,
    }}>
      <div className="container" style={{ display: 'flex', alignItems: 'center', height: 58, gap: 24 }}>
        <Link href="/" style={{ fontFamily: 'Syne, sans-serif', fontWeight: 800, fontSize: 20, letterSpacing: '-0.5px' }}>
          <span style={{ color: 'var(--accent)' }}>fan</span>dom
        </Link>

        <Link href="/fandoms" style={{ color: 'var(--text-muted)', fontSize: 14, fontWeight: 500 }}
          onMouseEnter={e => (e.currentTarget.style.color = 'var(--text)')}
          onMouseLeave={e => (e.currentTarget.style.color = 'var(--text-muted)')}>
          Fandoms
        </Link>

        <div style={{ marginLeft: 'auto', display: 'flex', alignItems: 'center', gap: 12 }}>
          {user ? (
            <>
              <span style={{ fontSize: 13, color: 'var(--text-muted)' }}>
                @{user.username}
              </span>
              <button className="btn btn-ghost btn-sm" onClick={logout}>Logout</button>
            </>
          ) : (
            <>
              <Link href="/auth/login">
                <button className="btn btn-ghost btn-sm">Login</button>
              </Link>
              <Link href="/auth/register">
                <button className="btn btn-primary btn-sm">Register</button>
              </Link>
            </>
          )}
        </div>
      </div>
    </nav>
  )
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <head>
        <title>Fandom Forum</title>
        <meta name="viewport" content="width=device-width, initial-scale=1" />
      </head>
      <body>
        <Navbar />
        <main>{children}</main>
      </body>
    </html>
  )
}
