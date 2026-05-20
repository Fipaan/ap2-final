'use client'

import Link from 'next/link'
import { useEffect, useState } from 'react'
import { useParams } from 'next/navigation'
import Cookies from 'js-cookie'
import { fandomApi, threadApi, groupApi } from '@/lib/api'
import type { Fandom, Thread, Group } from '@/types'

export default function FandomPage() {
  const { id } = useParams<{ id: string }>()
  const [fandom, setFandom]     = useState<Fandom | null>(null)
  const [threads, setThreads]   = useState<Thread[]>([])
  const [groups, setGroups]     = useState<Group[]>([])
  const [tab, setTab]           = useState<'threads' | 'groups'>('threads')
  const [loading, setLoading]   = useState(true)

  // thread modal
  const [showThread, setShowThread]   = useState(false)
  const [threadTitle, setThreadTitle] = useState('')
  const [threadErr, setThreadErr]     = useState('')

  // group modal
  const [showGroup, setShowGroup]   = useState(false)
  const [groupName, setGroupName]   = useState('')
  const [groupDesc, setGroupDesc]   = useState('')
  const [groupErr, setGroupErr]     = useState('')

  const isLoggedIn = !!Cookies.get('token')

  useEffect(() => {
    if (!id) return
    Promise.all([
      fandomApi.get(id).then(d => setFandom(d.fandom)),
      threadApi.list(id).then(d => setThreads(d.threads || [])),
      groupApi.list(id).then(d => setGroups(d.groups || [])),
    ]).finally(() => setLoading(false))
  }, [id])

  const createThread = async () => {
    if (!threadTitle.trim()) return setThreadErr('Title is required')
    setThreadErr('')
    try {
      await threadApi.create(id, threadTitle.trim())
      setShowThread(false); setThreadTitle('')
      threadApi.list(id).then(d => setThreads(d.threads || []))
    } catch (e: any) { setThreadErr(e.message) }
  }

  const createGroup = async () => {
    if (!groupName.trim()) return setGroupErr('Name is required')
    setGroupErr('')
    try {
      await groupApi.create(id, groupName.trim(), groupDesc.trim())
      setShowGroup(false); setGroupName(''); setGroupDesc('')
      groupApi.list(id).then(d => setGroups(d.groups || []))
    } catch (e: any) { setGroupErr(e.message) }
  }

  if (loading) return <div className="container"><div className="spinner" /></div>
  if (!fandom) return <div className="container"><div className="empty"><h3>Fandom not found</h3></div></div>

  return (
    <div className="container">
      <div style={{ padding: '32px 0 24px' }}>
        <Link href="/fandoms" style={{ color: 'var(--text-muted)', fontSize: 13 }}>← Fandoms</Link>
        <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', marginTop: 16, flexWrap: 'wrap', gap: 12 }}>
          <div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 6 }}>
              <h1 style={{ fontSize: 30 }}>{fandom.name}</h1>
              <span className={`badge ${fandom.approved ? 'badge-approved' : 'badge-pending'}`}>
                {fandom.approved ? 'Active' : 'Pending Approval'}
              </span>
            </div>
            <p style={{ color: 'var(--text-muted)', fontSize: 14 }}>{fandom.description}</p>
          </div>
        </div>
      </div>

      <div className="tabs">
        <button className={`tab ${tab === 'threads' ? 'active' : ''}`} onClick={() => setTab('threads')}>
          Threads ({threads.length})
        </button>
        <button className={`tab ${tab === 'groups' ? 'active' : ''}`} onClick={() => setTab('groups')}>
          Groups ({groups.length})
        </button>
      </div>

      {tab === 'threads' && (
        <>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
            <h2 style={{ fontSize: 18 }}>Threads</h2>
            {isLoggedIn && (
              <button className="btn btn-primary btn-sm" onClick={() => setShowThread(true)}>+ New Thread</button>
            )}
          </div>
          {threads.length === 0 ? (
            <div className="empty"><h3>No threads yet</h3><p>Start the first discussion!</p></div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8, paddingBottom: 40 }}>
              {threads.map(t => (
                <Link key={t.id} href={`/fandoms/${id}/threads/${t.id}`}>
                  <div className="card" style={{ cursor: 'pointer', padding: '14px 18px', display: 'flex', alignItems: 'center', gap: 12 }}>
                    {t.pinned && <span className="badge badge-pin">Pinned</span>}
                    <div style={{ flex: 1 }}>
                      <p style={{ fontWeight: 500, fontSize: 15 }}>{t.title}</p>
                      <p style={{ color: 'var(--text-muted)', fontSize: 12, marginTop: 2 }}>
                        {new Date(t.created_at).toLocaleDateString()}
                      </p>
                    </div>
                    <span style={{ color: 'var(--text-muted)', fontSize: 18 }}>›</span>
                  </div>
                </Link>
              ))}
            </div>
          )}
        </>
      )}

      {tab === 'groups' && (
        <>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
            <h2 style={{ fontSize: 18 }}>Groups</h2>
            {isLoggedIn && (
              <button className="btn btn-primary btn-sm" onClick={() => setShowGroup(true)}>+ New Group</button>
            )}
          </div>
          {groups.length === 0 ? (
            <div className="empty"><h3>No groups yet</h3><p>Create a group for this fandom!</p></div>
          ) : (
            <div className="grid-2" style={{ paddingBottom: 40 }}>
              {groups.map(g => (
                <div key={g.id} className="card">
                  <h3 style={{ fontSize: 15, marginBottom: 6 }}>{g.name}</h3>
                  <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>{g.description || 'No description'}</p>
                  <p style={{ color: 'var(--text-muted)', fontSize: 11, marginTop: 10 }}>
                    Created {new Date(g.created_at).toLocaleDateString()}
                  </p>
                </div>
              ))}
            </div>
          )}
        </>
      )}

      {/* Thread modal */}
      {showThread && (
        <div className="modal-backdrop" onClick={e => e.target === e.currentTarget && setShowThread(false)}>
          <div className="modal">
            <h2>New Thread</h2>
            {threadErr && <div className="error-box">{threadErr}</div>}
            <div className="field">
              <label>Title *</label>
              <input value={threadTitle} onChange={e => setThreadTitle(e.target.value)} placeholder="Thread title" />
            </div>
            <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end' }}>
              <button className="btn btn-ghost" onClick={() => setShowThread(false)}>Cancel</button>
              <button className="btn btn-primary" onClick={createThread}>Create</button>
            </div>
          </div>
        </div>
      )}

      {/* Group modal */}
      {showGroup && (
        <div className="modal-backdrop" onClick={e => e.target === e.currentTarget && setShowGroup(false)}>
          <div className="modal">
            <h2>New Group</h2>
            {groupErr && <div className="error-box">{groupErr}</div>}
            <div className="field">
              <label>Name *</label>
              <input value={groupName} onChange={e => setGroupName(e.target.value)} placeholder="Group name" />
            </div>
            <div className="field">
              <label>Description</label>
              <textarea value={groupDesc} onChange={e => setGroupDesc(e.target.value)} placeholder="What is this group about?" />
            </div>
            <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end' }}>
              <button className="btn btn-ghost" onClick={() => setShowGroup(false)}>Cancel</button>
              <button className="btn btn-primary" onClick={createGroup}>Create</button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
