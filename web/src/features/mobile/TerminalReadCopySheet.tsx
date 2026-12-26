import React, { useMemo, useState } from 'react';
import { Copy } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, Dialog, EmptyState } from '../../design-system';
import styles from './TerminalReadCopySheet.module.scss';

/** Native scrollable buffer viewer so mobile users can scroll and copy simultaneously. */
export const TerminalReadCopySheet: React.FC<{
  open: boolean;
  onClose: () => void;
  getVisibleText: () => string;
  lines: string[];
}> = ({ open, onClose, getVisibleText, lines }) => {
  const { t } = useTranslation();
  const [query, setQuery] = useState('');
  const [rangeStart, setRangeStart] = useState<number | null>(null);
  const [rangeEnd, setRangeEnd] = useState<number | null>(null);
  const [feedback, setFeedback] = useState('');

  const indexed = useMemo(() => {
    const q = query.trim().toLowerCase();
    const mapped = lines.map((text, index) => ({ index, text }));
    return q ? mapped.filter((entry) => entry.text.toLowerCase().includes(q)) : mapped;
  }, [lines, query]);

  const selectionBounds = useMemo(() => {
    if (rangeStart === null) return null;
    const end = rangeEnd ?? rangeStart;
    return { from: Math.min(rangeStart, end), to: Math.max(rangeStart, end) };
  }, [rangeEnd, rangeStart]);

  const selectedCount = selectionBounds ? selectionBounds.to - selectionBounds.from + 1 : 0;

  const copyString = async (text: string) => {
    if (!text.trim()) {
      setFeedback(t('mobile.copyEmpty'));
      return;
    }
    try {
      if (!navigator.clipboard?.writeText) throw new Error('clipboard unavailable');
      await navigator.clipboard.writeText(text);
      setFeedback(t('mobile.copiedTerminal'));
    } catch {
      setFeedback(t('mobile.copyFailed'));
    }
  };

  const toggleLine = (lineIndex: number) => {
    if (rangeStart === null || rangeEnd !== null) {
      setRangeStart(lineIndex);
      setRangeEnd(null);
      return;
    }
    setRangeEnd(lineIndex);
  };

  const copyRange = () => {
    if (!selectionBounds) return;
    const text = lines.slice(selectionBounds.from, selectionBounds.to + 1).join('\n');
    void copyString(text);
  };

  return (
    <Dialog open={open} full title={t('mobile.reader.title')} onClose={onClose}>
      <div className={styles.sheet}>
        <div className={styles.controls}>
          <div className={styles.searchRow}>
            <input
              type="search"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder={t('mobile.reader.searchPlaceholder')}
              aria-label={t('mobile.reader.searchPlaceholder')}
            />
            <span>{t('mobile.reader.matches', { count: indexed.length })}</span>
          </div>
          <div className={styles.actions}>
            <Button onClick={() => void copyString(getVisibleText())}>
              <Copy size={16} aria-hidden="true" />
              {t('mobile.reader.copyVisible')}
            </Button>
            <Button onClick={() => void copyString(lines.slice(-30).join('\n'))}>
              {t('mobile.reader.copyLast30')}
            </Button>
            {selectionBounds ? (
              <>
                <Button tone="brand" onClick={copyRange}>
                  {t('mobile.reader.copyRange', { count: selectedCount })}
                </Button>
                <Button
                  onClick={() => {
                    setRangeStart(null);
                    setRangeEnd(null);
                  }}
                >
                  {t('mobile.reader.clearRange')}
                </Button>
              </>
            ) : null}
          </div>
          <p className={styles.hint}>{t('mobile.reader.hint')}</p>
          <p className={styles.feedback} role="status" aria-live="polite" aria-atomic="true">
            {feedback}
          </p>
        </div>
        {indexed.length === 0 ? (
          <EmptyState title={t('mobile.reader.empty')} />
        ) : (
          <div className={styles.scroller} role="region" aria-label={t('mobile.reader.title')}>
            <ul className={styles.list}>
              {indexed.map(({ index, text }) => {
                const selected = Boolean(
                  selectionBounds && index >= selectionBounds.from && index <= selectionBounds.to,
                );
                return (
                  <li key={index}>
                    <button
                      type="button"
                      className={styles.lineBtn}
                      data-selected={selected}
                      aria-pressed={selected}
                      onClick={() => toggleLine(index)}
                    >
                      <span className={styles.lineNo} aria-hidden="true">
                        {index + 1}
                      </span>
                      <span className={styles.lineText}>{text || ' '}</span>
                    </button>
                  </li>
                );
              })}
            </ul>
          </div>
        )}
      </div>
    </Dialog>
  );
};

export default TerminalReadCopySheet;
