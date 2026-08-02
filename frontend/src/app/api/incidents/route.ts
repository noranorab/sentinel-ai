import { NextResponse } from "next/server";

const BACKEND_URL = process.env.BACKEND_URL ?? "http://localhost:8081";

export async function GET() {
  const backendResponse = await fetch(`${BACKEND_URL}/incidents`, {
    cache: "no-store",
  });

  const data = await backendResponse.json();

  return NextResponse.json(data, { status: backendResponse.status });
}
