import React from 'react';
import { ArrowDown, ArrowUp } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, Dialog, IconButton } from '../../design-system';
import type { OrderableKey } from './terminalKeyOrder';
import styles from './TerminalKeyOrderDialog.module.scss';

/** Moves keys one position at a time, which works by touch and by keyboard. */
export const TerminalKeyOrderDialog: React.FC<{
  open: boolean;
  items: Array<{ id: OrderableKey; label: string }>;
  onMove: (id: OrderableKey, step: -1 | 1) => void;
  onRestore: () => void;
  onClose: () => void;
}> = ({ open, items, onMove, onRestore, onClose }) => {
  const { t } = useTranslation();
  return (
    <Dialog open={open} title={t('mobile.keys.organize')} onClose={onClose}>
      <ol className={styles.list}>
        {items.map((item, index) => (
          <li key={item.id} className={styles.row}>
            <span className={styles.name}>{item.label}</span>
            <IconButton
              className={styles.move}
              label={`${t('mobile.keys.moveEarlier')}: ${item.label}`}
              disabled={index === 0}
              onClick={() => onMove(item.id, -1)}
            >
              <ArrowUp size={18} aria-hidden="true" />
            </IconButton>
            <IconButton
              className={styles.move}
              label={`${t('mobile.keys.moveLater')}: ${item.label}`}
              disabled={index === items.length - 1}
              onClick={() => onMove(item.id, 1)}
            >
              <ArrowDown size={18} aria-hidden="true" />
            </IconButton>
          </li>
        ))}
      </ol>
      <Button onClick={onRestore}>{t('mobile.keys.restoreOrder')}</Button>
    </Dialog>
  );
};
