import { NextRequest, NextResponse } from 'next/server'

const FANDOM_URL = process.env.FANDOM_SERVICE_URL!

export async function GET(_: NextRequest, { params }: { params: { id: string } }) {
  const res = await fetch(`${FANDOM_URL}/fandoms/${params.id}`)
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 404 })
}

export async function PATCH(req: NextRequest, { params }: { params: { id: string } }) {
  const body = await req.json()
  const res = await fetch(`${FANDOM_URL}/fandoms/${params.id}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ id: params.id, ...body }),
  })
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 400 })
}

export async function DELETE(_: NextRequest, { params }: { params: { id: string } }) {
  const res = await fetch(`${FANDOM_URL}/fandoms/${params.id}`, { method: 'DELETE' })
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 400 })
}
