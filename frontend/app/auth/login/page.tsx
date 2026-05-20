'use client'

import Link from 'next/link'
import { useState } from 'react'
import { useRouter } from 'next/navigation'
import Cookies from 'js-cookie'
import { authApi } from '@/lib/api'

export default function LoginPage() {
  const router = useRouter()
  const [email, setEmail]       = useState('')
  const [password, setPassword] = useState('')
  const [error, setError]       = useState('')
  const [loading, setLoading]   = useState(false)

  const submit = async () => {
    if (!email || !password) return setError('All fields required')
    setLoading(true); setError('')
    try {
      const data = await authApi.login(email, password)
      Cookies.set('token', data.session.token, { expires: 3 })
      router.push('/fandoms')
    } catch (e: any) {
      setError(e.message || 'Invalid credentials')
    } finally { setLoading(false) }
  }

  return (
    <div style={{ minHeight: '80vh', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: 20 }}>
      <div style={{ width: '100%', maxWidth: 400 }}>
        <h1 style={{ fontSize: 26, marginBottom: 8 }}>Welcome back</h1>
        <p style={{ color: 'var(--text-muted)', fontSize: 14, marginBottom: 28 }}>
          Login to your account
        </p>

        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          {error && <div className="error-box">{error}</div>}

          <div className="field">
            <label>Email</label>
            <input
              type="email"
              value={email}
              onChange={e => setEmail(e.target.value)}
              placeholder="you@example.com"
              onKeyDown={e => e.key === 'Enter' && submit()}
            />
          </div>

          <div className="field">
            <label>Password</label>
            <input
              type="password"
              value={password}
              onChange={e => setPassword(e.target.value)}
              placeholder="••••••••"
              onKeyDown={e => e.key === 'Enter' && submit()}
            />
          </div>

          <button className="btn btn-primary" onClick={submit} disabled={loading}
            style={{ width: '100%', padding: '11px', fontSize: 15, marginTop: 4 }}>
            {loading ? 'Logging in…' : 'Login'}
          </button>

          <p style={{ textAlign: 'center', fontSize: 13, color: 'var(--text-muted)' }}>
            No account?{' '}
            <Link href="/auth/register" style={{ color: 'var(--accent)' }}>Register</Link>
          </p>
        </div>
      </div>
    </div>
  )
}
