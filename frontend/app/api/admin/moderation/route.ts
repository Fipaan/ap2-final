import { NextRequest, NextResponse } from 'next/server'
const ADMIN_URL = process.env.ADMIN_SERVICE_URL!

export async function GET(req: NextRequest) {
  const { searchParams } = new URL(req.url)
  const token  = req.headers.get('authorization')?.replace('Bearer ', '')
  const limit  = searchParams.get('limit')  || '20'
  const offset = searchParams.get('offset') || '0'
  const res = await fetch(`${ADMIN_URL}/moderation/actions?limit=${limit}&offset=${offset}`, {
    headers: { 'Authorization': `Bearer ${token}` },
  })
  return NextResponse.json(await res.json())
}

export async function DELETE(req: NextRequest) {
  const token = req.headers.get('authorization')?.replace('Bearer ', '')
  const body  = await req.json()
  const target = body.user_id ? 'user' : 'message'
  const res = await fetch(`${ADMIN_URL}/moderation/${target}`, {
    method: 'DELETE', headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token}` },
    body: JSON.stringify(body),
  })
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 400 })
}
