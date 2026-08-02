import { cookies } from "next/headers";
import { InvestigateApp } from "@/components/InvestigateApp";
import type { Incident } from "@/lib/types";
import { BACKEND_URL, SESSION_COOKIE } from "@/lib/session";

export default async function Home() {
  let initialIncidents: Incident[] = [];
  let initialUser: { email: string } | null = null;

  try {
    const res = await fetch(`${BACKEND_URL}/incidents`, { cache: "no-store" });
    if (res.ok) {
      initialIncidents = await res.json();
    }
  } catch {
    // backend may not be reachable yet — history will just start empty
  }

  const token = (await cookies()).get(SESSION_COOKIE)?.value;
  if (token) {
    try {
      const res = await fetch(`${BACKEND_URL}/auth/me`, {
        headers: { Authorization: `Bearer ${token}` },
        cache: "no-store",
      });
      if (res.ok) {
        const data = await res.json();
        initialUser = { email: data.email };
      }
    } catch {
      // backend unreachable — stay logged out for this render
    }
  }

  return (
    <div className="flex flex-1 flex-col items-center bg-zinc-50 font-sans dark:bg-black">
      <InvestigateApp
        initialIncidents={initialIncidents}
        initialUser={initialUser}
      />
    </div>
  );
}
