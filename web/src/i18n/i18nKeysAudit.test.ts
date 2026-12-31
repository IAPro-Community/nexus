import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import hud from '../nex-v2/i18n';
import '../nex-v2/nexCompanionMessages';
import '../nex-v2/nexPanelMessages';
import '../nex-v2/nexHistoryMessages';
import '../nex-v2/nexRoutineMessages';
import '../nex-v2/nexNotesMessages';
import '../nex-v2/nexSourceMessages';
import '../nex-v2/nexMeetingMessages';
import '../nex-v2/nexWritingEntry';
import '../nex-v2/nexWritingMessages';
import '../nex-v2/nexMaestroMessages';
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
  it('resolves literal keys in the Workspace and standalone HUD catalogs', () => {
    const files = walk(join(__dirname, '..'));
    const enKeys = new Set(flatten(en));
    const missingKeys = new Set<string>();
    for (const file of files) {
      const src = readFileSync(file, 'utf8');
      if (file.includes(join('src', 'nex-v2'))) {
        const translators = new Map([['t', 'translation']]);
        for (const fixed of src.matchAll(
          /const\s+(\w+)\s*=\s*\w+\.getFixedT\([^,]+,\s*['"]([\w-]+)['"]/g,
        )) {
          translators.set(fixed[1], fixed[2]);
        }
        for (const binding of src.matchAll(
          /\{\s*t(?:\s*:\s*(\w+))?[^}]*\}\s*=\s*useTranslation\(['"]([\w-]+)['"]\)/g,
        )) {
          translators.set(binding[1] ?? 't', binding[2]);
        }
        for (const call of src.matchAll(/\b(\w+)\(\s*['"]([\w.:-]+)['"]/g)) {
          const namespace = translators.get(call[1]);
          if (!namespace || call[2].endsWith('.')) continue;
          const [ns, key] = call[2].includes(':') ? call[2].split(':') : [namespace, call[2]];
          for (const locale of ['pt-BR', 'en', 'es']) {
            const has = (name: string) => typeof hud.getResource(locale, ns, name) === 'string';
            if (!has(key) && !(has(key + '_one') && has(key + '_other')))
              missingKeys.add(locale + '/' + ns + ':' + key);
          }
        }
        continue;
      }
      for (const call of src.matchAll(/\bt\(\s*['"]([\w.:-]+)['"]/g)) {
        if (!enKeys.has(call[1])) missingKeys.add(call[1]);
      }
    }
    // Calls built by string concatenation (t('ns.prefix.' + value)) extract
    // as a key ending in a dot: they cannot be statically verified here and
    // are tracked separately instead of failing the gate.
    const missing = [...missingKeys].filter((k) => !k.endsWith('.')).sort();
    // Strict gate: every t() key must resolve in the en catalog. Inline
    // fallbacks remain allowed at call sites, but the key itself must exist
    // — a raw key shown to the user is a bug, and parity between locales is
    // enforced by i18n.test.ts.
    if (missing.length > 0) console.log('STRICT-MISSING:', JSON.stringify(missing));
    expect(missing).toEqual([]);
  });
});
