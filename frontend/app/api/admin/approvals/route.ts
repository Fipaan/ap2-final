import { NextRequest, NextResponse } from 'next/server'
const ADMIN_URL = process.env.ADMIN_SERVICE_URL!

export async function GET(req: NextRequest) {
  const { searchParams } = new URL(req.url)
  const limit  = searchParams.get('limit')  || '20'
  const offset = searchParams.get('offset') || '0'
  const token  = req.headers.get('authorization')?.replace('Bearer ', '')
  const res = await fetch(`${ADMIN_URL}/approvals?limit=${limit}&offset=${offset}`, {
    headers: { 'Authorization': `Bearer ${token}` },
  })
  return NextResponse.json(await res.json())
}
