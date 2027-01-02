import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { readMeetingFile, type MeetingEvent } from './nexMeetingCalendar';
import styles from './NexAttentionTab.module.scss';
import notes from './NexLocalNotes.module.scss';
import calendar from './NexMeetingAgenda.module.scss';

export function NexMeetingAgenda({ onSource }: { onSource: (source: string) => void }) {
  const { t, i18n } = useTranslation('nexMeeting');
  const [agenda, setAgenda] = useState<{ events: MeetingEvent[]; ignored: number }>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(false);
  const sequence = useRef(0);
  const input = useRef<HTMLInputElement>(null);
  useEffect(
    () => () => {
      sequence.current++;
    },
    [],
  );
  async function choose(file?: File) {
    const id = ++sequence.current;
    setLoading(!!file);
    setError(false);
    setAgenda(undefined);
    onSource('');
    if (!file) return;
    try {
      const result = await readMeetingFile(file);
      if (sequence.current === id) setAgenda(result);
    } catch {
      if (sequence.current === id) setError(true);
    } finally {
      if (sequence.current === id) setLoading(false);
    }
  }
  function label(event: MeetingEvent) {
    const day = event.start.length === 10;
    const display = new Intl.DateTimeFormat(i18n.language, {
      dateStyle: 'short',
      timeStyle: day ? undefined : 'short',
      timeZone: 'UTC',
    }).format(Date.parse(event.start + (day ? 'T00:00:00Z' : 'Z')));
    return display + (day ? '' : ' ' + (event.zone || t('local'))) + ' · ' + event.title;
  }
  return (
    <div className={styles.group}>
      <label className={notes.field}>
        {t('file')}
        <input
          ref={input}
          data-meeting-file
          type="file"
          accept=".ics,text/calendar"
          onChange={(event) => void choose(event.target.files?.[0])}
        />
      </label>
      {loading && <span role="status">{t('loading')}</span>}
      {error && <span role="alert">{t('invalid')}</span>}
      {(agenda || error || loading) && (
        <button
          type="button"
          data-meeting-clear
          className={styles.secondaryBtn}
          onClick={() => {
            if (input.current) input.current.value = '';
            void choose();
            input.current?.focus();
          }}
        >
          {t('clear')}
        </button>
      )}
      {!!agenda?.ignored && (
        <p role="status" className={styles.cardMeta}>
          {t('skipped', { total: new Intl.NumberFormat(i18n.language).format(agenda.ignored) })}
        </p>
      )}
      {!!agenda?.events.length && (
        <fieldset className={styles.group + ' ' + calendar.events}>
          <legend className={styles.cardMeta}>{t('event')}</legend>
          {agenda.events.map((event, index) => (
            <label key={event.start + '-' + index} className={notes.item}>
              <input
                type="radio"
                name="meeting-event"
                data-meeting-event
                onChange={() => onSource(label(event))}
              />
              <span>{label(event)}</span>
            </label>
          ))}
        </fieldset>
      )}
    </div>
  );
}
