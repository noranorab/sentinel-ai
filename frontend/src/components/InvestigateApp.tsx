"use client";

import { useState, type SubmitEvent } from "react";
import type { Incident, Report } from "@/lib/types";
import { humanize } from "@/lib/format";
import { EvidenceValue } from "@/components/EvidenceValue";
import { Markdown } from "@/components/Markdown";
import { AuthWidget } from "@/components/AuthWidget";

export function InvestigateApp({
  initialIncidents,
  initialUser,
}: {
  initialIncidents: Incident[];
  initialUser: { email: string } | null;
}) {
  const [question, setQuestion] = useState("");
  const [loading, setLoading] = useState(false);
  const [report, setReport] = useState<Report | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [incidents, setIncidents] = useState<Incident[]>(initialIncidents);

  async function refreshIncidents() {
    try {
      const res = await fetch("/api/incidents");
      if (!res.ok) return;
      const data: Incident[] = await res.json();
      setIncidents([...data].reverse());
    } catch {
      // history is a nice-to-have — ignore failures silently
    }
  }

  async function handleSubmit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!question.trim()) return;

    setLoading(true);
    setError(null);
    setReport(null);

    try {
      const res = await fetch("/api/investigate", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ question }),
      });

      if (!res.ok) {
        const text = await res.text();
        throw new Error(text || `Request failed with status ${res.status}`);
      }

      const data: Report = await res.json();
      setReport(data);
      await refreshIncidents();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong");
    } finally {
      setLoading(false);
    }
  }

  function viewIncident(incident: Incident) {
    setQuestion(incident.question);
    setReport(incident.report);
    setError(null);
  }

  return (
    <main className="flex w-full max-w-5xl flex-col gap-8 px-6 py-16">
      <div className="flex items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold text-black dark:text-zinc-50">
            Sentinel AI
          </h1>
          <p className="mt-1 text-zinc-600 dark:text-zinc-400">
            Ask why a production incident happened.
          </p>
        </div>
        <AuthWidget user={initialUser} />
      </div>

      <div className="grid grid-cols-1 gap-8 lg:grid-cols-[2fr_1fr]">
        <div className="flex flex-col gap-8">
          <form onSubmit={handleSubmit} className="flex gap-2">
            <input
              type="text"
              value={question}
              onChange={(e) => setQuestion(e.target.value)}
              placeholder="Why is Checkout latency increasing?"
              className="flex-1 rounded-lg border border-zinc-300 bg-white px-4 py-2 text-black dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-50"
            />
            <button
              type="submit"
              disabled={loading}
              className="rounded-lg bg-black px-5 py-2 font-medium text-white disabled:opacity-50 dark:bg-white dark:text-black"
            >
              {loading ? "Investigating…" : "Investigate"}
            </button>
          </form>

          {error && (
            <p className="rounded-lg bg-red-50 px-4 py-3 text-red-700 dark:bg-red-950 dark:text-red-300">
              {error}
            </p>
          )}

          {report && (
            <div className="flex flex-col gap-4">
              <div>
                <h2 className="text-lg font-semibold text-black dark:text-zinc-50">
                  Investigation Summary
                </h2>
                <div className="mt-2 flex flex-col gap-3 text-zinc-700 dark:text-zinc-300">
                  <Markdown>{report.summary}</Markdown>
                </div>
              </div>

              <div>
                <h3 className="text-sm font-semibold uppercase tracking-wide text-zinc-500 dark:text-zinc-400">
                  Evidence
                </h3>
                <ul className="mt-2 flex flex-col gap-2">
                  {report.evidence.map((item, i) => (
                    <li
                      key={i}
                      className="rounded-lg border border-zinc-200 bg-white px-4 py-3 dark:border-zinc-800 dark:bg-zinc-900"
                    >
                      <div className="mb-2 flex items-center gap-2">
                        <span className="rounded bg-zinc-100 px-2 py-0.5 text-xs font-medium uppercase text-zinc-600 dark:bg-zinc-800 dark:text-zinc-400">
                          {item.source}
                        </span>
                        <span className="text-sm font-medium text-black dark:text-zinc-50">
                          {humanize(item.tool)}
                        </span>
                      </div>
                      <EvidenceValue value={item.data} />
                    </li>
                  ))}
                </ul>
              </div>
            </div>
          )}
        </div>

        <div className="flex flex-col gap-3">
          <h3 className="text-sm font-semibold uppercase tracking-wide text-zinc-500 dark:text-zinc-400">
            History
          </h3>
          {incidents.length === 0 && (
            <p className="text-sm text-zinc-500 dark:text-zinc-400">
              No investigations yet.
            </p>
          )}
          <ul className="flex flex-col gap-2">
            {incidents.map((incident) => (
              <li key={incident.id}>
                <button
                  type="button"
                  onClick={() => viewIncident(incident)}
                  className="w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-left text-sm text-black hover:border-zinc-400 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-50 dark:hover:border-zinc-600"
                >
                  <p className="line-clamp-2">{incident.question}</p>
                  <p className="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                    {new Date(incident.created_at).toLocaleString()}
                  </p>
                </button>
              </li>
            ))}
          </ul>
        </div>
      </div>
    </main>
  );
}
