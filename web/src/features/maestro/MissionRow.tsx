import React from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { formatOpenedAgo } from '../../shared/relativeTime';
import { isMissionActive } from '../../shared/useMaestroMissions';
import type { MaestroSubmissionStatusRow } from '../../types';
import { missionTone, providerNames } from './missionStatus';
import styles from './MaestroSurface.module.scss';

export const MissionRow: React.FC<{
  mission: MaestroSubmissionStatusRow;
  cancelling: boolean;
  /** One request at a time. */
  busy: boolean;
  onCancel: (mission: MaestroSubmissionStatusRow) => void;
}> = ({ mission, cancelling, busy, onCancel }) => {
  const { t, i18n } = useTranslation();
  const number = new Intl.NumberFormat(i18n.language);
  const { usage } = mission;
  const ago = (iso: string) => formatOpenedAgo(iso, i18n.language, '');
  // Null means "not measured", so the line is left out instead of showing zero.
  const facts: [string, string | null][] = [
    [t('maestroSurface.missionId'), mission.submissionId],
    [t('maestroSurface.runId'), mission.runId],
    [
      t('maestroSurface.tokensInput'),
      usage?.tokensInput == null ? null : number.format(usage.tokensInput),
    ],
    [
      t('maestroSurface.tokensOutput'),
      usage?.tokensOutput == null ? null : number.format(usage.tokensOutput),
    ],
    [
      t('maestroSurface.duration'),
      usage?.durationMs == null
        ? null
        : new Intl.NumberFormat(i18n.language, {
            style: 'unit',
            unit: 'minute',
            maximumFractionDigits: 1,
          }).format(usage.durationMs / 60000),
    ],
  ];
  const sent = ago(mission.createdAt);
  const updated = ago(mission.updatedAt);

  return (
    <li className={styles.row}>
      <div className={styles.line}>
        <div className={styles.copy}>
          <strong>{t('maestroSurface.missionTasks', { count: mission.taskCount })}</strong>
          <span>
            {[
              providerNames(asArray<string>(mission.providers)),
              sent && t('maestroSurface.sent', { ago: sent }),
              updated && updated !== sent && t('maestroSurface.updated', { ago: updated }),
            ]
              .filter(Boolean)
              .join(', ')}
          </span>
        </div>
        <Badge tone={missionTone[mission.status]}>
          {t(`maestroSurface.status.${mission.status}`)}
        </Badge>
        {isMissionActive(mission.status) && mission.status !== 'CANCEL_REQUESTED' ? (
          <Button size="sm" disabled={busy} onClick={() => onCancel(mission)}>
            {t(cancelling ? 'maestroSurface.cancelling' : 'maestroSurface.cancel')}
          </Button>
        ) : null}
      </div>
      {mission.status === 'BLOCKED' || mission.status === 'RECONCILIATION_REQUIRED' ? (
        <p>{t(`maestroSurface.stuckHint.${mission.status}`)}</p>
      ) : null}
      <details>
        <summary>{t('maestroSurface.details')}</summary>
        <dl>
          {facts.map(([label, value]) =>
            value ? (
              <React.Fragment key={label}>
                <dt>{label}</dt>
                <dd>{value}</dd>
              </React.Fragment>
            ) : null,
          )}
        </dl>
      </details>
    </li>
  );
};
