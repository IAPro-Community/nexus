import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { NexMeetingAgenda } from './NexMeetingAgenda';
import { NexMeetingEditor } from './NexMeetingEditor';
import {
  meetingDrafts,
  meetingTasks,
  notesLimit,
  type MeetingDraft,
  type MeetingTask,
} from './nexMeetingTasks';
import styles from './NexAttentionTab.module.scss';
import notes from './NexLocalNotes.module.scss';
import meeting from './NexMeetingPanel.module.scss';

interface Props {
  remaining: number;
  busy: boolean;
  onSave: (tasks: MeetingTask[]) => void;
  onCancel: () => void;
}

export default function NexMeetingPanel({ remaining, busy, onSave, onCancel }: Props) {
  const { t, i18n } = useTranslation('nexMeeting');
  const [source, setSource] = useState('');
  const [text, setText] = useState('');
  const [drafts, setDrafts] = useState<MeetingDraft[]>([]);
  const [editing, setEditing] = useState(false);
  const [invalid, setInvalid] = useState(false);
  const [preview, setPreview] = useState<MeetingTask[]>([]);
  const [accepted, setAccepted] = useState(false);
  const heading = useRef<HTMLHeadingElement>(null);
  const step = preview.length ? 'preview' : editing ? 'details' : 'open';
  const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const numbers = new Intl.NumberFormat(i18n.language);
  const prepared = meetingTasks(drafts, source || t('source'), t('owner'), zone);
  useEffect(() => {
    heading.current?.focus();
    heading.current?.scrollIntoView?.({ block: 'start' });
  }, [step]);
  function prepare() {
    try {
      if (!drafts.length) setDrafts(meetingDrafts(text));
      setEditing(true);
      setInvalid(false);
    } catch {
      setInvalid(true);
    }
  }
  function back() {
    if (preview.length) setPreview([]);
    else setEditing(false);
    setAccepted(false);
  }
  return (
    <section className={styles.group + ' ' + meeting.panel} data-meeting-panel>
      <h3 className={styles.sectionLabel} ref={heading} tabIndex={-1}>
        {t(step)}
      </h3>
      <div hidden={step !== 'open'}>
        <div className={styles.group}>
          <p className={styles.cardMeta}>{t('privacy')}</p>
          <NexMeetingAgenda onSource={setSource} />
          <label className={notes.field}>
            {t('input')}
            <textarea
              spellCheck={false}
              autoComplete="off"
              data-meeting-notes
              value={text}
              maxLength={notesLimit}
              rows={4}
              onChange={(event) => {
                setText(event.target.value);
                setDrafts([]);
                setInvalid(false);
              }}
            />
          </label>
          <p className={styles.cardMeta}>{t('format')}</p>
          {invalid && <span role="alert">{t('malformed')}</span>}
          <button
            type="button"
            data-meeting-prepare
            className={styles.primaryBtn}
            disabled={!text.trim()}
            onClick={prepare}
          >
            {t('prepare')}
          </button>
        </div>
      </div>
      {step === 'details' && (
        <form
          className={styles.group}
          autoComplete="off"
          onSubmit={(event) => {
            event.preventDefault();
            if (prepared.length && prepared.length <= remaining) setPreview(prepared);
          }}
        >
          <p className={styles.cardMeta}>{source || t('source')}</p>
          {drafts.map((draft, index) => (
            <NexMeetingEditor
              key={index}
              number={index + 1}
              draft={draft}
              zone={zone}
              onChange={(next) =>
                setDrafts((previous) => previous.map((item, i) => (i === index ? next : item)))
              }
            />
          ))}
          {prepared.length > remaining && (
            <span role="alert">{t('limit', { total: numbers.format(remaining) })}</span>
          )}
          {drafts.some((d) => d.selected) && !prepared.length && (
            <span role="alert">{t('malformed')}</span>
          )}
          <button
            type="submit"
            data-meeting-review
            className={styles.primaryBtn}
            disabled={!prepared.length || prepared.length > remaining}
          >
            {t('review')}
          </button>
        </form>
      )}
      {step === 'preview' && (
        <>
          <p className={styles.cardMeta}>{preview[0].origin}</p>
          {preview.map((task, index) => (
            <article key={index} data-meeting-preview className={styles.card} data-severity="INFO">
              <strong className={notes.item}>{task.text}</strong>
              {task.reminder !== null && (
                <time dateTime={new Date(task.reminder).toISOString()}>
                  {new Intl.DateTimeFormat(i18n.language, {
                    dateStyle: 'short',
                    timeStyle: 'short',
                    timeZone: task.zone,
                  }).format(task.reminder)}{' '}
                  · {task.zone}
                </time>
              )}
            </article>
          ))}
          {preview.some((task) => task.reminder !== null) && (
            <p className={styles.cardMeta}>{t('remind')}</p>
          )}
          <label className={notes.item}>
            <input
              type="checkbox"
              data-meeting-consent
              checked={accepted}
              disabled={busy}
              onChange={(event) => setAccepted(event.target.checked)}
            />
            {t('consent')}
          </label>
          <button
            type="button"
            data-meeting-confirm
            className={styles.primaryBtn}
            disabled={busy || !accepted || preview.length > remaining}
            onClick={() => {
              setAccepted(false);
              onSave(preview);
            }}
          >
            {t('save', { total: numbers.format(preview.length) })}
          </button>
        </>
      )}
      <div className={styles.cardActions}>
        {step !== 'open' && (
          <button
            type="button"
            data-meeting-back
            className={styles.secondaryBtn}
            disabled={busy}
            onClick={back}
          >
            {t('back')}
          </button>
        )}
        <button
          type="button"
          data-meeting-cancel
          className={styles.secondaryBtn}
          disabled={busy}
          onClick={onCancel}
        >
          {t('cancel')}
        </button>
      </div>
    </section>
  );
}
