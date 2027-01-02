import React, { useState } from 'react';
import { Route } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, ConfirmDialog, EmptyState, InlineAlert, Spinner } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { MISSIONS_PAGE, useMaestroMissions } from '../../shared/useMaestroMissions';
import type { MaestroSubmissionStatusRow } from '../../types';
import { MissionRow } from './MissionRow';
import { MISSION_GROUPS, missionGroup } from './missionStatus';
import styles from './MaestroSurface.module.scss';

/** What this project sent to the Maestro. The Maestro runs it; the Nexus watches. */
export const MissionsList: React.FC<{ projectId: string; onCreate?: () => void }> = ({
  projectId,
  onCreate,
}) => {
  const { t } = useTranslation();
  const [offset, setOffset] = useState(0);
  const [asking, setAsking] = useState<MaestroSubmissionStatusRow | null>(null);
  const missions = useMaestroMissions(projectId, true, offset);
  const { snapshot } = missions;
  const rows = asArray<MaestroSubmissionStatusRow>(snapshot?.submissions);

  if (missions.unavailable) {
    return (
      <InlineAlert tone="warning" title={t('maestroSurface.missionsUnavailable')}>
        {t('maestroSurface.missionsUnavailableHint')}{' '}
        <Button size="sm" disabled={missions.refreshing} onClick={missions.retry}>
          {t('common.retry')}
        </Button>
      </InlineAlert>
    );
  }
  if (!snapshot) return <Spinner label={t('common.loading')} />;

  return (
    <>
      {missions.cancelFailed ? (
        <InlineAlert tone="danger" title={t('maestroSurface.cancelFailed')}>
          {t('maestroSurface.cancelFailedHint')}
        </InlineAlert>
      ) : null}
      {rows.length === 0 && offset === 0 ? (
        <EmptyState
          icon={<Route size={28} aria-hidden="true" />}
          title={t('maestroSurface.noMissions')}
          hint={t('maestroSurface.noMissionsHint')}
          action={
            onCreate ? <Button onClick={onCreate}>{t('maestroSurface.create')}</Button> : undefined
          }
        />
      ) : null}
      {MISSION_GROUPS.map((group) => {
        const members = rows.filter((row) => missionGroup(row.status) === group);
        if (members.length === 0) return null;
        const titleId = `maestro-missions-${group}`;
        return (
          <section key={group} className={styles.card} aria-labelledby={titleId}>
            <h2 id={titleId}>{t(`maestroSurface.group.${group}`)}</h2>
            <ul>
              {members.map((mission) => (
                <MissionRow
                  key={mission.submissionId}
                  mission={mission}
                  cancelling={missions.cancelling === mission.submissionId}
                  busy={Boolean(missions.cancelling)}
                  onCancel={setAsking}
                />
              ))}
            </ul>
          </section>
        );
      })}
      {offset > 0 || snapshot.nextOffset !== null ? (
        <nav className={styles.pages} aria-label={t('maestroSurface.pages')}>
          <Button
            disabled={offset === 0}
            onClick={() => setOffset(Math.max(0, offset - MISSIONS_PAGE))}
          >
            {t('maestroSurface.previousPage')}
          </Button>
          <span role="status">
            {t('maestroSurface.range', {
              from: rows.length ? snapshot.offset + 1 : 0,
              to: rows.length ? snapshot.offset + rows.length : 0,
              total: snapshot.total,
            })}
          </span>
          <Button
            disabled={snapshot.nextOffset === null}
            onClick={() => setOffset(snapshot.nextOffset ?? 0)}
          >
            {t('maestroSurface.nextPage')}
          </Button>
        </nav>
      ) : null}
      <p className={styles.note}>{t('maestroSurface.missionsNote')}</p>
      <ConfirmDialog
        open={Boolean(asking)}
        title={t('maestroSurface.cancelTitle')}
        description={t('maestroSurface.cancelMessage')}
        confirmLabel={t('maestroSurface.cancel')}
        cancelLabel={t('maestroSurface.keep')}
        onConfirm={() => {
          if (asking) void missions.cancel(asking);
          setAsking(null);
        }}
        onCancel={() => setAsking(null)}
      />
    </>
  );
};
