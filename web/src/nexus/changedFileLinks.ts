import type { ILink, ILinkProvider, Terminal } from 'xterm';
import { logicalLineAt } from '../components/terminalLinks';

/** The files changed in the folder a terminal session works in. */
export interface ChangedFiles {
  workspace: string;
  files: string[];
}

const MENTION = /\/?(?:\.{1,2}\/)?(?:[\w@.+-]+\/)*[\w@+-][\w@.+-]*\.[A-Za-z0-9]{1,8}(?::\d+){0,2}/g;

/** The changed file a mention names, only when it can name no other. */
function changedFile(mention: string, { workspace, files }: ChangedFiles): string | undefined {
  let path = mention.replace(/(?::\d+)+$/, '');
  if (path.startsWith('/')) {
    if (!path.startsWith(`${workspace}/`)) return undefined;
    path = path.slice(workspace.length + 1);
  }
  path = path.replace(/^(?:\.\/)+/, '');
  if (files.includes(path)) return path;
  const ending = files.filter((file) => file.endsWith(`/${path}`));
  return ending.length === 1 ? ending[0] : undefined;
}

/**
 * Turns a path in the output into a link when it is one of the session's
 * changes. Anything that cannot be checked stays plain text.
 */
export function createChangedFileLinkProvider(
  term: Pick<Terminal, 'buffer'>,
  read: () => Promise<ChangedFiles | null>,
  open: (workspace: string, file: string) => void,
): ILinkProvider {
  return {
    provideLinks(bufferLineNumber, callback) {
      const buffer = term.buffer?.active;
      if (!buffer || bufferLineNumber < 1 || bufferLineNumber > buffer.length) {
        callback(undefined);
        return;
      }
      const { text, positions } = logicalLineAt(buffer, bufferLineNumber);
      const mentions = [...text.matchAll(MENTION)].filter((match) => {
        // A path inside a web address belongs to the address.
        const before = text.slice(0, match.index).split(/\s/).pop() ?? '';
        return !before.includes('://') && !before.endsWith(':/');
      });
      if (mentions.length === 0) {
        callback(undefined);
        return;
      }
      read().then(
        (changed) => {
          const links: ILink[] = [];
          for (const match of mentions) {
            const file = changed && changedFile(match[0], changed);
            const start = positions[match.index];
            const end = positions[match.index + match[0].length - 1];
            if (!file || !start || !end) continue;
            if (bufferLineNumber < start.y || bufferLineNumber > end.y) continue;
            links.push({
              range: { start, end },
              text: match[0],
              activate: () => open(changed.workspace, file),
            });
          }
          callback(links.length > 0 ? links : undefined);
        },
        () => callback(undefined),
      );
    },
  };
}
