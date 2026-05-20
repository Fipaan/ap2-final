import { NextRequest, NextResponse } from 'next/server'

const FANDOM_URL = process.env.FANDOM_SERVICE_URL!
const USER_URL   = process.env.USER_SERVICE_URL!

async function getUser(token: string) {
  try {
    const res = await fetch(`${USER_URL}/validate`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ token }),
    })
    if (!res.ok) return null
    return (await res.json()).user
  } catch { return null }
}

export async function GET(req: NextRequest) {
  const { searchParams } = new URL(req.url)
  const threadId = searchParams.get('thread_id') || ''
  const page     = searchParams.get('page')       || '1'
  const limit    = searchParams.get('limit')      || '50'

  const res = await fetch(`${FANDOM_URL}/messages?thread_id=${threadId}&page=${page}&limit=${limit}`)
  return NextResponse.json(await res.json())
}

export async function POST(req: NextRequest) {
  const token = req.headers.get('authorization')?.replace('Bearer ', '')
  if (!token) return NextResponse.json({ error: 'Unauthorized' }, { status: 401 })

  const user = await getUser(token)
  if (!user) return NextResponse.json({ error: 'Invalid token' }, { status: 401 })

  const body = await req.json()
  const res = await fetch(`${FANDOM_URL}/messages`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...body, author_id: user.id }),
  })
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 400 })
}
