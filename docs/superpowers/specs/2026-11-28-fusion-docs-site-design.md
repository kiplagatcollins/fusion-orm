# fusion-orm Documentation Site — Design

Date: 2026-11-28
Status: Approved (user confirmed Fumadocs + in-repo location + guides/reference scope; Vercel-compatible, local-dev CI only)

## Goal

A Next.js documentation site that explains **every concept** in the
`github.com/kiplagatcollins/fusion-orm` package: the session model, chaining,
models and tags, querying, CRUD, relations, soft delete, transactions, errors,
hooks/observability, prepared statements, callbacks/plugins, generics, dialects
and feature flags, migrations, and the architecture that ties them together —
plus a full API reference.

## Decisions

| Decision | Choice | Rationale |
|---|---|---|
| Framework | Next.js 16 App Router + Fumadocs 16 (`fumadocs-ui`, `fumadocs-core`, `fumadocs-mdx`), TypeScript, Tailwind v4 | Built-in sidebar/TOC/search (Pagefind)/Shiki Go+SQL highlighting; registry verified (fumadocs-ui/core 16.19.7, next 16.4.6) |
| Location | `docs-site/` inside this repo | Docs version with code; snippets verifiable against the same tree; Vercel deploys via Root Directory = `docs-site` |
| Content scope | Concept guides (~40 pages) + full API reference | User chose "Guides + full API reference" |
| Deployment | Local dev only; Vercel steps documented in `docs-site/README.md`, no CI workflow | User choice; Vercel confirmed compatible |
| Content source | Handwritten MDX quoting verbatim snippets from `example_test.go` and the test suite, each marked `<!-- src: file:line -->` | Accuracy + traceability |
| Drift guard | `scripts/apicheck` Go program (go/ast) emits exported `*DB` methods, `Config` fields, sentinels to JSON; Node script asserts the site's reference manifest matches | Catches doc-vs-code drift (e.g. `Group`/`Having` documented but unimplemented) |

## Signature design idea

The package's design language is "calm, explicit, SQL-honest"
(`docs/DESIGN_SYSTEM.md`). The site applies it: **every query example renders
its generated SQL beside it** (SQLite vs PostgreSQL in tabs, taken from the
golden-SQL tests), so the chain → clauses → `[]byte` mental model is always
visible.

## Information architecture

```
content/docs/
├── index.mdx                        # What is fusion-orm; bun+gorm positioning
├── getting-started/                 # installation, quick-start, connecting, layer model
├── core-concepts/                   # session-and-db, chaining, statement, config,
│                                    #   sessions-context (Session/WithContext/Debug/DryRun)
├── models/                          # defining-models, tag-reference, base-models,
│                                    #   naming, field-types, composite-primary-keys
├── querying/                        # conditions, order-limit-offset, select-distinct,
│                                    #   scopes, clauses, raw-sql, group-by-having (gap page)
├── crud/                            # create, query, update, delete, save, upsert, aggregation
├── relations/                       # overview, preload, joins, many2many, polymorphic,
│                                    #   association-api, association-callbacks
├── soft-delete.mdx
├── transactions.mdx
├── errors.mdx
├── migrations.mdx
├── generics.mdx
├── prepared-statements.mdx
├── callbacks-and-plugins.mdx
├── architecture.mdx
├── hooks-and-observability/         # model-hooks, query-hooks, logging
├── dialects/                        # overview, feature-flags
├── api-reference/                   # chainable-methods, finisher-methods, config-reference,
│                                    #   clause-types, errors-reference, schema-symbols
└── changelog.mdx
```

~45 pages, 13 sidebar sections, `meta.json` per folder for ordering.

## Custom components

- `<SqlTabs>` — SQLite/PostgreSQL rendered-SQL tabs (data from golden tests).
- Data-driven reference tables in `lib/reference/*.ts`: tag vocabulary, `Config`
  fields, feature flags, error sentinels, chainable/finisher signatures.
- `<Callout>` (Fumadocs built-in `Callout`/`Tabs`/`Cards` reused where possible).
- Copy buttons, TOC, search, prev/next: Fumadocs built-ins.

## Honesty rules (baked into content)

1. Go version claims come from `go.mod` (1.27.4), not stale docs.
2. `Group()`/`Having()` are **not implemented** as chainables — the querying
   section has an explicit gap page pointing at `Clauses()`/raw `Select`.
3. No `internal/` package is claimed (it does not exist).
4. Dialects: SQLite + PostgreSQL only; no MySQL/Oracle claims.
5. Every code snippet carries a `<!-- src: file:line -->` provenance marker.

## Verification

- `npm run build` and `npx tsc --noEmit` green in `docs-site/`.
- `next dev` + curl smoke test of representative routes.
- Internal-link check script (no dead `href`s between pages).
- Page-count check against the IA list.
- `go vet ./scripts/apicheck` + apicheck manifest match.
- `go test ./...` in the repo root remains green (site is additive only).

## Delivery phases

1. Scaffold + build pipeline green (1–2 exemplar pages).
2. Content by section, written in parallel batches.
3. Reference tables + apicheck + link/typo pass + README + commit.

## Addendum 1 — gorm.io × bun.uptrace.dev blend (2026-11-28)

User approved combining the documentation patterns of gorm.io and
bun.uptrace.dev:

- **New `guides/` section (13 pages)**: why-fusion-orm (gorm feature
  checklist + bun narrative), quick-reference (traditional + generics tabs),
  patterns, debugging, pagination, complex-queries (Go → rendered SQL),
  security, performance (CHANGELOG v0.4.0 numbers only), comparison,
  migrating-from-gorm, migrating-from-bun, examples (starter service), faq.
- **Sidebar regrouped** with gorm-style labeled separators.
- **Nav** gains a Reference link to pkg.go.dev (module verified live).
- **check-api.mjs** skips fences tagged `tab="GORM"`/`tab="bun"` (foreign
  examples) but keeps the Group/Having ban on fusion code.
- **LICENSE** (MIT) added at repo root — pkg.go.dev reported "License: None
  detected" and hid the package docs.

## Addendum 2 — "Weld" visual identity (2026-11-28)

User approved the Weld proof-sheet direction (chosen over Foundry/Byte
Buffer/Gopher Workshop after competitive research across Prisma, Drizzle,
Turso, PlanetScale, Bun, Hono, Stripe, Vitest, Svelte):

- Fonts: Bricolage Grotesque + IBM Plex Sans + IBM Plex Mono (no Inter).
- Tokens: warm paper/ink light, warm graphite forge dark (anti-halation),
  weld-cyan accent; dialect colors are semantic (SQLite amber, PostgreSQL
  blue), never decorative.
- Signature: the weld-seam Proof pane (chain ║ SQL) + dialect chips +
  clause-chip hero choreography (reduced-motion safe).
- Provenance markers moved out of code fences to invisible MDX comments
  (they previously rendered as visible code).
- Sidebar separators deduplicated against folder titles.
