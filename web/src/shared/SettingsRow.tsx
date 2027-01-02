import React from 'react';
import styles from './SettingsCard.module.scss';

/** A label with its control at the end of the line. */
export const SettingsRow: React.FC<{
  label: string;
  hint?: React.ReactNode;
  children?: React.ReactNode;
}> = ({ label, hint, children }) => (
  <div className={styles.row}>
    <div className={styles.copy}>
      <strong>{label}</strong>
      {hint ? <small>{hint}</small> : null}
    </div>
    {children}
  </div>
);
