import { useTranslation } from 'react-i18next';
import type { NexV2HudState } from './nexV2Types';
import { routineIds, routineSnapshot, useDailyRoutines, type RoutineId } from './nexRoutines';
import './nexRoutineMessages';
import styles from './NexAttentionTab.module.scss';
import controls from './NexChatTab.module.scss';
import notes from './NexLocalNotes.module.scss';

const button = styles.secondaryBtn + ' ' + controls.copyReplyButton;
const primary = styles.primaryBtn + ' ' + controls.copyReplyButton;

export function NexDailyRoutines({
  hud,
  offline,
  privacy,
}: {
  hud: NexV2HudState;
  offline: boolean;
  privacy: boolean;
}) {
  const { t, i18n } = useTranslation('nexRoutines');
  const {
    active,
    reviewing,
    due,
    fresh,
    timestamp,
    schedule,
    history,
    failed,
    historyFailed,
    heading,
    startButton,
    done,
    start,
    close,
    setRun,
    consent,
    save,
    revoke,
  } = useDailyRoutines(hud, offline, privacy);
  const enabled = schedule.enabled;
  const number = new Intl.NumberFormat(i18n.language);
  const time = new Intl.DateTimeFormat(i18n.language, { timeStyle: 'short' });
  const date = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' });

  function report(data: ReturnType<typeof routineSnapshot>, id: RoutineId) {
    if (
      (id === 'morning' && (data.missions === null || data.alerts === null)) ||
      (id === 'pending' && data.decisions === null)
    )
      return t('unavailable');
    return t(id === 'savings' && data.quota === null ? 'unknown' : id + 'Text', {
      ...Object.fromEntries(
        Object.entries(data).map(([k, v]) => [k, v === null ? '' : number.format(v)]),
      ),
      quota:
        data.quota === null
          ? ''
          : new Intl.NumberFormat(i18n.language, { style: 'percent' }).format(data.quota / 100),
    });
  }
  const historyControl = (
    <>
      <label className={button}>
        <input
          type="checkbox"
          data-routine-consent
          checked={history !== null}
          onChange={(e) => consent(e.target.checked)}
        />
        {t('remember')}
      </label>
      <p className={styles.cardMeta}>{t('notice')}</p>
    </>
  );
  const data = due && fresh && !active ? routineSnapshot(hud, new Date()) : null;
  return (
    <div
      className={styles.group}
      data-nex-routines
      data-feature-tour-scope="nex-routines"
      data-tour="nex-daily-routines"
    >
      {data && (
        <div className={styles.updateRow}>
          <strong>{t('asOf', { time: time.format(timestamp) })}</strong>
          {enabled.map((id) => (
            <output key={id} aria-label={t(id)}>
              {report(data, id)}
            </output>
          ))}
        </div>
      )}
      {due && !fresh && !privacy && <span className={styles.cardMeta}>{t('unavailable')}</span>}
      <details
        className={styles.updateRow}
        onToggle={(e) => {
          const section = e.currentTarget;
          if (section.open) section.scrollIntoView?.({ block: 'start' });
          else setRun(null);
        }}
      >
        <summary className={styles.updateTitle + ' ' + notes.summary}>
          {t(schedule.paused ? 'paused' : 'title')}
        </summary>
        <div className={styles.group}>
          {active ? (
            <section className={styles.group} data-routine-review>
              <strong ref={heading} tabIndex={-1} data-routine-step>
                {reviewing
                  ? t('review')
                  : t('step', {
                      current: number.format(active.index + 1),
                      total: number.format(active.steps.length),
                    })}
              </strong>
              <span className={styles.cardMeta}>
                {t('asOf', { time: time.format(active.timestamp) })}
              </span>
              {active.steps.map(
                (id, i) =>
                  (reviewing || i === active.index) && (
                    <div key={id} className={styles.card} data-severity="INFO">
                      <strong>{t(id)}</strong>
                      <output aria-label={t(id)}>{report(active.data, id)}</output>
                    </div>
                  ),
              )}
              {reviewing && historyControl}
              <div className={styles.cardActions}>
                <button
                  type="button"
                  className={primary}
                  data-routine-next
                  onClick={() =>
                    reviewing ? close(true) : setRun({ ...active, index: active.index + 1 })
                  }
                >
                  {t(
                    reviewing
                      ? 'complete'
                      : active.index + 1 === active.steps.length
                        ? 'review'
                        : 'next',
                  )}
                </button>
                {active.index > 0 && (
                  <button
                    type="button"
                    className={button}
                    data-routine-back
                    onClick={() => setRun({ ...active, index: active.index - 1 })}
                  >
                    {t('back')}
                  </button>
                )}
                <button
                  type="button"
                  className={button}
                  data-routine-cancel
                  onClick={() => close(false)}
                >
                  {t('cancel')}
                </button>
              </div>
            </section>
          ) : (
            <>
              {!schedule.paused && (
                <>
                  {fresh && (
                    <button
                      type="button"
                      ref={startButton}
                      className={primary}
                      data-routine-run
                      onClick={start}
                    >
                      {t('run')}
                    </button>
                  )}
                  {(fresh || privacy || !due) && (
                    <p className={styles.cardMeta}>
                      {t(privacy ? 'privateMode' : fresh ? 'manual' : 'unavailable')}
                    </p>
                  )}
                  {done && !privacy && <span role="status">{t('done')}</span>}
                </>
              )}
              <p className={styles.cardMeta}>{t('hint')}</p>
              <label className={styles.cardHeader}>
                {t('time')}
                <input
                  type="time"
                  className={controls.copyReplyButton}
                  required
                  value={schedule.time}
                  onChange={(e) => {
                    if (e.target.value) save({ ...schedule, time: e.target.value });
                  }}
                />
              </label>
              {routineIds.map((id) => (
                <label className={button} key={id}>
                  <input
                    type="checkbox"
                    data-routine-choice
                    checked={enabled.includes(id)}
                    onChange={(e) => {
                      const selected = e.target.checked
                        ? [...enabled, id]
                        : enabled.filter((old) => old !== id);
                      save({
                        ...schedule,
                        enabled: selected,
                        paused: !!selected.length && schedule.paused,
                      });
                    }}
                  />
                  {t(id)}
                </label>
              ))}
              {enabled.length > 0 && (
                <div className={styles.cardActions}>
                  <button
                    type="button"
                    className={button}
                    data-routine-pause
                    onClick={() => save({ ...schedule, paused: !schedule.paused })}
                  >
                    {t(schedule.paused ? 'resumeButton' : 'pause')}
                  </button>
                  <button type="button" className={button} data-routine-revoke onClick={revoke}>
                    {t('remove')}
                  </button>
                </div>
              )}
              {failed && <p role="alert">{t('failed')}</p>}
            </>
          )}
          {!active && (!privacy || history) && (
            <>
              {historyControl}
              {!privacy && !!history?.length && (
                <div className={styles.group} data-routine-history>
                  <strong>{t('history')}</strong>
                  {history.map((item, i) => (
                    <p key={i} className={styles.cardMeta}>
                      <time dateTime={new Date(item.at).toISOString()}>{date.format(item.at)}</time>{' '}
                      · {item.steps.map((id) => t(id)).join(', ')}
                    </p>
                  ))}
                </div>
              )}
            </>
          )}
          {historyFailed && <p role="alert">{t('historyFailed')}</p>}
        </div>
      </details>
    </div>
  );
}
