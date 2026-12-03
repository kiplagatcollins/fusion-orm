'use client';

import { useState } from 'react';

type Clause = 'where' | 'order' | 'limit' | 'preload';
type Dialect = 'postgres' | 'sqlite';

const PILLS: { id: Clause; label: string }[] = [
  { id: 'where', label: 'where' },
  { id: 'order', label: 'order' },
  { id: 'limit', label: 'limit' },
  { id: 'preload', label: 'preload' },
];

const DEFAULTS: Record<Clause, boolean> = {
  where: true,
  order: true,
  limit: true,
  preload: false,
};

function compileGo(clauses: Record<Clause, boolean>): string {
  const lines = ['db.Model(&User{}).'];
  if (clauses.where) lines.push('    Where("age > ?", 18).');
  if (clauses.order) lines.push('    Order("id DESC").');
  if (clauses.limit) lines.push('    Limit(5).');
  if (clauses.preload) lines.push('    Preload("Orders").');
  lines.push('    Find(&users)');
  return lines.join('\n');
}

function compileSql(dialect: Dialect, clauses: Record<Clause, boolean>): string {
  const isPg = dialect === 'postgres';
  const users = isPg ? '"users"' : '`users`';
  const orders = isPg ? '"orders"' : '`orders`';
  const param = isPg ? '$1' : '?';

  const lines = [`SELECT * FROM ${users}`];
  if (clauses.where) lines.push(`WHERE age > ${param}`);
  if (clauses.order) lines.push('ORDER BY id DESC');
  if (clauses.limit) lines.push('LIMIT 5');

  if (clauses.preload) {
    const inList = isPg ? '$1, $2, $3, $4, $5' : '?, ?, ?, ?, ?';
    lines.push('', '-- batched relation preload');
    lines.push(`SELECT * FROM ${orders}`);
    lines.push(`WHERE user_id IN (${inList})`);
  }

  return lines.join('\n');
}

/**
 * CompilerWorkbench — the home page's signature element: toggle clauses and
 * switch dialect, and the Go chain and compiled SQL stay in lockstep.
 */
export function CompilerWorkbench() {
  const [clauses, setClauses] = useState<Record<Clause, boolean>>(DEFAULTS);
  const [dialect, setDialect] = useState<Dialect>('postgres');

  const isPg = dialect === 'postgres';
  const placeholderText = isPg ? '$n placeholders' : '? placeholders';
  const roundtrip = clauses.preload
    ? '2 round-trips · no N+1'
    : '1 round-trip · what you chain is what runs';

  function toggle(id: Clause) {
    setClauses((prev) => ({ ...prev, [id]: !prev[id] }));
  }

  return (
    <div>
      {/* Pipeline controls */}
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <span className="mr-1 font-sans text-label-sm text-(--color-on-surface-variant)">
            Clauses:
          </span>

          <span className="inline-flex items-center rounded-full border border-(--color-outline-variant) bg-(--color-surface-container-high) px-3 py-1 font-mono text-code-sm text-(--color-on-surface)">
            model
          </span>

          {PILLS.map((pill) => {
            const active = clauses[pill.id];
            return (
              <button
                key={pill.id}
                type="button"
                aria-pressed={active}
                onClick={() => toggle(pill.id)}
                className={
                  'inline-flex items-center rounded-full border px-3 py-1 font-mono text-code-sm transition-colors duration-[120ms] ease-out focus-visible:outline-none ' +
                  (active
                    ? 'border-(--color-fd-primary) bg-(--color-fd-primary) text-(--color-fd-primary-foreground)'
                    : 'border-(--color-outline-variant) bg-(--color-surface-container-low) text-(--color-on-surface-variant) hover:bg-(--color-surface-container)')
                }
              >
                {pill.label}
              </button>
            );
          })}

          <span className="ml-1 hidden font-mono text-code-sm text-(--color-on-surface-variant) sm:inline">
            → BuildClauses → []byte
          </span>
        </div>

        <div
          role="group"
          aria-label="SQL dialect"
          className="inline-flex items-center rounded-full border border-(--color-outline-variant) bg-(--color-surface-container-low) p-1"
        >
          {(['postgres', 'sqlite'] as const).map((d) => {
            const selected = dialect === d;
            return (
              <button
                key={d}
                type="button"
                aria-pressed={selected}
                onClick={() => setDialect(d)}
                className={
                  'rounded-full px-3 py-1 font-mono text-code-sm transition-colors duration-[120ms] ease-out focus-visible:outline-none ' +
                  (selected
                    ? 'bg-(--color-surface-container-lowest) text-(--color-on-surface) shadow-sm dark:bg-(--color-surface-container-highest)'
                    : 'text-(--color-on-surface-variant) hover:text-(--color-on-surface)')
                }
              >
                {d}
              </button>
            );
          })}
        </div>
      </div>

      {/* Dual-pane compiler card */}
      <article className="card-elevated overflow-hidden">
        <div className="grid grid-cols-1 divide-y divide-(--color-outline-variant) md:grid-cols-2 md:divide-x md:divide-y-0">
          <div className="flex min-w-0 flex-col">
            <div className="flex items-center justify-between border-b border-(--color-outline-variant) bg-(--color-surface-container-low) px-5 py-3">
              <span className="font-mono text-code-sm text-(--color-on-surface-variant)">
                chain · Go
              </span>
              <span className="font-mono text-code-sm text-(--color-fd-primary)">
                db.Model(&amp;User&#123;&#125;)
              </span>
            </div>
            <pre className="hero-line overflow-x-auto p-6 font-mono text-code-md leading-relaxed text-(--color-on-surface) tabular-nums">
              <code>{compileGo(clauses)}</code>
            </pre>
          </div>

          <div className="flex min-w-0 flex-col">
            <div className="flex items-center justify-between border-b border-(--color-outline-variant) bg-(--color-surface-container-low) px-5 py-3">
              <span className="font-mono text-code-sm text-(--color-on-surface-variant)">
                SQL · compiled
              </span>
              <span className="font-mono text-code-sm text-(--color-secondary)">
                {placeholderText}
              </span>
            </div>
            <pre
              className="hero-line overflow-x-auto p-6 font-mono text-code-md leading-relaxed text-(--color-on-surface) tabular-nums"
              style={{ animationDelay: '0.15s' }}
            >
              <code>{compileSql(dialect, clauses)}</code>
            </pre>
          </div>
        </div>

        <footer className="flex flex-wrap items-center justify-between gap-2 border-t border-(--color-outline-variant) bg-(--color-surface-container-low) px-5 py-3">
          <div className="flex items-center gap-4">
            <span className="font-mono text-code-sm text-(--color-on-surface-variant)">
              {dialect} · {placeholderText}
            </span>
            <span aria-hidden="true" className="text-(--color-outline-variant)">
              ·
            </span>
            <span className="font-mono text-code-sm text-(--color-fd-primary) tabular-nums">
              {roundtrip}
            </span>
          </div>
          <span className="font-sans text-body-sm text-(--color-on-surface-variant)">
            Toggle clauses above to inspect the generated SQL
          </span>
        </footer>
      </article>
    </div>
  );
}
