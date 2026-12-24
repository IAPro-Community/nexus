import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

const source = readFileSync(new URL('./WorkspaceTaskbar.tsx', import.meta.url), 'utf8');

describe('Workspace taskbar version honesty', () => {
  it('does not fabricate Nexus versions before system info is loaded', () => {
    expect(source).not.toContain("|| '0.4.1'");
    expect(source).not.toContain("|| '0.1.25'");
    // "unknown" used to be rendered literally ("Nexus vunknown"); the version
    // is now omitted until the server reports a real one.
    expect(source).not.toContain("sysInfo?.nexus_version || 'unknown'");
    expect(source).toContain("sysInfo.nexus_version !== 'unknown'");
    expect(source).not.toContain('Maestro</strong>');
  });

  it('does not fabricate main as the active branch when branch data is unknown', () => {
    expect(source).not.toContain('currentBranch || project.default_branch');
    for (const component of [
      source,
      readFileSync(
        new URL('../features/overview/ProjectOverviewSurface.tsx', import.meta.url),
        'utf8',
      ),
      readFileSync(
        new URL('../features/projects/BranchSwitcherModal.tsx', import.meta.url),
        'utf8',
      ),
    ]) {
      expect(component).not.toContain('project.default_branch');
      expect(component).not.toContain('getProjectBranches(');
      expect(component).toContain('head.label');
    }
  });
});
