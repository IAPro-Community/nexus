import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

const source = [
  '../features/maestro/MaestroSurface.tsx',
  '../features/maestro/useMaestroCatalog.ts',
  '../features/settings/MaestroVersionNotice.tsx',
]
  .map((file) => readFileSync(new URL(file, import.meta.url), 'utf8'))
  .join('\n');

describe('Maestro UI honesty', () => {
  it('never fabricates a version or skills when Maestro is unavailable', () => {
    expect(source).not.toContain("|| '0.1.25'");
    expect(source).not.toContain('skill-saas-factory');
    expect(source).not.toContain('skill-security-hooks');
    expect(source).toContain('state?.catalog?.operational ?? status?.capabilities?.skills');
  });

  it('does not expose ASSIST / autonomous / off as workspace modes', () => {
    expect(source).not.toContain('modeAssist');
    expect(source).not.toContain('modeAutonomous');
    expect(source).not.toContain('modeOff');
    expect(source).not.toContain('ASSIST');
    expect(source).not.toContain('AUTONOMOUS');
    expect(source).not.toContain('ORCHESTRATE');
  });
});
