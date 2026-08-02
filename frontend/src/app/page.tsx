import { InvestigateApp } from "@/components/InvestigateApp";
import type { Incident } from "@/lib/types";

const BACKEND_URL = process.env.BACKEND_URL ?? "http://localhost:8081";

export default async function Home() {
  let initialIncidents: Incident[] = [];

  try {
    const res = await fetch(`${BACKEND_URL}/incidents`, { cache: "no-store" });
    if (res.ok) {
      initialIncidents = await res.json();
    }
  } catch {
    // backend may not be reachable yet — history will just start empty
  }

  return (
    <div className="flex flex-1 flex-col items-center bg-zinc-50 font-sans dark:bg-black">
      <InvestigateApp initialIncidents={initialIncidents} />
    </div>
  );
}
