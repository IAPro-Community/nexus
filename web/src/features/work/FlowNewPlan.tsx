import React, { useState } from 'react';
import { PenLine, Plus } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, Input } from '../../design-system';
import styles from './FlowRunsHistorySurface.module.scss';

/** Two ways to begin: plan with the Composer or write the steps by hand. */
export const FlowNewPlan: React.FC<{
  busy: boolean;
  onCreate: (title: string) => void;
  onOpenComposer?: () => void;
}> = ({ busy, onCreate, onOpenComposer }) => {
  const { t } = useTranslation();
  const [title, setTitle] = useState('');
  return (
    <form
      className={styles.newPlan}
      data-tour="flow-new"
      onSubmit={(event) => {
        event.preventDefault();
        if (title.trim() && !busy) onCreate(title.trim());
      }}
    >
      <div>
        <h2>{t('flow.new.title')}</h2>
        <p>{t('flow.new.hint')}</p>
      </div>
      {onOpenComposer ? (
        <Button type="button" tone="brand" onClick={onOpenComposer}>
          <PenLine size={14} aria-hidden="true" /> {t('flow.new.withComposer')}
        </Button>
      ) : null}
      <label>
        {t('flow.new.manual')}
        <span>
          <Input
            value={title}
            onChange={setTitle}
            placeholder={t('flow.new.placeholder')}
            disabled={busy}
          />
          <Button type="submit" disabled={busy || !title.trim()}>
            <Plus size={14} aria-hidden="true" /> {t('flow.new.create')}
          </Button>
        </span>
      </label>
    </form>
  );
};
