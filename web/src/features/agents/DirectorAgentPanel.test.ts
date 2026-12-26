import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const directorSource = readFileSync(
  join(dirname(fileURLToPath(import.meta.url)), 'DirectorAgentPanel.tsx'),
  'utf8',
);

describe('Agent Inspector contract', () => {
  it('projects observed status, identity, evidence, quota and lineage', () => {
    expect(directorSource).toContain("t('director.quotaStatus')");
    expect(directorSource).toContain("t('director.quotaSource')");
    expect(directorSource).toContain("t('director.quotaRemaining')");
    expect(directorSource).toContain("t('director.lineageTitle')");
    expect(directorSource).toContain('view.workspace');
    expect(directorSource).toContain('view.worktree');
    expect(directorSource).toContain("t('director.observedState')");
  });

  it('never projects provider session identifiers in the Inspector', () => {
    expect(directorSource).not.toContain('source_session');
    expect(directorSource).not.toContain('target_session');
    expect(directorSource).not.toContain('provider_session');
  });
});
