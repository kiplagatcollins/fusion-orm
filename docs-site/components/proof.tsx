import { cn } from '@/lib/cn';

/**
 * Proof — the weld-seam dual pane: Go chain on the left, rendered SQL on the
 * right, a 1px hot seam between, and a meta strip underneath. The site's
 * signature element: "SQL-honest" made literal.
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
    <figure
      className={cn(
        'not-prose my-6 overflow-hidden rounded-lg border border-fd-border bg-fd-card',
        className,
      )}
    >
      <div className="grid md:grid-cols-[1fr_auto_1fr]">
        <div className="min-w-0 border-b border-fd-border md:border-b-0">
          <PaneHeader label="chain" />
          <pre className="overflow-x-auto p-4 text-[0.8125rem] leading-relaxed font-mono text-fd-foreground">
            <code>{go}</code>
          </pre>
        </div>
        <div className="weld-seam hidden md:block" aria-hidden="true" />
        <div className="min-w-0 border-fd-border md:border-l">
          <PaneHeader label="SQL" mono />
          <pre className="overflow-x-auto p-4 text-[0.8125rem] leading-relaxed font-mono text-fd-foreground">
            <code>{sql}</code>
          </pre>
        </div>
      </div>
      {meta && meta.length > 0 ? (
        <figcaption className="flex flex-wrap gap-x-4 gap-y-1 border-t border-fd-border bg-fd-muted px-4 py-2 font-mono text-xs text-fd-muted-foreground">
          {meta.map((m) => (
            <span key={m}>{m}</span>
          ))}
        </figcaption>
      ) : null}
    </figure>
  );
}

function PaneHeader({ label, mono }: { label: string; mono?: boolean }) {
  return (
    <div
      className={cn(
        'border-b border-fd-border px-4 py-1.5 text-xs text-fd-muted-foreground',
        mono && 'font-mono',
      )}
    >
      {label}
    </div>
  );
}
