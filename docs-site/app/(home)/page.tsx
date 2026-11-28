import Link from 'next/link';
import { Cards, Card } from 'fumadocs-ui/components/card';

export default function HomePage() {
  return (
    <div className="flex flex-col justify-center flex-1 items-center text-center px-6">
      <h1 className="text-3xl md:text-4xl font-bold mb-3 tracking-tight">fusion-orm</h1>
      <p className="text-muted-foreground max-w-xl mb-8">
        A Go ORM that pairs a SQL-first query engine with a fluent chaining API,
        a callback pipeline, and first-class generics. Built on{' '}
        <code className="font-mono text-sm">database/sql</code> — SQLite and
        PostgreSQL dialects included.
      </p>
      <div className="flex gap-3 mb-12">
        <Link
          href="/docs/getting-started/quick-start"
          className="rounded-md bg-primary py-2 px-4 text-primary-fg font-medium text-sm"
        >
          Quick start
        </Link>
        <Link
          href="/docs"
          className="rounded-md border border-input bg-wat py-2 px-4 text-sm font-medium"
        >
          Read the docs
        </Link>
      </div>
      <div className="w-full max-w-2xl text-left">
        <Cards>
          <Card href="/docs/core-concepts/session-and-db" title="The DB session">
            Copy-on-write chaining, one error slot, safe for concurrent use.
          </Card>
          <Card href="/docs/models/tag-reference" title="Models & tags">
            Struct conventions and the full `fusion:"..."` vocabulary.
          </Card>
          <Card href="/docs/relations/preload" title="Relations">
            Batched nested preloads, inline joins, associations — no N+1.
          </Card>
          <Card href="/docs/api-reference/chainable-methods" title="API reference">
            Every chainable, finisher, config field, and sentinel.
          </Card>
        </Cards>
      </div>
    </div>
  );
}
