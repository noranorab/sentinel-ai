import { humanize } from "@/lib/format";

export function EvidenceValue({ value }: { value: unknown }) {
  if (Array.isArray(value)) {
    return (
      <div className="flex flex-col gap-1.5">
        {value.map((item, i) => (
          <div
            key={i}
            className="rounded border border-zinc-200 px-2 py-1.5 dark:border-zinc-700"
          >
            <EvidenceValue value={item} />
          </div>
        ))}
      </div>
    );
  }

  if (value !== null && typeof value === "object") {
    const entries = Object.entries(value as Record<string, unknown>);
    return (
      <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-0.5">
        {entries.map(([key, val]) => (
          <div className="contents" key={key}>
            <dt className="text-xs text-zinc-500 dark:text-zinc-400">
              {humanize(key)}
            </dt>
            <dd className="text-xs text-zinc-800 dark:text-zinc-100">
              <EvidenceValue value={val} />
            </dd>
          </div>
        ))}
      </dl>
    );
  }

  return <span className="text-xs text-zinc-800 dark:text-zinc-100">{String(value)}</span>;
}
