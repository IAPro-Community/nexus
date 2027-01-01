import React from 'react';
import { ArrowDown, ArrowUp, Zap } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import type { TerminalKey } from './terminalKeys';
import type { OrderableKey } from './terminalKeyOrder';
import styles from './PhoneTerminal.module.scss';

export interface RowKeyOptions {
  alt: boolean;
  onAlt?: (pressed: boolean) => void;
  onKey: (key: TerminalKey) => void;
  onOpenCommands?: () => void;
}

/** The orderable keys this screen can offer, with the name shown when ordering. */
export function useRowKeys({ alt, onAlt, onKey, onOpenCommands }: RowKeyOptions) {
  const { t } = useTranslation();
  const preventBlur = (event: React.PointerEvent) => event.preventDefault();
  const button = (label: string, face: React.ReactNode, press: () => void, pressed?: boolean) => ({
    label,
    node: (
      <button
        type="button"
        className={styles.key}
        aria-label={label}
        aria-pressed={pressed}
        onPointerDown={preventBlur}
        onClick={press}
      >
        {face}
      </button>
    ),
  });
  const send = (id: TerminalKey, label: string, face: React.ReactNode) =>
    button(label, face, () => onKey(id));

  const keys: Partial<Record<OrderableKey, { label: string; node: React.ReactNode }>> = {
    up: send('up', t('mobile.keys.up'), <ArrowUp size={18} aria-hidden="true" />),
    down: send('down', t('mobile.keys.down'), <ArrowDown size={18} aria-hidden="true" />),
    interrupt: send('interrupt', 'Ctrl + C', '^C'),
    shiftTab: send('shiftTab', 'Shift + Tab', '⇧ Tab'),
    pageUp: send('pageUp', 'Page Up', 'PgUp'),
    pageDown: send('pageDown', 'Page Down', 'PgDn'),
    shiftEnter: send('shiftEnter', 'Shift + Enter', '⇧↵'),
  };
  if (onOpenCommands) {
    keys.commands = button(
      t('mobile.commandsSheet.open'),
      <Zap size={18} strokeWidth={1.75} aria-hidden="true" />,
      onOpenCommands,
    );
  }
  if (onAlt) keys.alt = button('Alt', 'Alt', () => onAlt(!alt), alt);
  return keys;
}
