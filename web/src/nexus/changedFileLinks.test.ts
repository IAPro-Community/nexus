import { describe, expect, it, vi } from 'vitest';
import type { IBufferCell, IBufferLine, ILink, Terminal } from 'xterm';
import { createChangedFileLinkProvider, type ChangedFiles } from './changedFileLinks';

const line = (text: string, isWrapped = false) =>
  ({
    isWrapped,
    length: text.length,
    getCell: (index: number) =>
      text[index] === undefined
        ? undefined
        : ({ getWidth: () => 1, getChars: () => text[index] } as IBufferCell),
  }) as IBufferLine;

const terminal = (...lines: IBufferLine[]) =>
  ({
    buffer: { active: { length: lines.length, getLine: (y: number) => lines[y] } },
  }) as unknown as Pick<Terminal, 'buffer'>;

const changed: ChangedFiles = {
  workspace: '/repo',
  files: ['src/app/main.go', 'web/a.tsx', 'docs/a.tsx'],
};

const linksOf = (
  term: Pick<Terminal, 'buffer'>,
  read: () => Promise<ChangedFiles | null>,
  open = vi.fn(),
) =>
  new Promise<ILink[]>((resolve) =>
    createChangedFileLinkProvider(term, read, open).provideLinks(1, (links) =>
      resolve(links ?? []),
    ),
  );

describe('files cited in the terminal', () => {
  it.each([
    ['edited src/app/main.go:12:3, done', 'src/app/main.go:12:3'],
    ['see ./src/app/main.go.', './src/app/main.go'],
    ['wrote /repo/src/app/main.go', '/repo/src/app/main.go'],
    ['the change is in main.go', 'main.go'],
  ])('links %s to the changed file', async (text, shown) => {
    const open = vi.fn();
    const links = await linksOf(terminal(line(text)), async () => changed, open);
    expect(links.map((link) => link.text)).toEqual([shown]);
    links[0].activate({} as MouseEvent, shown);
    expect(open).toHaveBeenCalledWith('/repo', 'src/app/main.go');
  });

  it.each([
    'unchanged src/app/other.go',
    'two files carry the name a.tsx',
    'outside /elsewhere/src/app/main.go',
    'see https://example.com/src/app/main.go',
  ])('offers nothing for: %s', async (text) => {
    expect(await linksOf(terminal(line(text)), async () => changed)).toEqual([]);
  });

  it('follows a path the terminal wrapped onto the next row', async () => {
    const links = await linksOf(
      terminal(line('edited src/app/ma'), line('in.go now', true)),
      async () => changed,
    );
    expect(links[0].range).toEqual({ start: { x: 8, y: 1 }, end: { x: 5, y: 2 } });
  });

  it('does not ask the computer about rows without a file name', async () => {
    const read = vi.fn(async () => changed);
    await linksOf(terminal(line('all tests passed. Done')), read);
    expect(read).not.toHaveBeenCalled();
  });

  it('offers nothing when the changes cannot be read', async () => {
    const failed = () => Promise.reject(new Error('refused'));
    expect(await linksOf(terminal(line('src/app/main.go')), failed)).toEqual([]);
  });
});
