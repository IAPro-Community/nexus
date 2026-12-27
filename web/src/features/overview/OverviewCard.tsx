import React from 'react';
import styles from './OverviewCard.module.scss';

/** Titled block of the home page; its children are rows with the same rhythm. */
export const OverviewCard: React.FC<{
  id: string;
  title: string;
  action?: React.ReactNode;
  primary?: boolean;
  /** Visual emphasis only when there is a pending question. */
  lead?: boolean;
  'data-tour'?: string;
  children: React.ReactNode;
}> = ({ id, title, action, primary = false, lead = false, children, ...anchor }) => {
  const Heading = primary ? 'h1' : 'h2';
  return (
    <section className={styles.card} aria-labelledby={id} {...anchor}>
      <div className={styles.head}>
        <Heading id={id} className={lead ? styles.lead : styles.title}>
          {title}
        </Heading>
        {action}
      </div>
      {children}
    </section>
  );
};
