import { NextRequest, NextResponse } from 'next/server'
const USER_URL = process.env.USER_SERVICE_URL!
export async function GET(req: NextRequest) {
  const token = req.headers.get('authorization')?.replace('Bearer ', '')
  if (!token) return NextResponse.json({ error: 'Unauthorized' }, { status: 401 })
  const res = await fetch(`${USER_URL}/validate`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ token }),
  })
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 401 })
}
