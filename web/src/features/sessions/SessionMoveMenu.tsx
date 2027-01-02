import React from 'react';
import { ArrowRightLeft, FastForward, MoreHorizontal, Square } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { DropdownMenu, IconButton } from '../../design-system';
import styles from '../../shared/rowMenu.module.scss';

/** What can be done with a session besides opening it. */
export const SessionMoveMenu: React.FC<{
  name: string;
  /** Another account can only take over a conversation that is running. */
  onSwitch?: () => void;
  onContinue: () => void;
  /** Only for what has no agent, and so no other place to stop it. */
  onStop?: () => void;
}> = ({ name, onSwitch, onContinue, onStop }) => {
  const { t } = useTranslation();
  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <IconButton className={styles.trigger} label={t('sessions.actionsNamed', { name })}>
          <MoreHorizontal size={16} aria-hidden="true" />
        </IconButton>
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content
          className={styles.menu}
          align="end"
          sideOffset={4}
          collisionPadding={8}
        >
          {onSwitch ? (
            <DropdownMenu.Item className={styles.item} onSelect={onSwitch}>
              <ArrowRightLeft size={15} aria-hidden="true" /> {t('sessions.switchAccount')}
            </DropdownMenu.Item>
          ) : null}
          <DropdownMenu.Item className={styles.item} onSelect={onContinue}>
            <FastForward size={15} aria-hidden="true" /> {t('sessions.continueElsewhere')}
          </DropdownMenu.Item>
          {onStop ? (
            <DropdownMenu.Item className={styles.item} data-tone="danger" onSelect={onStop}>
              <Square size={15} aria-hidden="true" /> {t('sessions.stop')}
            </DropdownMenu.Item>
          ) : null}
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  );
};
