import { readFileSync, readdirSync, statSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { en } from './resources';

const walk = (dir: string, out: string[] = []): string[] => {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, entry.name);
    if (statSync(full).isDirectory()) walk(full, out);
    else if (/\.(ts|tsx)$/.test(entry.name) && !full.includes('/i18n/')) out.push(full);
  }
  return out;
};

const flatten = (value: unknown, prefix = ''): string[] =>
  Object.entries(value as Record<string, unknown>).flatMap(([k, child]) => {
    const path = prefix ? `${prefix}.${k}` : k;
    // Arrays are leaf values (returnObjects); recurse only into plain objects.
    return child && typeof child === 'object' && !Array.isArray(child)
      ? flatten(child, path)
      : [path];
  });

describe('i18n key coverage', () => {
  it('resolves every t() key against the en catalog (audit report)', () => {
    const files = walk(join(__dirname, '..'));
    const referenced = new Set<string>();
    const withFallback = new Set<string>();
    const callRe = /\bt\(\s*['"]([\w.:-]+)['"]\s*(,)?/g;
    for (const file of files) {
      const src = readFileSync(file, 'utf8');
      let m: RegExpExecArray | null;
      while ((m = callRe.exec(src))) {
        referenced.add(m[1]);
        if (m[2]) withFallback.add(m[1]);
      }
    }
    const enKeys = new Set(flatten(en));
    // Calls built by string concatenation (t('ns.prefix.' + value)) extract
    // as a key ending in a dot: they cannot be statically verified here and
    // are tracked separately instead of failing the gate.
    const dynamicPrefixes = [...referenced].filter((k) => k.endsWith('.'));
    const missing = [...referenced].filter((k) => !k.endsWith('.') && !enKeys.has(k)).sort();
    writeFileSync('/tmp/opencode/i18n-missing.json', JSON.stringify(missing, null, 2));
    // Strict gate: every t() key must resolve in the en catalog. Inline
    // fallbacks remain allowed at call sites, but the key itself must exist
    // — a raw key shown to the user is a bug, and parity between locales is
    // enforced by i18n.test.ts.
    if (missing.length > 0) console.log('STRICT-MISSING:', JSON.stringify(missing));
    expect(missing).toEqual([]);
  });
});
