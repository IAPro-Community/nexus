import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Input } from '../../design-system';
import styles from './ComposerSurface.module.scss';

/** A finished plan is never edited in place: an adjustment saves the next version. */
export const ComposerRefine: React.FC<{
  version: number;
  busy: boolean;
  onRefine: (text: string) => Promise<boolean>;
}> = ({ version, busy, onRefine }) => {
  const { t } = useTranslation();
  const [text, setText] = useState('');
  return (
    <form
      className={styles.refine}
      onSubmit={(event) => {
        event.preventDefault();
        if (busy) return;
        void onRefine(text.trim()).then((done) => done && setText(''));
      }}
    >
      <Input
        value={text}
        onChange={setText}
        disabled={busy}
        aria-label={t('work.composer.adjustPlaceholder')}
        placeholder={t('work.composer.adjustPlaceholder')}
      />
      <Button type="submit" disabled={busy || !text.trim()}>
        {t(busy ? 'work.composer.generatingVersion' : 'work.composer.generateRevision', {
          version: version + 1,
        })}
      </Button>
    </form>
  );
};
