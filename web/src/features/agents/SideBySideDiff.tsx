import React, { useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import styles from './ProjectDiffDialog.module.scss';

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
  const lines = (patch || '').split('\n');

  let index = 0;
  while (index < lines.length) {
    const line = lines[index];

    if (line.startsWith('@@')) {
      const m = HUNK_HEADER.exec(line);
      if (m) {
        leftNo = Number(m[1]);
        rightNo = Number(m[2]);
      }
      rows.push({ kind: 'hunk', left: line });
      index += 1;
      continue;
    }
    if (
      line.startsWith('diff --git') ||
      line.startsWith('index ') ||
      line.startsWith('--- ') ||
      line.startsWith('+++ ') ||
      line.startsWith('rename ') ||
      line.startsWith('similarity ') ||
      line.startsWith('new file mode') ||
      line.startsWith('deleted file mode')
    ) {
      rows.push({ kind: 'meta', left: line });
      index += 1;
      continue;
    }
    if (line.startsWith('-')) {
      // Collect the del run and pair with the following add run.
      const dels: string[] = [];
      while (index < lines.length && lines[index].startsWith('-')) {
        dels.push(lines[index].slice(1));
        leftNo += 1;
        index += 1;
      }
      const adds: string[] = [];
      while (index < lines.length && lines[index].startsWith('+')) {
        adds.push(lines[index].slice(1));
        rightNo += 1;
        index += 1;
      }
      const len = Math.max(dels.length, adds.length);
      for (let i = 0; i < len; i += 1) {
        if (i < dels.length && i < adds.length) {
          rows.push({
            kind: 'pair',
            left: dels[i],
            right: adds[i],
            leftNo: undefined,
            rightNo: undefined,
          });
        } else if (i < dels.length) {
          rows.push({ kind: 'del', left: dels[i] });
        } else {
          rows.push({ kind: 'add', right: adds[i] });
        }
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

export const SideBySideDiff: React.FC<{ patch: string }> = ({ patch }) => {
  const { t } = useTranslation();
  const rows = useMemo(() => parseUnifiedPatchSideBySide(patch), [patch]);

  return (
    <div className={styles.sideBySide} role="table" aria-label={t('agents.diffDialog.sideBySide')}>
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
              {row.rightNo ?? ''}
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
