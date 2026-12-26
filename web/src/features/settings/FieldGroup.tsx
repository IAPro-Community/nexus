import React from 'react';
import styles from './SettingsForm.module.scss';

/** A titled set of fields inside a card. */
export const FieldGroup: React.FC<{
  title: string;
  hint?: string;
  children: React.ReactNode;
}> = ({ title, hint, children }) => (
  <fieldset className={styles.group}>
    <legend>{title}</legend>
    {hint ? <p>{hint}</p> : null}
    <div className={styles.fields}>{children}</div>
  </fieldset>
);
