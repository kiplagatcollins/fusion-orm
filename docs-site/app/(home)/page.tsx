import Link from 'next/link';
import { Cards, Card } from 'fumadocs-ui/components/card';
import { Proof } from '@/components/proof';

const features: [string, string][] = [
  ['Batched nested Preload — one query per relation, no N+1', '/docs/relations/preload'],
  ['Inline Joins with dotted alias__column scanning', '/docs/relations/joins'],
  ['Association API: Find, Append, Replace, Delete, Clear, Count', '/docs/relations/association-api'],
  ['Soft delete with Unscoped and Restore', '/docs/soft-delete'],
  ['Transactions, savepoints, nested rollback', '/docs/transactions'],
  ['Prepared statements: LRU + TTL cache', '/docs/prepared-statements'],
  ['AutoMigrate + versioned Go and SQL migrations', '/docs/migrations'],
  ['Sentinel errors with driver constraint translation', '/docs/errors'],
  ['Query hooks, slog adapter, slow-query tracing', '/docs/hooks-and-observability'],
  ['Composite primary keys with row-value keysets', '/docs/models/composite-primary-keys'],
  ['Generics facade G[T] — same SQL, typed results', '/docs/generics'],
  ['ToSQL and DryRun: always see the statement', '/docs/guides/debugging'],
];

const chips = ['model', 'where', 'order', 'limit', 'returning'] as const;

export default function HomePage() {
  return (
    <div className="flex flex-col flex-1 items-center px-6 pb-16">
      {/* Hero */}
      <section className="w-full max-w-5xl pt-16 pb-10 text-center">
        <h1 className="text-4xl md:text-5xl font-bold tracking-tight mb-4 font-display">
          fusion-orm
        </h1>
        <p className="text-fd-muted-foreground max-w-2xl mx-auto mb-6 text-lg">
          A Go ORM that pairs a SQL-first query engine with a fluent chaining
          API. Built on <code className="font-mono text-base">database/sql</code>
          {' '}— SQLite and PostgreSQL dialects included.
        </p>
        <p className="font-mono text-sm text-fd-muted-foreground mb-8">
          go get github.com/kiplagatcollins/fusion-orm
        </p>
        <div className="flex justify-center gap-3 mb-14">
          <Link
            href="/docs/getting-started/quick-start"
            className="rounded-md bg-fd-primary py-2 px-5 text-fd-primary-foreground font-medium text-sm"
          >
            Get started
          </Link>
          <a
            href="https://pkg.go.dev/github.com/kiplagatcollins/fusion-orm"
            className="rounded-md border border-fd-border bg-fd-card py-2 px-5 text-sm font-medium"
          >
            Reference
          </a>
        </div>

        {/* The pipeline is the hero: chain ║ weld seam ║ SQL */}
        <div className="text-left">
          <div className="mb-3 flex flex-wrap items-center gap-2">
            {chips.map((c, i) => (
              <span
                key={c}
                className="hero-chip rounded-full border border-fd-border bg-fd-muted px-2.5 py-0.5 font-mono text-xs text-fd-muted-foreground"
                style={{ animationDelay: `${0.15 + i * 0.22}s` }}
              >
                {c}
              </span>
            ))}
            <span className="hero-chip font-mono text-xs text-fd-muted-foreground" style={{ animationDelay: '1.3s' }}>
              → BuildClauses → []byte
            </span>
          </div>
          <Proof
            go={`db.Model(&User{}).
    Where("age > ?", 18).
    Order("id DESC").
    Limit(5).
    Find(&users)`}
            sql={`SELECT * FROM "users"
WHERE age > $1
ORDER BY id DESC
LIMIT 5`}
            meta={['postgres · $n placeholders', '1 round-trip', 'what you chain is what runs']}
            className="shadow-none"
          />
        </div>
      </section>

      {/* Feature checklist — gorm-derived, compact two columns */}
      <section className="w-full max-w-5xl">
        <h2 className="text-xl font-semibold mb-5 font-display">Everything in the box</h2>
        <ul className="grid sm:grid-cols-2 gap-x-10 gap-y-2.5 mb-14">
          {features.map(([label, href]) => (
            <li key={label} className="flex items-start gap-2.5 text-sm">
              <span aria-hidden="true" className="mt-0.5 text-(--color-weld)">✓</span>
              <Link href={href} className="hover:text-(--color-weld) hover:underline underline-offset-2">
                {label}
              </Link>
            </li>
          ))}
        </ul>

        <h2 className="text-xl font-semibold mb-5 font-display">Start here</h2>
        <Cards>
          <Card href="/docs/getting-started/quick-start" title="Quick start">
            Open, migrate, create, query — in one page.
          </Card>
          <Card href="/docs/guides/quick-reference" title="Quick reference">
            Every common task, traditional and generics side by side.
          </Card>
          <Card href="/docs/guides" title="Why fusion-orm">
            The engine, the API, and when to choose it.
          </Card>
          <Card href="/docs/api-reference/chainable-methods" title="API reference">
            Every chainable, finisher, config field, and sentinel.
          </Card>
        </Cards>
      </section>
    </div>
  );
}
