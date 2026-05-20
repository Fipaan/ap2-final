'use client'

import Link from 'next/link'
import { useEffect, useState } from 'react'
import Cookies from 'js-cookie'
import { fandomApi } from '@/lib/api'
import type { Fandom } from '@/types'

export default function FandomsPage() {
  const [fandoms, setFandoms]   = useState<Fandom[]>([])
  const [total, setTotal]       = useState(0)
  const [loading, setLoading]   = useState(true)
  const [showModal, setShowModal] = useState(false)
  const [name, setName]         = useState('')
  const [desc, setDesc]         = useState('')
  const [error, setError]       = useState('')
  const [saving, setSaving]     = useState(false)

  const load = () => {
    setLoading(true)
    fandomApi.list(1, 50)
      .then(d => { setFandoms(d.fandoms || []); setTotal(d.total || 0) })
      .catch(() => {})
      .finally(() => setLoading(false))
  }

  useEffect(() => { load() }, [])

  const create = async () => {
    if (!name.trim()) return setError('Name is required')
    setSaving(true); setError('')
    try {
      await fandomApi.create(name.trim(), desc.trim(), '')
      setShowModal(false); setName(''); setDesc(''); load()
    } catch (e: any) {
      setError(e.message || 'Failed to create')
    } finally { setSaving(false) }
  }

  const isLoggedIn = !!Cookies.get('token')

  return (
    <div className="container">
      <div className="page-header">
        <div>
          <h1>Fandoms</h1>
          <p style={{ color: 'var(--text-muted)', marginTop: 4, fontSize: 14 }}>
            {total} communities
          </p>
        </div>
        {isLoggedIn && (
          <button className="btn btn-primary" onClick={() => setShowModal(true)}>
            + Create Fandom
          </button>
        )}
      </div>

      {loading ? (
        <div className="spinner" />
      ) : fandoms.length === 0 ? (
        <div className="empty">
          <h3>No fandoms yet</h3>
          <p>Create the first one!</p>
        </div>
      ) : (
        <div className="grid-3" style={{ paddingBottom: 40 }}>
          {fandoms.map(f => (
            <Link key={f.id} href={`/fandoms/${f.id}`}>
              <div className="card" style={{ cursor: 'pointer', height: '100%' }}>
                <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', marginBottom: 10 }}>
                  <h3 style={{ fontSize: 16 }}>{f.name}</h3>
                  <span className={`badge ${f.approved ? 'badge-approved' : 'badge-pending'}`}>
                    {f.approved ? 'Active' : 'Pending'}
                  </span>
                </div>
                <p style={{ color: 'var(--text-muted)', fontSize: 13, lineHeight: 1.5 }}>
                  {f.description || 'No description provided'}
                </p>
                <p style={{ color: 'var(--text-muted)', fontSize: 11, marginTop: 12 }}>
                  {new Date(f.created_at).toLocaleDateString()}
                </p>
              </div>
            </Link>
          ))}
        </div>
      )}

      {showModal && (
        <div className="modal-backdrop" onClick={e => e.target === e.currentTarget && setShowModal(false)}>
          <div className="modal">
            <h2>Create Fandom</h2>
            {error && <div className="error-box">{error}</div>}
            <div className="field">
              <label>Name *</label>
              <input value={name} onChange={e => setName(e.target.value)} placeholder="e.g. Naruto" />
            </div>
            <div className="field">
              <label>Description</label>
              <textarea value={desc} onChange={e => setDesc(e.target.value)} placeholder="What is this fandom about?" />
            </div>
            <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end' }}>
              <button className="btn btn-ghost" onClick={() => setShowModal(false)}>Cancel</button>
              <button className="btn btn-primary" onClick={create} disabled={saving}>
                {saving ? 'Creating…' : 'Create'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
