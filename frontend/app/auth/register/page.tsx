'use client'

import Link from 'next/link'
import { useState } from 'react'
import { useRouter } from 'next/navigation'
import { authApi } from '@/lib/api'

export default function RegisterPage() {
  const router = useRouter()
  const [email, setEmail]       = useState('')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError]       = useState('')
  const [success, setSuccess]   = useState('')
  const [loading, setLoading]   = useState(false)

  const submit = async () => {
    if (!email || !username || !password) return setError('All fields required')
    setLoading(true); setError(''); setSuccess('')
    try {
      await authApi.register(email, username, password)
      setSuccess('Account created! Check your email to verify, then login.')
    } catch (e: any) {
      setError(e.message || 'Registration failed')
    } finally { setLoading(false) }
  }

  return (
    <div style={{ minHeight: '80vh', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: 20 }}>
      <div style={{ width: '100%', maxWidth: 400 }}>
        <h1 style={{ fontSize: 26, marginBottom: 8 }}>Create account</h1>
        <p style={{ color: 'var(--text-muted)', fontSize: 14, marginBottom: 28 }}>
          Join the fandom community
        </p>

        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          {error   && <div className="error-box">{error}</div>}
          {success && <div className="success-box">{success}</div>}

          <div className="field">
            <label>Email</label>
            <input type="email" value={email} onChange={e => setEmail(e.target.value)} placeholder="you@example.com" />
          </div>

          <div className="field">
            <label>Username</label>
            <input value={username} onChange={e => setUsername(e.target.value)} placeholder="cooluser123" />
          </div>

          <div className="field">
            <label>Password</label>
            <input type="password" value={password} onChange={e => setPassword(e.target.value)} placeholder="••••••••"
              onKeyDown={e => e.key === 'Enter' && submit()} />
          </div>

          <button className="btn btn-primary" onClick={submit} disabled={loading}
            style={{ width: '100%', padding: '11px', fontSize: 15, marginTop: 4 }}>
            {loading ? 'Creating account…' : 'Register'}
          </button>

          {success && (
            <button className="btn btn-ghost" onClick={() => router.push('/auth/login')}
              style={{ width: '100%' }}>
              Go to Login
            </button>
          )}

          <p style={{ textAlign: 'center', fontSize: 13, color: 'var(--text-muted)' }}>
            Have an account?{' '}
            <Link href="/auth/login" style={{ color: 'var(--accent)' }}>Login</Link>
          </p>
        </div>
      </div>
    </div>
  )
}
