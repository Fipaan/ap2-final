import { NextRequest, NextResponse } from 'next/server'

const USER_URL = process.env.USER_SERVICE_URL!

// POST /api/auth/register
export async function POST(req: NextRequest) {
  const url = new URL(req.url)
  const action = url.pathname.split('/').pop()

  const body = await req.json()

  if (action === 'register') {
    const res = await fetch(`${USER_URL}/register`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    })
    return NextResponse.json(await res.json(), { status: res.ok ? 200 : 400 })
  }

  if (action === 'login') {
    const res = await fetch(`${USER_URL}/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    })
    return NextResponse.json(await res.json(), { status: res.ok ? 200 : 401 })
  }

  if (action === 'logout') {
    const res = await fetch(`${USER_URL}/logout`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    })
    return NextResponse.json(await res.json(), { status: res.ok ? 200 : 400 })
  }

  return NextResponse.json({ error: 'Not found' }, { status: 404 })
}

export async function GET(req: NextRequest) {
  const token = req.headers.get('authorization')?.replace('Bearer ', '')
  if (!token) return NextResponse.json({ error: 'Unauthorized' }, { status: 401 })

  const res = await fetch(`${USER_URL}/validate`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ token }),
  })
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 401 })
}
