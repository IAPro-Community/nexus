import React, { useEffect, useState } from 'react';
import { Check, Copy } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../../design-system';
import styles from './RemoteAccess.module.scss';

/** Copies a value and says on the button itself whether it worked. */
export const CopyButton: React.FC<{ value: string; label: string }> = ({ value, label }) => {
  const { t } = useTranslation();
  const [result, setResult] = useState<'idle' | 'copied' | 'failed'>('idle');

  useEffect(() => {
    if (result === 'idle') return undefined;
    const timer = window.setTimeout(() => setResult('idle'), 4000);
    return () => window.clearTimeout(timer);
  }, [result]);

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(value);
      setResult('copied');
    } catch {
      setResult('failed');
    }
  };

  return (
    <span className={styles.copy}>
      <Button size="sm" onClick={() => void copy()}>
        {result === 'copied' ? (
          <Check size={14} aria-hidden="true" />
        ) : (
          <Copy size={14} aria-hidden="true" />
        )}
        {result === 'copied' ? t('settings.remote.copied') : label}
      </Button>
      <span role="status" className={result === 'failed' ? styles.copyFailed : styles.srOnly}>
        {result === 'failed' && t('settings.remote.copyFailed')}
        {result === 'copied' && t('settings.remote.copied')}
      </span>
    </span>
  );
};
