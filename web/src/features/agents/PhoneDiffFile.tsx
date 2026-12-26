import React from 'react';
import { useTranslation } from 'react-i18next';
import styles from './PhoneDiffReview.module.scss';

type LineKind = 'add' | 'del' | 'hunk' | 'context';

/** Header lines repeat what the screen title already says. */
const HEADER =
  /^(?:diff --git |index |--- |\+\+\+ |new file mode |deleted file mode |similarity |rename )/;

export function patchLines(patch: string): Array<{ kind: LineKind; text: string }> {
  const lines = patch.replace(/\n$/, '').split('\n');
  const start = lines.findIndex((line) => line.startsWith('@@'));
  return lines
    .filter((line, index) => (start < 0 || index >= start ? true : !HEADER.test(line)))
    .map((text) => ({
      kind: text.startsWith('@@')
        ? 'hunk'
        : text.startsWith('+')
          ? 'add'
          : text.startsWith('-')
            ? 'del'
            : 'context',
      text,
    }));
}

/** One file, always unified: two columns do not fit a phone. */
export const PhoneDiffFile: React.FC<{ patch?: string }> = ({ patch }) => {
  const { t } = useTranslation();
  if (!patch) return <p className={styles.note}>{t('mobile.review.noPatch')}</p>;
  return (
    <pre className={styles.patch}>
      {patchLines(patch).map((line, index) => (
        <span key={index} data-kind={line.kind}>
          {line.text || ' '}
        </span>
      ))}
    </pre>
  );
};
