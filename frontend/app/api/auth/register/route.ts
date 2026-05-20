import { NextRequest, NextResponse } from 'next/server'
const USER_URL = process.env.USER_SERVICE_URL!
export async function POST(req: NextRequest) {
  const body = await req.json()
  const res = await fetch(`${USER_URL}/register`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 400 })
}
