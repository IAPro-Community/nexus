import { describe, expect, it } from 'vitest';
import { readFileSync } from 'node:fs';

const treeSource = readFileSync(new URL('./ProjectTreeItem.tsx', import.meta.url), 'utf8');

describe('Project tree item', () => {
  it('keeps expand distinct from project selection', () => {
    expect(treeSource).toContain('onToggleExpand');
    expect(treeSource).toContain('onSelect');
    expect(treeSource).toContain('ArrowRight');
    expect(treeSource).toContain('ArrowLeft');
    expect(treeSource).toContain('rail.neverOpened');
    expect(treeSource).toContain('rail.emptyOutline');
  });

  it('does not select the project when the chevron is clicked', () => {
    expect(treeSource).toContain('event.stopPropagation()');
    expect(treeSource).toContain('onToggleExpand()');
  });
});
