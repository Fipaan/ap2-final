import { NextRequest, NextResponse } from 'next/server'
const ADMIN_URL = process.env.ADMIN_SERVICE_URL!

export async function POST(req: NextRequest) {
  const token = req.headers.get('authorization')?.replace('Bearer ', '')
  const body  = await req.json()
  const res   = await fetch(`${ADMIN_URL}/fandoms/approve`, {
    method: 'POST', headers: { 'Content-Type': 'application/json', 'Authorization': `Bearer ${token}` },
    body: JSON.stringify(body),
  })
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 400 })
}
