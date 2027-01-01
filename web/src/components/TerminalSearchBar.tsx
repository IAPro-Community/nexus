import React, { useCallback, useEffect, useState, type MutableRefObject } from 'react';
import { ArrowDown, ArrowUp, XSquare } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import type { SearchAddon } from 'xterm-addon-search';
import styles from './TerminalSearchBar.module.scss';

// xterm paints matches itself and only takes literal colours.
const decorations = {
  matchBackground: '#5f4b1f',
  activeMatchBackground: '#8a6d1f',
  matchOverviewRuler: '#b58900',
  activeMatchColorOverviewRuler: '#d4a017',
};

/** Finds text in a terminal's scrollback, which the browser's own search cannot see. */
export const TerminalSearchBar: React.FC<{
  addon: MutableRefObject<SearchAddon | null>;
  onClose: () => void;
}> = ({ addon, onClose }) => {
  const { t } = useTranslation();
  const [query, setQuery] = useState('');
  const [caseSensitive, setCaseSensitive] = useState(false);

  const run = useCallback(
    (direction: 'next' | 'previous') => {
      if (!query) return;
      try {
        const options = { caseSensitive, decorations };
        if (direction === 'next') addon.current?.findNext(query, options);
        else addon.current?.findPrevious(query, options);
      } catch {
        // Searching a buffer that is being torn down finds nothing.
      }
    },
    [addon, caseSensitive, query],
  );

  useEffect(() => run('next'), [run]);

  const close = () => {
    try {
      addon.current?.clearDecorations();
    } catch {
      // Already disposed with the terminal.
    }
    onClose();
  };

  return (
    <div className={styles.bar} role="search">
      <input
        type="text"
        value={query}
        onChange={(event) => setQuery(event.target.value)}
        onKeyDown={(event) => {
          if (event.key === 'Enter') {
            event.preventDefault();
            run(event.shiftKey ? 'previous' : 'next');
          } else if (event.key === 'Escape') {
            event.preventDefault();
            close();
          }
        }}
        placeholder={t('terminal.searchPlaceholder')}
        aria-label={t('terminal.search')}
        className={styles.input}
        autoFocus
      />
      <button
        type="button"
        className={styles.button}
        onClick={() => run('previous')}
        title={t('terminal.searchPrevious')}
        aria-label={t('terminal.searchPrevious')}
      >
        <ArrowUp size={12} />
      </button>
      <button
        type="button"
        className={styles.button}
        onClick={() => run('next')}
        title={t('terminal.searchNext')}
        aria-label={t('terminal.searchNext')}
      >
        <ArrowDown size={12} />
      </button>
      <button
        type="button"
        className={styles.button}
        onClick={() => setCaseSensitive((value) => !value)}
        title={t('terminal.searchCaseSensitive')}
        aria-label={t('terminal.searchCaseSensitive')}
        aria-pressed={caseSensitive}
      >
        Aa
      </button>
      <button
        type="button"
        className={styles.button}
        onClick={close}
        title={t('common.close')}
        aria-label={t('common.close')}
      >
        <XSquare size={12} />
      </button>
    </div>
  );
};
