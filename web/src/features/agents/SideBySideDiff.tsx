import React, { useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import styles from './SideBySideDiff.module.scss';

export interface DiffSideRow {
  kind: 'add' | 'del' | 'pair' | 'context' | 'hunk' | 'meta';
  left?: string;
  right?: string;
  leftNo?: number;
  rightNo?: number;
}

const HUNK_HEADER = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@/;

/**
 * Parses one file's unified patch into side-by-side rows. Pairing rule:
 * consecutive del/add runs pair 1:1 by index; leftover deletions render with
 * an empty right cell and leftover additions with an empty left cell.
 */
export function parseUnifiedPatchSideBySide(patch: string): DiffSideRow[] {
  const rows: DiffSideRow[] = [];
  let leftNo = 0;
  let rightNo = 0;
  // The newline that ends a patch is not one more line.
  const lines = (patch || '').replace(/\n$/, '').split('\n');
  // Past a hunk header, "--- x" is the removed line "-- x", not a file header.
  let inHunk = false;

  let index = 0;
  while (index < lines.length) {
    const line = lines[index];

    if (line.startsWith('@@')) {
      inHunk = true;
      const m = HUNK_HEADER.exec(line);
      if (m) {
        leftNo = Number(m[1]);
        rightNo = Number(m[2]);
      }
      rows.push({ kind: 'hunk', left: line });
      index += 1;
      continue;
    }
    if (line.startsWith('diff --git')) inHunk = false;
    if (
      !inHunk &&
      (line.startsWith('diff --git') ||
        line.startsWith('index ') ||
        line.startsWith('--- ') ||
        line.startsWith('+++ ') ||
        line.startsWith('rename ') ||
        line.startsWith('similarity ') ||
        line.startsWith('new file mode') ||
        line.startsWith('deleted file mode'))
    ) {
      rows.push({ kind: 'meta', left: line });
      index += 1;
      continue;
    }
    if (line.startsWith('-')) {
      // Collect the del run and pair with the following add run.
      const dels: [string, number][] = [];
      while (index < lines.length && lines[index].startsWith('-')) {
        dels.push([lines[index].slice(1), leftNo++]);
        index += 1;
      }
      const adds: [string, number][] = [];
      while (index < lines.length && lines[index].startsWith('+')) {
        adds.push([lines[index].slice(1), rightNo++]);
        index += 1;
      }
      const len = Math.max(dels.length, adds.length);
      for (let i = 0; i < len; i += 1) {
        const [left, removed] = dels[i] ?? [];
        const [right, added] = adds[i] ?? [];
        const kind = left === undefined ? 'add' : right === undefined ? 'del' : 'pair';
        rows.push({ kind, left, right, leftNo: removed, rightNo: added });
      }
      continue;
    }
    if (line.startsWith('+')) {
      rows.push({ kind: 'add', right: line.slice(1), rightNo: rightNo++ });
      index += 1;
      continue;
    }
    if (line.startsWith(' ') || line === '') {
      rows.push({
        kind: 'context',
        left: line.slice(1),
        right: line.slice(1),
        leftNo: leftNo++,
        rightNo: rightNo++,
      });
      index += 1;
      continue;
    }
    // "\ No newline at end of file" and anything else: meta.
    rows.push({ kind: 'meta', left: line });
    index += 1;
  }
  return rows;
}

export const SideBySideDiff: React.FC<{
  patch: string;
  /** When given, a line number starts a note about that line. */
  onPickLine?: (line: number) => void;
}> = ({ patch, onPickLine }) => {
  const { t } = useTranslation();
  const rows = useMemo(() => parseUnifiedPatchSideBySide(patch), [patch]);

  // Only the file as it is now: a removed line's number names another line today.
  const number = (line: number | undefined) =>
    onPickLine && line !== undefined ? (
      <button
        type="button"
        className={styles.pick}
        aria-label={t('agents.diffDialog.commentLine', { line })}
        onClick={() => onPickLine(line)}
      >
        {line}
      </button>
    ) : (
      (line ?? '')
    );

  return (
    <div
      className={styles.sideBySide}
      data-pick={onPickLine ? '' : undefined}
      role="table"
      aria-label={t('agents.diffDialog.sideBySide')}
    >
      {rows.map((row, index) => {
        if (row.kind === 'hunk') {
          return (
            <div key={index} className={styles.hunkHeader}>
              {row.left}
            </div>
          );
        }
        if (row.kind === 'meta') {
          return (
            <div key={index} className={styles.metaLine}>
              {row.left}
            </div>
          );
        }
        const leftKind =
          row.kind === 'pair' || row.kind === 'del' || row.kind === 'context' ? row.kind : '';
        const rightKind =
          row.kind === 'pair' || row.kind === 'add' || row.kind === 'context' ? row.kind : '';
        return (
          <div key={index} className={styles.sideRow}>
            <span className={`${styles.lineNo} ${leftKind === 'del' ? styles.lineDel : ''}`}>
              {row.leftNo ?? ''}
            </span>
            <span className={`${styles.lineNo} ${rightKind === 'add' ? styles.lineAdd : ''}`}>
              {number(row.rightNo)}
            </span>
            <span className={`${styles.cell} ${leftKind === 'del' ? styles.cellDel : ''}`}>
              {row.left ?? ''}
            </span>
            <span className={`${styles.cell} ${rightKind === 'add' ? styles.cellAdd : ''}`}>
              {row.right ?? ''}
            </span>
          </div>
        );
      })}
    </div>
  );
};
