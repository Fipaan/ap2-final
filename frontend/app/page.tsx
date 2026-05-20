'use client'

import Link from 'next/link'
import { useEffect, useState } from 'react'
import { fandomApi } from '@/lib/api'
import type { Fandom } from '@/types'

export default function HomePage() {
  const [fandoms, setFandoms] = useState<Fandom[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fandomApi.list(1, 6)
      .then(d => setFandoms(d.fandoms || []))
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [])

  return (
    <div className="container">
      {/* Hero */}
      <div style={{ padding: '80px 0 60px', textAlign: 'center' }}>
        <div style={{
          display: 'inline-block',
          background: 'rgba(124,92,252,.15)',
          border: '1px solid rgba(124,92,252,.3)',
          borderRadius: 20,
          padding: '4px 16px',
          fontSize: 12,
          fontWeight: 600,
          color: 'var(--accent)',
          letterSpacing: 1,
          textTransform: 'uppercase',
          marginBottom: 20,
        }}>
          Community Platform
        </div>
        <h1 style={{ fontSize: 52, marginBottom: 16, letterSpacing: '-1px' }}>
          Your Fandom,<br />
          <span style={{ color: 'var(--accent)' }}>Your Community</span>
        </h1>
        <p style={{ color: 'var(--text-muted)', fontSize: 17, maxWidth: 480, margin: '0 auto 32px' }}>
          Join discussions, create threads, and connect with fans of anything you love.
        </p>
        <div style={{ display: 'flex', gap: 12, justifyContent: 'center', flexWrap: 'wrap' }}>
          <Link href="/fandoms">
            <button className="btn btn-primary" style={{ padding: '12px 28px', fontSize: 15 }}>
              Browse Fandoms
            </button>
          </Link>
          <Link href="/auth/register">
            <button className="btn btn-ghost" style={{ padding: '12px 28px', fontSize: 15 }}>
              Join Free
            </button>
          </Link>
        </div>
      </div>

      {/* Featured fandoms */}
      <div style={{ paddingBottom: 60 }}>
        <h2 style={{ fontSize: 20, marginBottom: 20 }}>Popular Fandoms</h2>
        {loading ? (
          <div className="spinner" />
        ) : fandoms.length === 0 ? (
          <div className="empty">
            <h3>No fandoms yet</h3>
            <p>Be the first to create one!</p>
          </div>
        ) : (
          <div className="grid-3">
            {fandoms.map(f => (
              <Link key={f.id} href={`/fandoms/${f.id}`}>
                <div className="card" style={{ cursor: 'pointer' }}>
                  <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', marginBottom: 8 }}>
                    <h3 style={{ fontSize: 16 }}>{f.name}</h3>
                    <span className={`badge ${f.approved ? 'badge-approved' : 'badge-pending'}`}>
                      {f.approved ? 'Active' : 'Pending'}
                    </span>
                  </div>
                  <p style={{ color: 'var(--text-muted)', fontSize: 13, lineHeight: 1.5 }}>
                    {f.description || 'No description'}
                  </p>
                </div>
              </Link>
            ))}
          </div>
        )}
        {fandoms.length > 0 && (
          <div style={{ textAlign: 'center', marginTop: 24 }}>
            <Link href="/fandoms">
              <button className="btn btn-ghost">View All Fandoms →</button>
            </Link>
          </div>
        )}
      </div>
    </div>
  )
}
