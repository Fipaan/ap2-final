'use client'

import { useEffect, useState } from 'react'
import Cookies from 'js-cookie'
import { adminApi } from '@/lib/api'
import type { FandomApproval, ModerationAction } from '@/types'

export default function AdminPage() {
  const [adminToken, setAdminToken] = useState('')
  const [email, setEmail]           = useState('')
  const [password, setPassword]     = useState('')
  const [loginErr, setLoginErr]     = useState('')
  const [tab, setTab]               = useState<'approvals' | 'actions'>('approvals')
  const [approvals, setApprovals]   = useState<FandomApproval[]>([])
  const [actions, setActions]       = useState<ModerationAction[]>([])
  const [loading, setLoading]       = useState(false)
  const [msg, setMsg]               = useState('')

  useEffect(() => {
    const t = Cookies.get('admin_token')
    if (t) { setAdminToken(t); loadData(t) }
  }, [])

  const login = async () => {
    setLoginErr('')
    try {
      const data = await adminApi.login(email, password)
      const token = data.session.token
      Cookies.set('admin_token', token, { expires: 1 })
      setAdminToken(token)
      loadData(token)
    } catch (e: any) { setLoginErr(e.message || 'Login failed') }
  }

  const loadData = (token: string) => {
    setLoading(true)
    Promise.all([
      fetch('/api/admin/approvals', { headers: { Authorization: `Bearer ${token}` } })
        .then(r => r.json()).then(d => setApprovals(d.approvals || [])),
      fetch('/api/admin/moderation', { headers: { Authorization: `Bearer ${token}` } })
        .then(r => r.json()).then(d => setActions(d.actions || [])),
    ]).finally(() => setLoading(false))
  }

  const approve = async (fandomId: string) => {
    try {
      await fetch('/api/admin/approvals/approve', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${adminToken}` },
        body: JSON.stringify({ fandom_id: fandomId }),
      })
      setMsg('Approved!')
      loadData(adminToken)
    } catch { setMsg('Failed') }
  }

  const reject = async (fandomId: string) => {
    try {
      await fetch('/api/admin/approvals/reject', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${adminToken}` },
        body: JSON.stringify({ fandom_id: fandomId }),
      })
      setMsg('Rejected!')
      loadData(adminToken)
    } catch { setMsg('Failed') }
  }

  const logout = () => {
    Cookies.remove('admin_token')
    setAdminToken('')
    setApprovals([])
    setActions([])
  }

  if (!adminToken) {
    return (
      <div style={{ minHeight: '80vh', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: 20 }}>
        <div style={{ width: '100%', maxWidth: 380 }}>
          <h1 style={{ fontSize: 24, marginBottom: 6 }}>Admin Panel</h1>
          <p style={{ color: 'var(--text-muted)', fontSize: 13, marginBottom: 24 }}>Admin access only</p>
          {loginErr && <div className="error-box" style={{ marginBottom: 14 }}>{loginErr}</div>}
          <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            <div className="field">
              <label>Email</label>
              <input type="email" value={email} onChange={e => setEmail(e.target.value)} placeholder="admin@example.com" />
            </div>
            <div className="field">
              <label>Password</label>
              <input type="password" value={password} onChange={e => setPassword(e.target.value)}
                placeholder="••••••••" onKeyDown={e => e.key === 'Enter' && login()} />
            </div>
            <button className="btn btn-primary" onClick={login} style={{ width: '100%', padding: 11 }}>
              Login as Admin
            </button>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="container">
      <div className="page-header">
        <h1>Admin Panel</h1>
        <button className="btn btn-ghost btn-sm" onClick={logout}>Logout</button>
      </div>

      {msg && <div className="success-box" style={{ marginBottom: 16 }}>{msg}</div>}

      <div className="tabs">
        <button className={`tab ${tab === 'approvals' ? 'active' : ''}`} onClick={() => setTab('approvals')}>
          Fandom Approvals ({approvals.length})
        </button>
        <button className={`tab ${tab === 'actions' ? 'active' : ''}`} onClick={() => setTab('actions')}>
          Moderation Log ({actions.length})
        </button>
      </div>

      {loading && <div className="spinner" />}

      {!loading && tab === 'approvals' && (
        <>
          {approvals.length === 0 ? (
            <div className="empty"><h3>No pending approvals</h3></div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 10, paddingBottom: 40 }}>
              {approvals.map(a => (
                <div key={a.id} className="card" style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
                  <div style={{ flex: 1 }}>
                    <p style={{ fontWeight: 500 }}>Fandom ID: <code style={{ fontSize: 12, color: 'var(--accent)' }}>{a.fandom_id}</code></p>
                    <p style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 4 }}>
                      {new Date(a.created_at).toLocaleString()}
                    </p>
                  </div>
                  <span className={`badge ${a.approved ? 'badge-approved' : 'badge-pending'}`}>
                    {a.approved ? 'Approved' : 'Pending'}
                  </span>
                  {!a.approved && (
                    <div style={{ display: 'flex', gap: 8 }}>
                      <button className="btn btn-sm" style={{ background: 'rgba(74,222,128,.15)', color: 'var(--success)', border: '1px solid rgba(74,222,128,.3)' }}
                        onClick={() => approve(a.fandom_id)}>
                        Approve
                      </button>
                      <button className="btn btn-danger btn-sm" onClick={() => reject(a.fandom_id)}>
                        Reject
                      </button>
                    </div>
                  )}
                </div>
              ))}
            </div>
          )}
        </>
      )}

      {!loading && tab === 'actions' && (
        <>
          {actions.length === 0 ? (
            <div className="empty"><h3>No moderation actions</h3></div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 10, paddingBottom: 40 }}>
              {actions.map(a => (
                <div key={a.id} className="card">
                  <div style={{ display: 'flex', gap: 12, alignItems: 'flex-start' }}>
                    <span className="badge badge-pending">{a.target_type}</span>
                    <div>
                      <p style={{ fontSize: 14 }}>Target: <code style={{ fontSize: 12 }}>{a.target_id}</code></p>
                      <p style={{ fontSize: 13, color: 'var(--text-muted)', marginTop: 4 }}>{a.reason}</p>
                      <p style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 4 }}>
                        {new Date(a.created_at).toLocaleString()}
                      </p>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </>
      )}
    </div>
  )
}
