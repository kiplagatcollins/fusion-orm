/**
 * check-links.mjs — verifies every internal /docs/... link in content/docs
 * resolves to a real page. Usage: bun scripts/check-links.mjs
 */
import { readdirSync, readFileSync, statSync } from 'fs';
import { join, dirname, relative } from 'path';
import { fileURLToPath } from 'url';

const here = dirname(fileURLToPath(import.meta.url));
const contentDir = join(here, '..', 'content', 'docs');

function walk(dir, out = []) {
  for (const f of readdirSync(dir)) {
    const p = join(dir, f);
    if (statSync(p).isDirectory()) walk(p, out);
    else if (f.endsWith('.mdx') || f.endsWith('.json')) out.push(p);
  }
  return out;
}

// Valid page URLs from the file tree (index.mdx → folder URL).
const urls = new Set();
for (const f of walk(contentDir)) {
  if (!f.endsWith('.mdx')) continue;
  const rel = relative(contentDir, f).replace(/\.mdx$/, '');
  const parts = rel.split('/');
  if (parts[parts.length - 1] === 'index') parts.pop();
  urls.add(('/docs/' + parts.join('/')).replace(/\/$/, ''));
}

const problems = [];
// Match Markdown links (](...)) and JSX href attributes. Fumadocs serves
// index.mdx at the folder URL, so links ending in /index are dead.
const linkRe = /(?:\]\(|href=")(\/docs\/[A-Za-z0-9\-/_]*)[)#"]?/g;
for (const f of walk(contentDir)) {
  if (!f.endsWith('.mdx')) continue;
  const text = readFileSync(f, 'utf8');
  const rel = relative(contentDir, f);
  let m;
  while ((m = linkRe.exec(text)) !== null) {
    const target = m[1].replace(/\/$/, '');
    if (!urls.has(target)) problems.push(`${rel}: dead link ${m[1]}`);
  }
}

if (problems.length) {
  console.error(`Dead links (${problems.length}):\n` + problems.map((p) => ' - ' + p).join('\n'));
  process.exit(1);
}
console.log(`check-links: OK — ${urls.size} pages, all internal links resolve.`);
