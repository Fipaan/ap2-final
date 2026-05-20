import { NextRequest, NextResponse } from 'next/server'

const FANDOM_URL = process.env.FANDOM_SERVICE_URL!
const USER_URL   = process.env.USER_SERVICE_URL!

// helper: get user from token
async function getUser(token: string) {
  try {
    const res = await fetch(`${USER_URL}/validate`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ token }),
    })
    if (!res.ok) return null
    const data = await res.json()
    return data.user
  } catch {
    return null
  }
}

export async function GET(req: NextRequest) {
  const { searchParams } = new URL(req.url)
  const page  = searchParams.get('page')  || '1'
  const limit = searchParams.get('limit') || '20'

  const res = await fetch(`${FANDOM_URL}/fandoms?page=${page}&limit=${limit}`)
  const data = await res.json()
  return NextResponse.json(data)
}

export async function POST(req: NextRequest) {
  const token = req.headers.get('authorization')?.replace('Bearer ', '')
  if (!token) return NextResponse.json({ error: 'Unauthorized' }, { status: 401 })

  const user = await getUser(token)
  if (!user) return NextResponse.json({ error: 'Invalid token' }, { status: 401 })

  const body = await req.json()
  const res = await fetch(`${FANDOM_URL}/fandoms`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...body, owner_id: user.id }),
  })
  const data = await res.json()
  return NextResponse.json(data, { status: res.ok ? 200 : 400 })
}
