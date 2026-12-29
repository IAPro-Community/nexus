import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { NexV2HudState } from './nexV2Types';
import {
  defaults,
  parseSchedule,
  routineDue,
  routineIds,
  routineSnapshot,
  type Schedule,
} from './nexRoutines';
import './nexRoutineMessages';
import styles from './NexAttentionTab.module.scss';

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
  const key = 'nexus:nex:routines:v1:' + JSON.stringify(hud.project_id ?? '');
  const [schedule, setSchedule] = useState(() => {
    try {
      return parseSchedule(localStorage.getItem(key));
    } catch {
      return defaults;
    }
  });
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    function sync(event: StorageEvent) {
      if (event.key === key || event.key === null) setSchedule(parseSchedule(event.newValue));
    }
    window.addEventListener('storage', sync);
    return () => window.removeEventListener('storage', sync);
  }, [key]);
  function save(next: Schedule) {
    try {
      if (next.enabled.length === 0) localStorage.removeItem(key);
      else localStorage.setItem(key, JSON.stringify(next));
      setFailed(false);
      setSchedule(next);
    } catch {
      setFailed(true);
      if (next.paused || !next.enabled.length) setSchedule(next);
    }
  }
  // Render against the existing HUD refresh. No background jobs or stored reports.
  const now = new Date();
  const timestamp = Date.parse(hud.generated_at);
  const fresh =
    !offline &&
    !privacy &&
    Number.isFinite(timestamp) &&
    Math.abs(now.getTime() - timestamp) < 300000;
  const due = routineDue(schedule, now);
  const data = due && fresh ? routineSnapshot(hud, now) : null;
  const number = new Intl.NumberFormat(i18n.language);
  const values = data
    ? Object.fromEntries(
        Object.entries(data).map(([k, v]) => [k, v === null ? '' : number.format(v)]),
      )
    : {};
  const enabled = schedule.enabled;
  return (
    <div
      className={styles.group}
      data-nex-routines
      data-feature-tour-scope="nex-routines"
      data-tour="nex-daily-routines"
    >
      {due && fresh && data && (
        <div className={styles.updateRow}>
          <strong>
            {t('asOf', {
              time: new Intl.DateTimeFormat(i18n.language, { timeStyle: 'short' }).format(
                timestamp,
              ),
            })}
          </strong>
          {enabled.map((id) => (
            <output key={id} aria-label={t(id)}>
              {t(id === 'savings' && data.quota === null ? 'unknown' : id + 'Text', {
                ...values,
                quota:
                  data.quota === null
                    ? ''
                    : new Intl.NumberFormat(i18n.language, { style: 'percent' }).format(
                        data.quota / 100,
                      ),
              })}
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
        }}
      >
        <summary className={styles.updateTitle}>{t(schedule.paused ? 'paused' : 'title')}</summary>
        <div className={styles.group}>
          <p className={styles.cardMeta}>{t('hint')}</p>
          <label className={styles.cardHeader}>
            {t('time')}
            <input
              type="time"
              required
              value={schedule.time}
              onChange={(e) => {
                if (e.target.value) save({ ...schedule, time: e.target.value });
              }}
            />
          </label>
          {routineIds.map((id) => (
            <label className={styles.secondaryBtn} key={id}>
              <input
                type="checkbox"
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
                className={styles.secondaryBtn}
                data-routine-pause
                onClick={() => save({ ...schedule, paused: !schedule.paused })}
              >
                {t(schedule.paused ? 'resumeButton' : 'pause')}
              </button>
              <button
                type="button"
                className={styles.secondaryBtn}
                data-routine-revoke
                onClick={() => save(defaults)}
              >
                {t('remove')}
              </button>
            </div>
          )}
          {failed && <p role="alert">{t('failed')}</p>}
        </div>
      </details>
    </div>
  );
}
