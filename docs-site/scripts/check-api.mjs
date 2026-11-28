/**
 * check-api.mjs — docs drift guard.
 *
 * Verifies the documentation against the real exported API surface:
 *  1. Every exported *DB method, package func, Config field, and sentinel
 *     must be mentioned somewhere in content/docs.
 *  2. Every `.Name(` call pattern found in docs code must exist in the
 *     surface (or an allowlist) — catches documented-but-nonexistent APIs
 *     (the Group/Having class of bug).
 *
 * Usage (from docs-site/):  bun scripts/check-api.mjs
 * Exits 1 on drift.
 */
import { readdirSync, readFileSync, existsSync } from 'fs';
import { join, dirname } from 'path';
import { fileURLToPath } from 'url';
import { spawnSync } from 'child_process';

const here = dirname(fileURLToPath(import.meta.url));
const siteRoot = join(here, '..');
const repoRoot = join(siteRoot, '..');

// 1. Get the real surface from the Go AST.
const proc = spawnSync('go', ['run', './scripts/apicheck'], { cwd: repoRoot, encoding: 'utf8' });
if (proc.status !== 0) {
  console.error('apicheck failed:\n' + proc.stderr);
  process.exit(1);
}
const surface = JSON.parse(proc.stdout);
const surfaceNames = new Set([
  ...surface.methods,
  ...surface.funcs,
  ...surface.configFields,
  ...surface.sentinels,
]);

// Names that legitimately appear in docs but are not fusion API.
const allow = new Set([
  // stdlib / driver / generic words used in call position
  'Error', 'Scan', 'Close', 'Next', 'Err', 'Is', 'New', 'Println', 'Sprintf',
  'Fatalf', 'Fatal', 'Must', 'Now', 'Local', 'Background', 'TODO', 'Value',
  'Open', 'Exec', 'Query', 'QueryRow', 'Begin', 'Commit', 'Rollback', 'Ping',
  'String', 'Int', 'Int64', 'Bool', 'Float64', 'Time', 'Bytes', 'JSON',
  'Append', 'AppendString', 'AppendInt64', 'AppendUint64', 'AppendFloat64',
  'AppendBool', 'AppendNull', 'AppendBytes', 'AppendTime', 'AppendJSON',
  'Get', 'Set', 'Delete', 'Has', 'Lookup', 'Name', 'Build', 'Kind',
  'TableName', 'BeforeQuery', 'AfterQuery', 'LogMode', 'Info', 'Warn',
  'Trace', 'WouldTrace', 'Translate', 'Initialize', 'Features', 'QuoteTo',
  'BindVarTo', 'IdentQuote', 'DataTypeOf', 'Register', 'Up', 'Down',
  'Migrate', 'AutoMigrate', 'HasTable', 'CreateTable', 'ColumnTypes',
  'AddColumn', 'DropColumn', 'AlterColumn', 'LoadSQLFiles', 'ParseTag',
  'Parse', 'GetPageTree', 'getPageTreePeers', 'notFound', 'getPage',
  'generateParams', 'getMDXComponents', 'baseOptions', 'getPageImageUrl',
  'createRelativeLink', 'createFromSource', 'loader', 'llms', 'defineDocs',
  'toFumadocsSource', 'extend', 'optional', 'default', 'object', 'array',
  'TestMain', 'Main',
  // Methods on non-DB types that docs legitimately call:
  'Replace', 'Clear', 'Append', // *fusion.Association
  'WithResult', // *fusion.Generic[T]
  'Before', 'After', 'Match', 'Execute', 'MarkFinalizer', // CallbackProcessor
  'Interface', 'Add', // misc (type names, slog groups)
  'Encode', 'Decode', 'UTC', // stdlib (json, time)
]);

// Methods that must never appear in callable position — not implemented.
const forbidden = new Set(['Group', 'Having']);

// 2. Collect MDX content.
function walk(dir, out = []) {
  for (const f of readdirSync(dir)) {
    const p = join(dir, f);
    if (f === 'node_modules' || f === '.next' || f === '.source') continue;
    try {
      if (require('fs').statSync(p).isDirectory()) walk(p, out);
      else if (f.endsWith('.mdx')) out.push(p);
    } catch {
      /* ignore */
    }
  }
  return out;
}
import { statSync } from 'fs';
const files = walk(join(siteRoot, 'content', 'docs'));
const allText = files.map((f) => readFileSync(f, 'utf8'));
const everything = allText.join('\n');

const problems = [];

// 3a. Every surface symbol must be mentioned somewhere.
for (const name of [...surface.methods, ...surface.funcs, ...surface.sentinels]) {
  const re = new RegExp(`\\b${name}\\b`);
  if (!re.test(everything)) {
    problems.push(`UNDOCUMENTED: ${name} is exported but appears nowhere in content/docs`);
  }
}
for (const field of surface.configFields) {
  const re = new RegExp(`\\b${field}\\b`);
  if (!re.test(everything)) {
    problems.push(`UNDOCUMENTED: Config.${field} is exported but appears nowhere in content/docs`);
  }
}

// 3b. Call patterns in docs must exist in the surface (or allowlist).
// Scope: direct calls on db/tx receivers, and chained calls on the result
// of another call (`.Model(...).Where(`). Package-qualified calls like
// clause.Expr( are not matched (no leading receiver dot).
// Fences tagged tab="GORM" / tab="bun" are foreign-library examples and are
// skipped — their APIs are not fusion's surface.
const callRe = /(?:\b(?:db|tx)\.|\)\.)((?:[A-Z][A-Za-z0-9]*))\(/g;
const foreignFence = /tab="(GORM|bun|go-pg)"/;
for (let i = 0; i < files.length; i++) {
  const rel = files[i].replace(siteRoot + '/', '');
  // Split into fence/non-fence segments, tracking the opening fence meta.
  const lines = allText[i].split('\n');
  let inFence = false;
  let foreign = false;
  const scoped = [];
  for (const line of lines) {
    if (line.trimStart().startsWith('```')) {
      if (!inFence) {
        inFence = true;
        foreign = foreignFence.test(line);
      } else {
        inFence = false;
        foreign = false;
      }
      continue;
    }
    if (!foreign) scoped.push(line);
  }
  const text = scoped.join('\n');
  let m;
  while ((m = callRe.exec(text)) !== null) {
    const name = m[1];
    if (forbidden.has(name)) {
      problems.push(`FORBIDDEN CALL: ${rel} uses .${name}( — Group/Having are not implemented`);
      continue;
    }
    if (surfaceNames.has(name) || allow.has(name)) continue;
    problems.push(`UNKNOWN CALL: ${rel} uses .${name}( — not in the exported surface`);
  }
}

if (problems.length) {
  console.error(`API drift detected (${problems.length}):\n` + problems.map((p) => ' - ' + p).join('\n'));
  process.exit(1);
}
console.log(
  `check-api: OK — ${surface.methods.length} *DB methods, ${surface.funcs.length} funcs, ` +
    `${surface.configFields.length} Config fields, ${surface.sentinels.length} sentinels all documented; no unknown calls.`,
);
