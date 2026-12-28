import React, { useId, useLayoutEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  ArrowDown,
  ArrowDownToLine,
  ArrowLeft,
  ArrowRight,
  ArrowUp,
  CornerDownLeft,
  SlidersHorizontal,
  Zap,
} from 'lucide-react';
import { DEV_SYMBOLS, type TerminalKey } from './terminalKeys';
import { resolveHarnessProfile, type HarnessShortcut } from './terminalProfiles';
import styles from './PhoneTerminal.module.scss';

type ExtraTab = 'nav' | 'symbols' | 'harness';
const EXTRA_TABS: readonly ExtraTab[] = ['nav', 'symbols', 'harness'];

/** Keeps common keys visible and reveals navigation, dev symbols, and harness shortcuts on demand. */
export const TerminalKeyRow: React.FC<{
  editing: boolean;
  ctrl: boolean;
  alt?: boolean;
  provider?: string;
  onCtrl: (pressed: boolean) => void;
  onAlt?: (pressed: boolean) => void;
  onKey: (key: TerminalKey) => void;
  onText?: (text: string) => void;
  onShortcut?: (shortcut: HarnessShortcut) => void;
  onOpenCommands?: () => void;
  onHideKeyboard?: () => void;
  /** Keeps the row stable during reconnects without exposing terminal keys. */
  minimal?: boolean;
  children: React.ReactNode;
}> = ({
  editing,
  ctrl,
  alt = false,
  provider,
  onCtrl,
  onAlt,
  onKey,
  onText,
  onShortcut,
  onOpenCommands,
  onHideKeyboard,
  minimal = false,
  children,
}) => {
  const { t } = useTranslation();
  const [expanded, setExpanded] = useState(false);
  const [extraTab, setExtraTab] = useState<ExtraTab>('nav');
  const extraId = useId();
  const tabRefs = useRef<Partial<Record<ExtraTab, HTMLButtonElement | null>>>({});
  const rowRef = useRef<HTMLDivElement>(null);
  const profile = resolveHarnessProfile(provider);

  // Both modes share one scrollable row: without this, the other mode's keys
  // open already scrolled, with the first ones out of a narrow screen.
  useLayoutEffect(() => {
    if (rowRef.current) rowRef.current.scrollLeft = 0;
  }, [editing, minimal]);

  const preventBlur = (event: React.PointerEvent) => event.preventDefault();

  const handleTabKeyDown = (event: React.KeyboardEvent, index: number) => {
    if (event.key !== 'ArrowRight' && event.key !== 'ArrowLeft') return;
    event.preventDefault();
    const delta = event.key === 'ArrowRight' ? 1 : -1;
    const nextTab = EXTRA_TABS[(index + delta + EXTRA_TABS.length) % EXTRA_TABS.length];
    setExtraTab(nextTab);
    tabRefs.current[nextTab]?.focus();
  };

  const key = (id: TerminalKey, label: string, face: React.ReactNode) => (
    <button
      type="button"
      className={styles.key}
      aria-label={label}
      onPointerDown={preventBlur}
      onClick={() => onKey(id)}
    >
      {face}
    </button>
  );

  return (
    <div
      className={styles.tools}
      role="group"
      aria-label={t(minimal ? 'mobile.terminal' : 'mobile.keys.label')}
    >
      <div className={styles.toolsBar}>
        <div ref={rowRef} className={styles.toolsRow}>
          {!minimal && !editing && (
            <>
              {key('tab', 'Tab', 'Tab')}
              <button
                type="button"
                className={styles.key}
                aria-pressed={ctrl}
                onPointerDown={preventBlur}
                onClick={() => onCtrl(!ctrl)}
              >
                Ctrl
              </button>
              {key('esc', 'Esc', 'Esc')}
              <button
                type="button"
                className={styles.key}
                aria-label={t('mobile.keys.more')}
                aria-expanded={expanded}
                aria-controls={extraId}
                onPointerDown={preventBlur}
                onClick={() => setExpanded((open) => !open)}
              >
                <SlidersHorizontal size={18} strokeWidth={1.75} aria-hidden="true" />
              </button>
            </>
          )}
          {!minimal && editing && (
            <>
              {onOpenCommands ? (
                <button
                  type="button"
                  className={styles.key}
                  aria-label={t('mobile.commandsSheet.open')}
                  onPointerDown={preventBlur}
                  onClick={onOpenCommands}
                >
                  <Zap size={18} strokeWidth={1.75} aria-hidden="true" />
                </button>
              ) : null}
              {key('esc', 'Esc', 'Esc')}
              {key('shiftTab', 'Shift + Tab', '⇧ Tab')}
              <button
                type="button"
                className={styles.key}
                aria-pressed={ctrl}
                onPointerDown={preventBlur}
                onClick={() => onCtrl(!ctrl)}
              >
                Ctrl
              </button>
              {key('interrupt', 'Ctrl + C', '^C')}
            </>
          )}
          {children}
          {!minimal && !editing && (
            <>
              {key('up', t('mobile.keys.up'), <ArrowUp size={18} aria-hidden="true" />)}
              {key('down', t('mobile.keys.down'), <ArrowDown size={18} aria-hidden="true" />)}
              {key('interrupt', 'Ctrl + C', '^C')}
              {key('shiftTab', 'Shift + Tab', '⇧ Tab')}
              {key('pageUp', 'Page Up', 'PgUp')}
              {key('pageDown', 'Page Down', 'PgDn')}
              {onOpenCommands ? (
                <button
                  type="button"
                  className={styles.key}
                  aria-label={t('mobile.commandsSheet.open')}
                  onPointerDown={preventBlur}
                  onClick={onOpenCommands}
                >
                  <Zap size={18} strokeWidth={1.75} aria-hidden="true" />
                </button>
              ) : null}
              {onAlt ? (
                <button
                  type="button"
                  className={styles.key}
                  aria-pressed={alt}
                  onPointerDown={preventBlur}
                  onClick={() => onAlt(!alt)}
                >
                  Alt
                </button>
              ) : null}
              {key('shiftEnter', 'Shift + Enter', '⇧↵')}
              {onHideKeyboard ? (
                <button
                  type="button"
                  className={styles.key}
                  aria-label={t('mobile.hideKeyboard')}
                  onPointerDown={preventBlur}
                  onClick={onHideKeyboard}
                >
                  <ArrowDownToLine size={18} strokeWidth={1.75} aria-hidden="true" />
                </button>
              ) : null}
            </>
          )}
        </div>
        {!minimal && (
          <button
            type="button"
            className={`${styles.key} ${styles.keyPrimary}`}
            aria-label="Enter"
            onPointerDown={preventBlur}
            onClick={() => onKey('enter')}
          >
            <CornerDownLeft size={18} strokeWidth={2} aria-hidden="true" />
            <span className={styles.keyPrimaryLabel}>Enter</span>
          </button>
        )}
      </div>
      {!minimal && !editing && (
        <div id={extraId} className={styles.extraKeys} hidden={!expanded}>
          <div className={styles.extraTabs} role="tablist" aria-label={t('mobile.keys.more')}>
            {EXTRA_TABS.map((tabId, index) => (
              <button
                key={tabId}
                ref={(el) => {
                  tabRefs.current[tabId] = el;
                }}
                id={`${extraId}-tab-${tabId}`}
                type="button"
                role="tab"
                className={styles.extraTab}
                aria-selected={extraTab === tabId}
                aria-controls={`${extraId}-panel`}
                tabIndex={extraTab === tabId ? 0 : -1}
                onKeyDown={(event) => handleTabKeyDown(event, index)}
                onPointerDown={preventBlur}
                onClick={() => setExtraTab(tabId)}
              >
                {tabId === 'harness' ? profile.name : t(`mobile.keys.tab.${tabId}`)}
              </button>
            ))}
          </div>
          <div
            id={`${extraId}-panel`}
            role="tabpanel"
            aria-labelledby={`${extraId}-tab-${extraTab}`}
            className={styles.extraGrid}
          >
            {extraTab === 'nav' ? (
              <>
                {key('left', t('mobile.keys.left'), <ArrowLeft size={18} aria-hidden="true" />)}
                {key('right', t('mobile.keys.right'), <ArrowRight size={18} aria-hidden="true" />)}
                {key('shiftLeft', 'Shift + ←', '⇧ ←')}
                {key('shiftUp', 'Shift + ↑', '⇧ ↑')}
                {key('shiftDown', 'Shift + ↓', '⇧ ↓')}
                {key('shiftRight', 'Shift + →', '⇧ →')}
                {key('home', 'Home', 'Home')}
                {key('end', 'End', 'End')}
                {key('doubleEsc', 'Esc Esc', 'Esc×2')}
                {key('eof', 'Ctrl + D', '^D')}
                {key('clearScreen', 'Ctrl + L', '^L')}
                {key('reverseSearch', 'Ctrl + R', '^R')}
                {key('killLine', 'Ctrl + U', '^U')}
                {key('killWord', 'Ctrl + W', '^W')}
              </>
            ) : null}
            {extraTab === 'symbols' ? (
              <>
                {DEV_SYMBOLS.map((symbol) => (
                  <button
                    key={symbol}
                    type="button"
                    className={styles.key}
                    aria-label={symbol}
                    onPointerDown={preventBlur}
                    onClick={() => onText?.(symbol)}
                  >
                    {symbol}
                  </button>
                ))}
                {key('altLt', 'Alt + <', 'Alt+<')}
                {key('altGt', 'Alt + >', 'Alt+>')}
              </>
            ) : null}
            {extraTab === 'harness' ? (
              <>
                {profile.shortcuts.map((shortcut) => (
                  <button
                    key={shortcut.id}
                    type="button"
                    className={styles.key}
                    title={t(shortcut.descriptionKey)}
                    onPointerDown={preventBlur}
                    onClick={() => {
                      if (onShortcut) onShortcut(shortcut);
                      else if (shortcut.key) onKey(shortcut.key);
                      else if (shortcut.sequence) onText?.(shortcut.sequence);
                    }}
                  >
                    {shortcut.label}
                  </button>
                ))}
              </>
            ) : null}
          </div>
        </div>
      )}
    </div>
  );
};
