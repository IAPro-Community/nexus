import React from 'react';
import { useTranslation } from 'react-i18next';
import { SettingsCard } from '../../shared/SettingsCard';
import styles from './FlowEditor.module.scss';

const Items: React.FC<{ items: string[] }> = ({ items }) =>
  items.length === 1 ? (
    <p>{items[0]}</p>
  ) : (
    <ul>
      {items.map((item, index) => (
        <li key={`${index}-${item}`}>{item}</li>
      ))}
    </ul>
  );

/** What one step delivers and how its end is recognized. */
export const FlowStepDetails: React.FC<{
  title: string;
  goal: string;
  criteria: string[];
  checks: string[];
  paths: string[];
  children?: React.ReactNode;
}> = ({ title, goal, criteria, checks, paths, children }) => {
  const { t } = useTranslation();
  return (
    <SettingsCard title={title}>
      <div className={styles.fact}>
        <h3>{t('flow.step.goal')}</h3>
        <p>{goal || t('flow.step.noGoal')}</p>
      </div>
      <div className={styles.fact}>
        <h3>{t('flow.step.done')}</h3>
        {criteria.length ? <Items items={criteria} /> : <p>{t('flow.step.noCriteria')}</p>}
      </div>
      {checks.length ? (
        <div className={styles.fact}>
          <h3>{t('flow.step.checks')}</h3>
          <Items items={checks} />
        </div>
      ) : null}
      {paths.length ? (
        <div className={styles.fact}>
          <h3>{t('flow.step.paths')}</h3>
          <code>{paths.join(', ')}</code>
        </div>
      ) : null}
      {children}
    </SettingsCard>
  );
};
