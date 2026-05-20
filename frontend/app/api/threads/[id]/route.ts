import { NextRequest, NextResponse } from 'next/server'

const FANDOM_URL = process.env.FANDOM_SERVICE_URL!

export async function GET(_: NextRequest, { params }: { params: { id: string } }) {
  const res = await fetch(`${FANDOM_URL}/threads/${params.id}`)
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 404 })
}

export async function DELETE(_: NextRequest, { params }: { params: { id: string } }) {
  const res = await fetch(`${FANDOM_URL}/threads/${params.id}`, { method: 'DELETE' })
  return NextResponse.json(await res.json(), { status: res.ok ? 200 : 400 })
}
