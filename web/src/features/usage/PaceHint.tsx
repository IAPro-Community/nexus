import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Info } from 'lucide-react';
import { Tooltip } from '../../design-system';
import { PaceBar, useManagerFormat } from './ManagerCharts';
import {
  limitGroup,
  windowAttention,
  windowMinutes,
  windowPace,
  type PaceAccount,
  type PaceWindow,
} from './managerPaceModel';
import { quotaReadAt } from './usageModel';
import { useWindowKindLabel } from './useWindowKindLabel';
import styles from './PaceHint.module.scss';

const aboutKey = (kind: string) => {
  const minutes = windowMinutes(kind);
  if (minutes === 300) return 'aboutShort';
  return minutes === 7 * 24 * 60 ? 'aboutWeek' : 'aboutOther';
};

/**
 * One quota limit of one account, with everything it means in plain words.
 * It opens by mouse, by keyboard focus and by touch.
 */
export function PaceHint({
  account,
  window,
  now,
}: {
  account: PaceAccount;
  window: PaceWindow;
  now: number;
}) {
  const { t } = useTranslation();
  const { percent, time, when, within } = useManagerFormat();
  const kindLabel = useWindowKindLabel();
  const [open, setOpen] = useState(false);
  const name = [limitGroup(window.group, account.windows), kindLabel(window.kind)]
    .filter(Boolean)
    .join(' · ');
  const state = windowPace(window);
  const attention = windowAttention(account, window);
  const read = Date.parse(quotaReadAt(account.row.account.quota_view) ?? '');
  return (
    <Tooltip
      open={open}
      onOpenChange={setOpen}
      delayDuration={150}
      content={
        <div className={styles.hint}>
          <strong>{name}</strong>
          <p>{t(`manager.portal.hint.${aboutKey(window.kind)}`)}</p>
          <ul>
            <li>
              <span data-sample={attention ? 'attention' : 'used'} />
              {t('manager.portal.hint.used', {
                percent: percent(window.used),
                free: percent(100 - window.used),
              })}
            </li>
            {window.elapsed === null ? null : (
              <li>
                <span data-sample="elapsed" />
                {t('manager.portal.hint.elapsed', { percent: percent(window.elapsed) })}
              </li>
            )}
          </ul>
          <p data-verdict={attention ? 'attention' : state}>
            {t(`manager.portal.hint.verdict.${state}`)}
          </p>
          {window.reset === null ? null : (
            <p>
              {t('manager.portal.hint.renews', {
                when: when(window.reset, now),
                within: within(window.reset, now),
              })}
            </p>
          )}
          {Number.isFinite(read) ? (
            <small>{t('manager.portal.readAt', { time: time(read) })}</small>
          ) : null}
        </div>
      }
    >
      <button
        type="button"
        className={styles.trigger}
        onFocus={({ currentTarget }) => {
          // Focus may scroll the page, and scrolling closes the hint. By the
          // next frame that scroll was already handled.
          requestAnimationFrame(() => {
            if (document.activeElement === currentTarget) setOpen(true);
          });
        }}
        onClick={(event) => {
          // Radix closes on click; here a tap is how touch opens it.
          event.preventDefault();
          event.stopPropagation();
          setOpen(true);
        }}
      >
        <span>{name}</span>
        <PaceBar window={window} attention={attention} />
        <b aria-hidden="true">{t('manager.portal.barUsed', { used: percent(window.used) })}</b>
        <Info size={13} aria-hidden="true" />
      </button>
    </Tooltip>
  );
}
