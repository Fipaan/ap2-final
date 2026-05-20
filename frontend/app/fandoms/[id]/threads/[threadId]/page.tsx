'use client'

import Link from 'next/link'
import { useEffect, useRef, useState } from 'react'
import { useParams } from 'next/navigation'
import Cookies from 'js-cookie'
import { threadApi, messageApi } from '@/lib/api'
import type { Thread, Message } from '@/types'

export default function ThreadPage() {
  const { id, threadId } = useParams<{ id: string; threadId: string }>()
  const [thread, setThread]     = useState<Thread | null>(null)
  const [messages, setMessages] = useState<Message[]>([])
  const [loading, setLoading]   = useState(true)
  const [content, setContent]   = useState('')
  const [sending, setSending]   = useState(false)
  const [error, setError]       = useState('')
  const bottomRef = useRef<HTMLDivElement>(null)

  const isLoggedIn = !!Cookies.get('token')

  const loadMessages = () =>
    messageApi.list(threadId).then(d => {
      setMessages(d.messages || [])
      setTimeout(() => bottomRef.current?.scrollIntoView({ behavior: 'smooth' }), 100)
    })

  useEffect(() => {
    if (!threadId) return
    Promise.all([
      threadApi.get(threadId).then(d => setThread(d.thread)),
      loadMessages(),
    ]).finally(() => setLoading(false))
  }, [threadId])

  const send = async () => {
    if (!content.trim()) return
    setSending(true); setError('')
    try {
      await messageApi.create(threadId, content.trim())
      setContent('')
      await loadMessages()
    } catch (e: any) {
      setError(e.message || 'Failed to send')
    } finally { setSending(false) }
  }

  const deleteMsg = async (msgId: string) => {
    try {
      await messageApi.delete(msgId)
      setMessages(prev => prev.filter(m => m.id !== msgId))
    } catch {}
  }

  if (loading) return <div className="container"><div className="spinner" /></div>

  return (
    <div className="container">
      <div style={{ padding: '28px 0 16px' }}>
        <Link href={`/fandoms/${id}`} style={{ color: 'var(--text-muted)', fontSize: 13 }}>← Back to fandom</Link>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginTop: 14 }}>
          {thread?.pinned && <span className="badge badge-pin">Pinned</span>}
          <h1 style={{ fontSize: 24 }}>{thread?.title || 'Thread'}</h1>
        </div>
        <p style={{ color: 'var(--text-muted)', fontSize: 12, marginTop: 4 }}>
          {messages.length} messages
        </p>
      </div>

      <div className="divider" />

      {/* Messages */}
      <div style={{ display: 'flex', flexDirection: 'column', gap: 10, minHeight: 200, paddingBottom: 16 }}>
        {messages.length === 0 ? (
          <div className="empty" style={{ padding: '40px 0' }}>
            <h3>No messages yet</h3>
            <p>Be the first to reply!</p>
          </div>
        ) : messages.map(m => (
          <div key={m.id} style={{
            background: 'var(--surface)',
            border: '1px solid var(--border)',
            borderRadius: 'var(--radius)',
            padding: '12px 16px',
          }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 8 }}>
              <div style={{ flex: 1 }}>
                <p style={{ fontSize: 12, color: 'var(--text-muted)', marginBottom: 6 }}>
                  {new Date(m.created_at).toLocaleString()}
                </p>
                <p style={{ fontSize: 14, lineHeight: 1.6 }}>{m.content}</p>
              </div>
              {isLoggedIn && (
                <button
                  className="btn btn-ghost btn-sm"
                  style={{ fontSize: 11, color: 'var(--danger)', borderColor: 'transparent', padding: '2px 8px' }}
                  onClick={() => deleteMsg(m.id)}
                >
                  ✕
                </button>
              )}
            </div>
          </div>
        ))}
        <div ref={bottomRef} />
      </div>

      {/* Compose */}
      {isLoggedIn ? (
        <div style={{
          position: 'sticky', bottom: 0,
          background: 'var(--bg)',
          borderTop: '1px solid var(--border)',
          padding: '16px 0 20px',
        }}>
          {error && <div className="error-box" style={{ marginBottom: 10 }}>{error}</div>}
          <div style={{ display: 'flex', gap: 10 }}>
            <textarea
              value={content}
              onChange={e => setContent(e.target.value)}
              onKeyDown={e => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); send() } }}
              placeholder="Write a message… (Enter to send)"
              style={{
                flex: 1,
                background: 'var(--surface)',
                border: '1px solid var(--border)',
                borderRadius: 'var(--radius)',
                color: 'var(--text)',
                padding: '10px 14px',
                resize: 'none',
                minHeight: 60,
                fontSize: 14,
              }}
            />
            <button className="btn btn-primary" onClick={send} disabled={sending} style={{ alignSelf: 'flex-end' }}>
              {sending ? '…' : 'Send'}
            </button>
          </div>
        </div>
      ) : (
        <div style={{ textAlign: 'center', padding: '24px 0', color: 'var(--text-muted)', fontSize: 14 }}>
          <Link href="/auth/login" style={{ color: 'var(--accent)' }}>Login</Link> to reply
        </div>
      )}
    </div>
  )
}
