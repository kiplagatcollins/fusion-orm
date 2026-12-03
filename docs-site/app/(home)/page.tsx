import Link from 'next/link';
import type { ReactNode } from 'react';
import {
  ArrowRight,
  Network,
  Rocket,
  Shield,
  Terminal,
  Zap,
} from 'lucide-react';
import { CompilerWorkbench } from '@/components/compiler-workbench';
import { InstallBar } from '@/components/install-bar';

type DocLink = { title: string; description: string; href: string };

const groups: {
  title: string;
  icon: ReactNode;
  links: DocLink[];
}[] = [
  {
    title: 'Query & relations',
    icon: <Network aria-hidden="true" className="size-[18px]" />,
    links: [
      {
        title: 'Batched nested Preload',
        description: 'One query per relation, no N+1.',
        href: '/docs/relations/preload',
      },
      {
        title: 'Inline joins',
        description: 'Dotted alias__column scanning directly into structs.',
        href: '/docs/relations/joins',
      },
      {
        title: 'Association API',
        description: 'Find, Append, Replace, Delete, Clear, Count.',
        href: '/docs/relations/association-api',
      },
      {
        title: 'Composite primary keys',
        description: 'Full support with row-value keysets.',
        href: '/docs/models/composite-primary-keys',
      },
    ],
  },
  {
    title: 'Safety & runtime',
    icon: <Shield aria-hidden="true" className="size-[18px]" />,
    links: [
      {
        title: 'Transactions & savepoints',
        description: 'Automatic commit, rollback, and nested savepoints.',
        href: '/docs/transactions',
      },
      {
        title: 'Prepared statement cache',
        description: 'Built-in LRU + TTL statement cache per connection.',
        href: '/docs/prepared-statements',
      },
      {
        title: 'Soft delete',
        description: 'Automatic deleted_at scoping with Unscoped and Restore.',
        href: '/docs/soft-delete',
      },
      {
        title: 'Sentinel errors',
        description: 'Driver constraint translation to Go errors.',
        href: '/docs/errors',
      },
    ],
  },
  {
    title: 'Ergonomics & tooling',
    icon: <Terminal aria-hidden="true" className="size-[18px]" />,
    links: [
      {
        title: 'Generics facade G[T]',
        description: 'Same SQL engine with compile-time typed results.',
        href: '/docs/generics',
      },
      {
        title: 'Migrations',
        description: 'AutoMigrate plus versioned Go and SQL migrations.',
        href: '/docs/migrations',
      },
      {
        title: 'Hooks & observability',
        description: 'Query hooks, slog adapter, and slow-query tracing.',
        href: '/docs/hooks-and-observability',
      },
      {
        title: 'ToSQL & DryRun',
        description: 'Inspect the exact statement before execution.',
        href: '/docs/guides/debugging',
      },
    ],
  },
];

const startHere: DocLink[] = [
  {
    title: 'Quick start',
    description: 'Open, migrate, create, query — in one page.',
    href: '/docs/getting-started/quick-start',
  },
  {
    title: 'Quick reference',
    description: 'Every common task, traditional and generics side by side.',
    href: '/docs/guides/quick-reference',
  },
  {
    title: 'Why fusion-orm',
    description: 'The engine, the API, and when to choose it.',
    href: '/docs/guides',
  },
  {
    title: 'API reference',
    description: 'Every chainable, finisher, config field, and sentinel.',
    href: '/docs/api-reference/chainable-methods',
  },
];

export default function HomePage() {
  return (
    <div className="flex flex-1 flex-col">
      {/* Hero */}
      <section className="px-6 pt-14 pb-10">
        <div className="mx-auto flex max-w-4xl flex-col items-center gap-6 text-center">
          <span className="inline-flex items-center gap-2 rounded-full border border-(--color-outline-variant) bg-(--color-surface-container) px-3 py-1">
            <Zap
              aria-hidden="true"
              className="size-[15px] text-(--color-secondary)"
            />
            <span className="font-sans text-label-sm text-(--color-on-surface-variant)">
              Built on database/sql · SQLite &amp; PostgreSQL
            </span>
          </span>

          <h1 className="font-display text-display-lg-mobile text-balance text-(--color-on-surface) md:text-display-lg">
            What you chain is the SQL that runs.
          </h1>

          <p className="max-w-2xl font-sans text-body-lg text-pretty text-(--color-on-surface-variant)">
            fusion-orm pairs a SQL-first query engine with a fluent Go chaining
            API—predictable statements, zero reflection magic, and batched
            relation preloading.
          </p>

          <div className="hero-stamp" style={{ animationDelay: '0.12s' }}>
            <InstallBar />
          </div>

          <div
            className="hero-stamp flex flex-wrap items-center justify-center gap-4 pt-1"
            style={{ animationDelay: '0.2s' }}
          >
            <Link
              href="/docs/getting-started/quick-start"
              className="inline-flex items-center justify-center gap-2 rounded-md bg-(--color-fd-primary) px-5 py-2.5 font-sans text-label-lg text-(--color-fd-primary-foreground) transition-colors duration-[120ms] ease-out hover:opacity-90 focus-visible:outline-none"
            >
              <Rocket aria-hidden="true" className="size-[18px]" />
              Get started
            </Link>
            <a
              href="https://pkg.go.dev/github.com/kiplagatcollins/fusion-orm"
              className="inline-flex items-center justify-center rounded-md border border-(--color-outline-variant) bg-(--color-surface-container-lowest) px-5 py-2.5 font-sans text-label-lg text-(--color-on-surface) transition-colors duration-[120ms] ease-out hover:bg-(--color-surface-container-low) focus-visible:outline-none"
            >
              API reference
            </a>
          </div>
        </div>
      </section>

      {/* Interactive Go-to-SQL compiler */}
      <section aria-label="Interactive query compiler" className="px-6 pb-14">
        <div className="mx-auto max-w-5xl">
          <CompilerWorkbench />
        </div>
      </section>

      {/* Bento capability grid */}
      <section
        id="capabilities"
        className="border-y border-(--color-outline-variant) bg-(--color-surface-container-low) px-6 py-14"
      >
        <div className="mx-auto max-w-5xl">
          <div className="mb-8 flex flex-col justify-between gap-4 md:flex-row md:items-end">
            <div>
              <h2 className="font-display text-headline-lg text-(--color-on-surface)">
                Everything in the box
              </h2>
              <p className="mt-1 font-sans text-body-md text-(--color-on-surface-variant)">
                Zero external runtime dependencies beyond database/sql and your
                driver.
              </p>
            </div>
            <Link
              href="/docs/guides"
              className="inline-flex items-center gap-1 font-sans text-label-lg text-(--color-fd-primary) hover:underline"
            >
              Why fusion-orm
              <ArrowRight aria-hidden="true" className="size-4" />
            </Link>
          </div>

          <div className="grid grid-cols-1 items-stretch gap-6 lg:grid-cols-3">
            {groups.map((group) => (
              <div
                key={group.title}
                className="flex h-full flex-col gap-4 rounded-lg border border-(--color-outline-variant) bg-(--color-surface-container-lowest) p-6"
              >
                <div className="flex items-center gap-2">
                  <span className="inline-flex size-8 items-center justify-center rounded-sm bg-(--color-surface-container) text-(--color-fd-primary)">
                    {group.icon}
                  </span>
                  <h3 className="font-sans text-title-lg text-(--color-on-surface)">
                    {group.title}
                  </h3>
                </div>

                <ul className="flex flex-col gap-4">
                  {group.links.map((link) => (
                    <li key={link.href}>
                      <Link href={link.href} className="group block">
                        <span className="block font-sans text-title-md text-(--color-on-surface) transition-colors duration-[120ms] group-hover:text-(--color-fd-primary)">
                          {link.title}
                        </span>
                        <span className="block font-sans text-body-sm text-(--color-on-surface-variant)">
                          {link.description}
                        </span>
                      </Link>
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Documentation tracks */}
      <section id="start-here" className="px-6 py-14">
        <div className="mx-auto max-w-5xl">
          <div className="mb-8">
            <h2 className="font-display text-headline-lg text-(--color-on-surface)">
              Start here
            </h2>
            <p className="mt-1 font-sans text-body-md text-(--color-on-surface-variant)">
              Jump straight to the guide or reference that fits your task.
            </p>
          </div>

          <div className="grid grid-cols-1 items-stretch gap-6 md:grid-cols-2">
            {startHere.map((link) => (
              <Link
                key={link.href}
                href={link.href}
                className="group flex h-full flex-col gap-2 rounded-lg border border-(--color-outline-variant) bg-(--color-surface-container-lowest) p-6 transition-colors duration-[120ms] ease-out hover:border-(--color-fd-primary) hover:bg-(--color-surface-container-low) focus-visible:outline-none"
              >
                <span className="flex items-center justify-between gap-3">
                  <span className="font-sans text-title-lg text-(--color-on-surface) transition-colors duration-[120ms] group-hover:text-(--color-fd-primary)">
                    {link.title}
                  </span>
                  <ArrowRight
                    aria-hidden="true"
                    className="size-[18px] text-(--color-outline) transition-colors duration-[120ms] group-hover:text-(--color-fd-primary)"
                  />
                </span>
                <span className="font-sans text-body-md text-(--color-on-surface-variant)">
                  {link.description}
                </span>
              </Link>
            ))}
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="border-t border-(--color-outline-variant) bg-(--color-surface) px-6 py-6">
        <div className="mx-auto flex max-w-6xl flex-col items-center justify-between gap-4 sm:flex-row">
          <div className="flex items-center gap-2">
            <span className="font-display text-title-md text-(--color-on-surface)">
              fusion-orm
            </span>
            <span className="font-mono text-code-sm text-(--color-on-surface-variant)">
              github.com/kiplagatcollins/fusion-orm
            </span>
          </div>
          <div className="flex items-center gap-6">
            <a
              href="https://pkg.go.dev/github.com/kiplagatcollins/fusion-orm"
              className="font-sans text-body-sm text-(--color-on-surface-variant) hover:text-(--color-fd-primary)"
            >
              pkg.go.dev
            </a>
            <a
              href="https://github.com/kiplagatcollins/fusion-orm"
              className="font-sans text-body-sm text-(--color-on-surface-variant) hover:text-(--color-fd-primary)"
            >
              GitHub
            </a>
          </div>
        </div>
      </footer>
    </div>
  );
}
