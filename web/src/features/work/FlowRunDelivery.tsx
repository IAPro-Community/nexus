import React, { useState } from 'react';
import { Copy } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert } from '../../design-system';
import { SettingsCard } from '../../shared/SettingsCard';
import styles from './FlowEditor.module.scss';
import type { FlowDelivery } from './flowDelivery';

/** Where the finished code is, because the project itself was not changed. */
export const FlowRunDelivery: React.FC<{ delivery: FlowDelivery }> = ({ delivery }) => {
  const { t } = useTranslation();
  const [copied, setCopied] = useState<'folder' | 'command' | 'failed' | ''>('');
  const copy = async (what: 'folder' | 'command', text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(what);
    } catch {
      setCopied('failed');
    }
  };
  const copyButton = (what: 'folder' | 'command', text: string) => (
    <Button onClick={() => void copy(what, text)}>
      <Copy size={14} aria-hidden="true" />{' '}
      {t(what === 'folder' ? 'flowRun.copyFolder' : 'flowRun.copyCommand')}
    </Button>
  );
  return (
    <div data-testid="flow-run-delivery">
      <SettingsCard title={t('flowRun.deliveryTitle')}>
        <InlineAlert tone="info">{t('flowRun.deliveryNotApplied')}</InlineAlert>
        <div className={styles.fact}>
          <h3>{t('flowRun.deliveryFolder')}</h3>
          <code>{delivery.folder}</code>
        </div>
        <div className={styles.fact}>
          <h3>{t('flowRun.files')}</h3>
          <code>{delivery.files.join('\n')}</code>
          {delivery.incomplete ? <p>{t('flowRun.deliveryIncomplete')}</p> : null}
        </div>
        {delivery.command ? (
          <div className={styles.fact}>
            <h3>{t('flowRun.deliveryApply')}</h3>
            <p>
              {t(
                delivery.incomplete ? 'flowRun.deliveryApplyAllHint' : 'flowRun.deliveryApplyHint',
              )}
            </p>
            <code>{delivery.command}</code>
          </div>
        ) : null}
        <div className={styles.buttons}>
          {copyButton('folder', delivery.folder)}
          {delivery.command ? copyButton('command', delivery.command) : null}
          <span role="status">
            {copied ? t(copied === 'failed' ? 'common.copyFailed' : 'common.copied') : ''}
          </span>
        </div>
      </SettingsCard>
    </div>
  );
};
