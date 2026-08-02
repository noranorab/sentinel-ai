import { cookies } from "next/headers";
import { NextRequest, NextResponse } from "next/server";
import { BACKEND_URL, SESSION_COOKIE } from "@/lib/session";

export async function POST(request: NextRequest) {
  const body = await request.json();
  const token = (await cookies()).get(SESSION_COOKIE)?.value;

  const headers: Record<string, string> = { "Content-Type": "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;

  const backendResponse = await fetch(`${BACKEND_URL}/investigate`, {
    method: "POST",
    headers,
    body: JSON.stringify(body),
  });

  const data = await backendResponse.json();

  return NextResponse.json(data, { status: backendResponse.status });
}
