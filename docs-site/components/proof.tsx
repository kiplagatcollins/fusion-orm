import { cn } from '@/lib/cn';

/**
 * Proof — the dual-pane spec sheet: Go chain on the left, compiled SQL on the
 * right, and a metadata strip underneath. "SQL-honest" made literal.
 */
export function Proof({
  go,
  sql,
  meta,
  className,
}: {
  go: string;
  sql: string;
  meta?: string[];
  className?: string;
}) {
  return (
    <figure className={cn('card-elevated not-prose my-6 overflow-hidden', className)}>
      <div className="grid md:grid-cols-2 md:divide-x md:divide-(--color-outline-variant)">
        <div className="min-w-0 border-b border-(--color-outline-variant) md:border-b-0">
          <PaneHeader label="chain · Go" hint="db.Model(&User{})" />
          <pre className="overflow-x-auto p-4 font-mono text-[0.8125rem] leading-relaxed text-(--color-on-surface) tabular-nums">
            <code>{go}</code>
          </pre>
        </div>
        <div className="min-w-0">
          <PaneHeader label="SQL · compiled" />
          <pre className="overflow-x-auto p-4 font-mono text-[0.8125rem] leading-relaxed text-(--color-on-surface) tabular-nums">
            <code>{sql}</code>
          </pre>
        </div>
      </div>
      {meta && meta.length > 0 ? (
        <figcaption className="flex flex-wrap gap-x-4 gap-y-1 border-t border-(--color-outline-variant) bg-(--color-surface-container-low) px-4 py-2 font-mono text-xs text-(--color-on-surface-variant)">
          {meta.map((m) => (
            <span key={m}>{m}</span>
          ))}
        </figcaption>
      ) : null}
    </figure>
  );
}

function PaneHeader({ label, hint }: { label: string; hint?: string }) {
  return (
    <div className="flex items-center justify-between gap-3 border-b border-(--color-outline-variant) bg-(--color-surface-container-low) px-4 py-1.5 font-mono text-xs text-(--color-on-surface-variant)">
      <span>{label}</span>
      {hint ? <span className="text-(--color-fd-primary)">{hint}</span> : null}
    </div>
  );
}
