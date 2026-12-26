import React, { useId } from 'react';
import styles from './SettingsCard.module.scss';

/** One group of preferences: a title and one row per decision. */
export const SettingsCard: React.FC<{
  title: string;
  hint?: string;
  badge?: React.ReactNode;
  busy?: boolean;
  children?: React.ReactNode;
}> = ({ title, hint, badge, busy, children }) => {
  const titleId = useId();
  return (
    <section className={styles.card} aria-labelledby={titleId} aria-busy={busy}>
      <header>
        <h2 id={titleId}>{title}</h2>
        {badge}
        {hint ? <p>{hint}</p> : null}
      </header>
      <div className={styles.body}>{children}</div>
    </section>
  );
};
