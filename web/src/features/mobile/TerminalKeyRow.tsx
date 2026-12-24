import React from 'react';
import { useTranslation } from 'react-i18next';
import { ArrowDown, ArrowLeft, ArrowRight, ArrowUp, CornerDownLeft } from 'lucide-react';
import type { TerminalKey } from './terminalKeys';
import styles from './PhoneTerminal.module.scss';

/** Keys a phone keyboard does not have. */
export const TerminalKeyRow: React.FC<{
  ctrl: boolean;
  onCtrl: (pressed: boolean) => void;
  onKey: (key: TerminalKey) => void;
}> = ({ ctrl, onCtrl, onKey }) => {
  const { t } = useTranslation();
  const key = (id: TerminalKey, label: string, face: React.ReactNode) => (
    <button
      type="button"
      aria-label={label}
      // Keeps the keyboard open: the field must not lose focus.
      onPointerDown={(event) => event.preventDefault()}
      onClick={() => onKey(id)}
    >
      {face}
    </button>
  );
  return (
    <div className={styles.keys} role="toolbar" aria-label={t('mobile.keys.label')}>
      {key('esc', 'Esc', 'Esc')}
      {key('up', t('mobile.keys.up'), <ArrowUp size={18} aria-hidden="true" />)}
      {key('down', t('mobile.keys.down'), <ArrowDown size={18} aria-hidden="true" />)}
      {key('enter', 'Enter', <CornerDownLeft size={18} aria-hidden="true" />)}
      {key('tab', 'Tab', 'Tab')}
      {key('shiftTab', 'Shift + Tab', <span className={styles.shiftTab}>⇧ Tab</span>)}
      <button
        type="button"
        aria-pressed={ctrl}
        onPointerDown={(event) => event.preventDefault()}
        onClick={() => onCtrl(!ctrl)}
      >
        Ctrl
      </button>
      {key('interrupt', 'Ctrl + C', '^C')}
      {key('left', t('mobile.keys.left'), <ArrowLeft size={18} aria-hidden="true" />)}
      {key('right', t('mobile.keys.right'), <ArrowRight size={18} aria-hidden="true" />)}
    </div>
  );
};
