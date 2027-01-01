import React from 'react';
import { X } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { IconButton } from '../../../design-system';
import styles from './ReviewPanel.module.scss';

/** What was noted so far and will go together to the agent. */
export const ReviewNotes: React.FC<{
  notes: string[];
  disabled: boolean;
  onRemove: (index: number) => void;
}> = ({ notes, disabled, onRemove }) => {
  const { t } = useTranslation();
  if (notes.length === 0) return null;
  return (
    <ol className={styles.notes} aria-label={t('agents.diffDialog.notesLabel')}>
      {notes.map((note, index) => (
        <li key={`${index}:${note}`}>
          <span>
            {index + 1}. {note}
          </span>
          <IconButton
            label={t('agents.diffDialog.removeNote', { number: index + 1 })}
            disabled={disabled}
            onClick={() => onRemove(index)}
          >
            <X size={14} aria-hidden="true" />
          </IconButton>
        </li>
      ))}
    </ol>
  );
};
