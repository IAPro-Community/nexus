import { useTranslation } from 'react-i18next';
import { decisionLimit, ownerLimit, type MeetingDraft } from './nexMeetingTasks';
import styles from './NexAttentionTab.module.scss';
import notes from './NexLocalNotes.module.scss';

interface Props {
  draft: MeetingDraft;
  number: number;
  zone: string;
  onChange: (draft: MeetingDraft) => void;
}

export function NexMeetingEditor({ draft, number, zone, onChange }: Props) {
  const { t, i18n } = useTranslation('nexMeeting');
  return (
    <div className={styles.card} data-severity="INFO">
      <label className={notes.item}>
        <input
          type="checkbox"
          data-meeting-select
          checked={draft.selected}
          onChange={(event) => onChange({ ...draft, selected: event.target.checked })}
        />
        <strong>{t('select', { n: new Intl.NumberFormat(i18n.language).format(number) })}</strong>
      </label>
      <label className={notes.field}>
        {t('decision')}
        <textarea
          data-meeting-decision
          spellCheck={false}
          maxLength={decisionLimit}
          value={draft.decision}
          required={draft.selected}
          onChange={(event) => onChange({ ...draft, decision: event.target.value })}
        />
      </label>
      <label className={notes.field}>
        {t('owner')}
        <input
          data-meeting-owner
          spellCheck={false}
          maxLength={ownerLimit}
          value={draft.owner}
          onChange={(event) => onChange({ ...draft, owner: event.target.value })}
        />
      </label>
      <label className={notes.field}>
        {t('due', { zone })}
        <input
          data-meeting-deadline
          type="datetime-local"
          value={draft.deadline}
          onChange={(event) => onChange({ ...draft, deadline: event.target.value })}
        />
      </label>
    </div>
  );
}
