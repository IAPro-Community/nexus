import React from 'react';
import styles from './OverviewCard.module.scss';

/** Titled block of the home page; its children are rows with the same rhythm. */
export const OverviewCard: React.FC<{
  id: string;
  title: string;
  action?: React.ReactNode;
  /** The page's own question: one per page, larger, and its main heading. */
  lead?: boolean;
  'data-tour'?: string;
  children: React.ReactNode;
}> = ({ id, title, action, lead = false, children, ...anchor }) => {
  const Heading = lead ? 'h1' : 'h2';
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
