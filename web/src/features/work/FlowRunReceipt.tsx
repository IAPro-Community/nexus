import React from 'react';
import { useTranslation } from 'react-i18next';
import { asStringArray } from '../../lib/safeArray';
import type { WorkReceipt } from '../../types';
import styles from './FlowEditor.module.scss';

/** What a step left behind: summary, files and checks recorded by the server. */
export const FlowRunReceipt: React.FC<{ receipt?: WorkReceipt }> = ({ receipt }) => {
  const { t } = useTranslation();
  if (!receipt)
    return (
      <div className={styles.fact}>
        <h3>{t('flowRun.result')}</h3>
        <p>{t('flowRun.noResult')}</p>
      </div>
    );
  const files = asStringArray(receipt.changed_files);
  const commands = asStringArray(receipt.commands);
  const remaining = asStringArray(receipt.remaining_issues);
  return (
    <>
      <div className={styles.fact} data-flow-receipt={receipt.status}>
        <h3>{t(receipt.status === 'VERIFIED' ? 'flowRun.resultVerified' : 'flowRun.result')}</h3>
        {/* The server fills an empty summary with the name of its own state. */}
        {/ ended in [A-Z_]+$/.test(receipt.summary) ? null : <p>{receipt.summary}</p>}
      </div>
      <div className={styles.fact}>
        <h3>{t('flowRun.files')}</h3>
        {files.length ? <code>{files.join('\n')}</code> : <p>{t('flowRun.noFiles')}</p>}
      </div>
      <div className={styles.fact}>
        <h3>{t('flowRun.commands')}</h3>
        {commands.length ? <code>{commands.join('\n')}</code> : <p>{t('flowRun.noCommands')}</p>}
      </div>
      {remaining.length ? (
        <div className={styles.fact}>
          <h3>{t('flowRun.remaining')}</h3>
          <ul>
            {remaining.map((item) => (
              <li key={item}>{item}</li>
            ))}
          </ul>
        </div>
      ) : null}
    </>
  );
};
