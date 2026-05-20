import { NextRequest, NextResponse } from 'next/server'
const ADMIN_URL = process.env.ADMIN_SERVICE_URL!
export async function POST(req: NextRequest) {
  const body = await req.json()
  const res = await fetch(`${ADMIN_URL}/login`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 401 })
}
