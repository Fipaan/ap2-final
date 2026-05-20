import { NextRequest, NextResponse } from 'next/server'

const FANDOM_URL = process.env.FANDOM_SERVICE_URL!

export async function PATCH(req: NextRequest, { params }: { params: { id: string } }) {
  const { pinned } = await req.json()
  const res = await fetch(`${FANDOM_URL}/threads/${params.id}/pin`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ id: params.id, pinned }),
  })
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 400 })
}
