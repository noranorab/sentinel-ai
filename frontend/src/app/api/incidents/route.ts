import { cookies } from "next/headers";
import { NextResponse } from "next/server";
import { BACKEND_URL, SESSION_COOKIE } from "@/lib/session";

export async function GET() {
  const token = (await cookies()).get(SESSION_COOKIE)?.value;
  const headers: Record<string, string> = {};
  if (token) headers.Authorization = `Bearer ${token}`;

  const backendResponse = await fetch(`${BACKEND_URL}/incidents`, {
    headers,
    cache: "no-store",
  });

  const data = await backendResponse.json();

  return NextResponse.json(data, { status: backendResponse.status });
}
