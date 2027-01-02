import React, { useState } from 'react';
import { Star } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, IconButton } from '../../design-system';
import { recentCommands, savedCommands, toggleSavedCommand } from './terminalCommandMemory';
import styles from './TerminalCommandSheet.module.scss';

/** The person's own commands: saved ones first, then what was just sent. */
export const TerminalOwnCommands: React.FC<{
  needle: string;
  canSendDirect: boolean;
  onInsert: (text: string) => void;
  onSend: (text: string) => void;
}> = ({ needle, canSendDirect, onInsert, onSend }) => {
  const { t } = useTranslation();
  const [saved, setSaved] = useState(savedCommands);
  const list = [...saved, ...recentCommands().filter((item) => !saved.includes(item))].filter(
    (item) => item.toLowerCase().includes(needle),
  );
  if (list.length === 0) return null;
  return (
    <section aria-label={t('mobile.commandsSheet.mine')}>
      <h3 className={styles.heading}>{t('mobile.commandsSheet.mine')}</h3>
      <ul className={styles.list}>
        {list.map((command) => (
          <li key={command} className={styles.row}>
            <div className={styles.rowMeta}>
              <code>{command}</code>
              <span>
                {t(`mobile.commandsSheet.${saved.includes(command) ? 'saved' : 'recent'}`)}
              </span>
            </div>
            <div className={styles.rowActions}>
              <IconButton
                label={t(`mobile.commandsSheet.${saved.includes(command) ? 'forget' : 'save'}`)}
                aria-pressed={saved.includes(command)}
                onClick={() => setSaved(toggleSavedCommand(command))}
              >
                <Star size={18} fill={saved.includes(command) ? 'currentColor' : 'none'} />
              </IconButton>
              <Button onClick={() => onInsert(command)}>{t('mobile.commandsSheet.insert')}</Button>
              <Button tone="brand" disabled={!canSendDirect} onClick={() => onSend(command)}>
                {t('mobile.commandsSheet.send')}
              </Button>
            </div>
          </li>
        ))}
      </ul>
      <h3 className={styles.heading}>{t('mobile.commandsSheet.suggested')}</h3>
    </section>
  );
};
