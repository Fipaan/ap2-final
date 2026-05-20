import { NextRequest, NextResponse } from 'next/server'

const FANDOM_URL = process.env.FANDOM_SERVICE_URL!
const USER_URL   = process.env.USER_SERVICE_URL!

export async function POST(req: NextRequest, { params }: { params: { id: string } }) {
  const token = req.headers.get('authorization')?.replace('Bearer ', '')
  if (!token) return NextResponse.json({ error: 'Unauthorized' }, { status: 401 })

  const userRes = await fetch(`${USER_URL}/validate`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ token }),
  })
  if (!userRes.ok) return NextResponse.json({ error: 'Invalid token' }, { status: 401 })
  const { user } = await userRes.json()

  const { invite_token } = await req.json()
  const res = await fetch(`${FANDOM_URL}/groups/${params.id}/join`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ group_id: params.id, user_id: user.id, invite_token }),
  })
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 400 })
}
