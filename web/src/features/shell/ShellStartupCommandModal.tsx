import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Dialog } from '../../design-system';
import styles from './ShellStartupCommandModal.module.scss';

export const ShellStartupCommandModal: React.FC<{
  open: boolean;
  initialCommand?: string;
  onSave: (command: string) => void;
  onClose: () => void;
}> = ({ open, initialCommand = '', onSave, onClose }) => {
  const { t } = useTranslation();
  const [value, setValue] = useState(initialCommand);
  const [error, setError] = useState('');

  useEffect(() => {
    if (open) {
      setValue(initialCommand);
      setError('');
    }
  }, [open, initialCommand]);

  const handleSubmit = (event: React.FormEvent) => {
    event.preventDefault();
    const trimmed = value.trim();
    if (trimmed.length > 1024 || /[\r\n\0]/.test(trimmed)) {
      setError(t('terminal.startupCommand.invalid'));
      return;
    }
    onSave(trimmed);
    onClose();
  };

  return (
    <Dialog open={open} title={t('terminal.startupCommand.title')} onClose={onClose}>
      <form className={styles.form} onSubmit={handleSubmit}>
        <p className={styles.description}>{t('terminal.startupCommand.description')}</p>
        <label className={styles.field} htmlFor="nx-shell-startup-cmd">
          <span>{t('terminal.startupCommand.label')}</span>
          <input
            id="nx-shell-startup-cmd"
            type="text"
            className={styles.input}
            value={value}
            onChange={(event) => setValue(event.target.value)}
            placeholder={t('terminal.startupCommand.placeholder')}
            autoFocus
          />
        </label>
        {error && (
          <p className={styles.error} role="alert">
            {error}
          </p>
        )}
        <div className={styles.actions}>
          {initialCommand && (
            <Button
              tone="ghost"
              onClick={() => {
                onSave('');
                onClose();
              }}
            >
              {t('terminal.startupCommand.clear')}
            </Button>
          )}
          <Button tone="ghost" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" tone="brand">
            {t('common.save')}
          </Button>
        </div>
      </form>
    </Dialog>
  );
};
