// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { describe, expect, it, vi } from 'vitest';
import { renderToStaticMarkup } from 'react-dom/server';
import '../../i18n';
import { parseUnifiedPatchSideBySide, SideBySideDiff } from './SideBySideDiff';

const patch = [
  'diff --git a/main.go b/main.go',
  'index 111..222 100644',
  '--- a/main.go',
  '+++ b/main.go',
  '@@ -1,2 +1,3 @@',
  ' package main',
  '-func old() {}',
  '+func main() {}',
  '+fmt.Println("x")',
  ' ',
].join('\n');

describe('parseUnifiedPatchSideBySide', () => {
  it('pairs del/add runs and keeps leftovers in their own column', () => {
    const rows = parseUnifiedPatchSideBySide(patch);
    const kinds = rows.map((r) => r.kind);
    expect(kinds).toContain('meta');
    expect(kinds).toContain('hunk');
    expect(kinds).toContain('context');
    // del(+add) pair then lone add
    const pair = rows.find((r) => r.kind === 'pair');
    expect(pair?.left).toBe('func old() {}');
    expect(pair?.right).toBe('func main() {}');
    const loneAdd = rows.filter((r) => r.kind === 'add');
    expect(loneAdd).toHaveLength(1);
    expect(loneAdd[0].right).toBe('fmt.Println("x")');
  });

  it('numbers context lines monotonically', () => {
    const rows = parseUnifiedPatchSideBySide(patch).filter((r) => r.kind === 'context');
    expect(rows[0].leftNo).toBe(1);
    expect(rows[0].rightNo).toBe(1);
  });
});

describe('line numbers of changed lines', () => {
  it('numbers removed and added lines on their own side', () => {
    const rows = parseUnifiedPatchSideBySide(patch);
    const pair = rows.find((r) => r.kind === 'pair');
    expect([pair?.leftNo, pair?.rightNo]).toEqual([2, 2]);
    expect(rows.find((r) => r.kind === 'add')?.rightNo).toBe(3);
  });

  it('offers a line to be commented, by the number a person sees', () => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    const node = document.body.appendChild(document.createElement('div'));
    const root = createRoot(node);
    const pick = vi.fn();
    act(() => root.render(<SideBySideDiff patch={patch} onPickLine={pick} />));
    const line = [...node.querySelectorAll('button')].find(
      (item) => item.getAttribute('aria-label') === 'Comentar a linha 3',
    );
    act(() => line!.click());
    expect(pick).toHaveBeenCalledWith(3);
    act(() => root.unmount());
    node.remove();
  });
});

describe('lines that look like something else', () => {
  it('keeps counting past removed and added lines that start like file headers', () => {
    const rows = parseUnifiedPatchSideBySide(
      [
        '--- a/q.sql',
        '+++ b/q.sql',
        '@@ -1,2 +1,2 @@',
        '--- old comment',
        '+++ mark',
        ' select',
      ].join('\n'),
    );
    const last = rows[rows.length - 1];
    expect([last.leftNo, last.rightNo]).toEqual([2, 2]);
    expect(rows.find((r) => r.kind === 'pair')?.left).toBe('-- old comment');
  });

  it('adds no row for the newline that ends a patch', () => {
    const rows = parseUnifiedPatchSideBySide('@@ -1 +1 @@\n-a\n+b\n');
    expect(rows.map((r) => r.kind)).toEqual(['hunk', 'pair']);
  });

  it('offers only lines of the file as it is now', () => {
    const html = renderToStaticMarkup(
      <SideBySideDiff patch={'@@ -1,2 +1 @@\n-gone\n kept'} onPickLine={vi.fn()} />,
    );
    expect(html.match(/<button/g)).toHaveLength(1);
  });
});

describe('SideBySideDiff rendering', () => {
  it('renders a two-column table with del/add highlighting', () => {
    const html = renderToStaticMarkup(<SideBySideDiff patch={patch} />);
    expect(html).toContain('func main() {}');
    expect(html).toContain('func old() {}');
    // Cell classes for del/add survive SSR.
    expect(html).toMatch(/cellDel|cellAdd/);
  });
});
