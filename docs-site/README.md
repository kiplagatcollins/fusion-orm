# fusion-orm documentation site

Next.js 16 + [Fumadocs](https://fumadocs.dev) documentation for
[`github.com/kiplagatcollins/fusion-orm`](https://github.com/kiplagatcollins/fusion-orm).
Content lives in `content/docs/**.mdx`; every code snippet carries a
`{/* src: file:line */}` provenance marker pointing at the repo source it
came from (rendered invisibly, just above the code block).

## Design system — "Weld"

The visual identity is grounded in the library's own pitch: a chain on one
side, rendered SQL on the other, a thin hot seam between.

- **Fonts** (next/font): Bricolage Grotesque (display/UI), IBM Plex Sans
  (body), IBM Plex Mono (code + snippet meta). No Inter.
- **Tokens** (`app/global.css`): light = warm paper `#F7F6F2` / ink `#1B1D22`;
  dark = warm graphite forge `#14161A` / fog `#E6E4DF` (anti-halation, never
  near-black). Accent: weld cyan `#00A2C4` light / `#5ECCE8` dark.
- **Dialect chips**: SQLite (sand amber) and PostgreSQL (deep blue) dots on
  every dialect tab group — semantic color, always with a text label. Marked
  at runtime by `components/dialect-chips.tsx` because the remark code-tab
  plugin bypasses mdx-components.
- **Proof panes** (`components/proof.tsx`): the chain ║ weld-seam ║ SQL dual
  pane with a meta strip (`postgres · $n · 1 round-trip`). Used on the home
  hero and showcase pages.
- **Hero choreography**: clause chips light in real build order, then the SQL
  lines fade in — one orchestrated load sequence, fully static under
  `prefers-reduced-motion`.
- **Sidebar**: gorm-style labeled separators (`---Foundations---` etc.) in
  `content/docs/meta.json`.


## Commands (Bun)

```sh
bun install          # install dependencies
bun run dev          # dev server at http://localhost:3000/docs
bun run build        # production build
bun run types:check  # next typegen + tsc --noEmit
bun run check:links  # verify internal /docs links resolve
bun run check:api    # docs-vs-code drift guard (see below)
bun run check        # types + links + api drift
```

## Drift guard

`bun run check:api` runs two checks:

1. `go run ./scripts/apicheck` (from the repo root) parses the `fusion`
   package AST and emits every exported `*DB` method, package func,
   `Config` field, and `Err*` sentinel as JSON.
2. `scripts/check-api.mjs` asserts each of those symbols is mentioned
   somewhere in `content/docs`, and that no doc code calls a method that
   does not exist in the surface — including `Group`/`Having`, which are
   design targets but **not implemented** and must never appear in
   callable position.

If you add an exported API to the library, the docs must mention it before
`bun run check` passes.

## Deploying to Vercel

The site is a standard Next.js app inside a subdirectory of the Go module
repo. To deploy:

1. Push the repo to GitHub.
2. In Vercel, create a project from the repo and set **Root Directory** to
   `docs-site` (Build Command and Output are auto-detected).
3. Deploy. Search is static (built at compile time), so no extra services
   are needed.

Alternatively, `vercel.json` at the repo root with
`{"installCommand": "cd docs-site && bun install", "buildCommand": "cd docs-site && bun run build"}`
works without changing the project root.

## Writing content

- Pages are MDX with `title`/`description` frontmatter; no `#` H1 in the body.
- Dialect-specific SQL uses code tab groups:
  ` ```sql tab="SQLite" tab-group="dialect" ``` ` followed by the PostgreSQL
  block with the same group.
- Components available without imports: `Callout`, `Cards`/`Card`, `Tabs`/`Tab`,
  `TypeTable`.
- Sidebar order is controlled by `meta.json` in each folder.
- Honesty rules: verify every symbol against source before documenting it;
  never show `Group()`/`Having()` as callable; Go version claims come from
  `go.mod`.
