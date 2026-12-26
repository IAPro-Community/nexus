import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Card, InlineAlert } from '../../design-system';
import type { MaestroSubmissionStatusRow, Project } from '../../types';
import { asArray } from '../../lib/safeArray';
import { isMissionActive, useMaestroMissions } from '../../shared/useMaestroMissions';
import styles from './MaestroMissionPanel.module.scss';

// Monitor of Maestro-owned durable submissions for this project. It is an
// observation surface only: the Nexus never redispatches, reschedules or
// fabricates state. Maestro unavailability renders a distinct state without
// any local fallback execution.
export function MaestroMissionPanel({ project }: { project: Project }) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const { snapshot, unavailable, refreshing, cancelling, cancelFailed, usageImported, cancel } =
    useMaestroMissions(project.id, open);

  const rows = asArray<MaestroSubmissionStatusRow>(snapshot?.submissions);

  return (
    <Card className={styles.panel}>
      <details onToggle={(event) => setOpen(event.currentTarget.open)}>
        <summary className={styles.summary}>
          {t('flow.maestroMissionTitle', 'Missões do Maestro · fila durável')}
        </summary>
        <p className={styles.description}>
          {t(
            'flow.maestroMissionDescription',
            'Submissões duráveis Maestro-owned deste projeto. O Nexus apenas observa: o despacho e os receipts pertencem ao Maestro.',
          )}
        </p>
        {!snapshot && !unavailable ? (
          <p className={styles.hint}>{t('flow.maestroMissionLoading', 'Carregando submissões…')}</p>
        ) : unavailable ? (
          <InlineAlert
            tone="warning"
            title={t('flow.maestroMissionUnavailableTitle', 'Maestro indisponível')}
          >
            {t(
              'flow.maestroMissionUnavailableText',
              'As submissões duráveis existentes continuam no Maestro. Não há execução alternativa no Nexus.',
            )}
          </InlineAlert>
        ) : rows.length === 0 ? (
          <p className={styles.hint}>
            {t(
              'flow.maestroMissionEmpty',
              'Nenhuma submissão durável ainda. Admita uma missão a partir de um pré-validação pronta.',
            )}
          </p>
        ) : (
          <ul className={styles.rows}>
            {rows.map((row) => (
              <li key={row.submissionId} className={styles.row}>
                <div className={styles.identity}>
                  <strong>{row.submissionId}</strong>
                  <span className={styles.status}>{row.status}</span>
                </div>
                <small className={styles.meta}>
                  {t('flow.maestroMissionTasks', 'Tarefas')}: {row.taskCount} ·{' '}
                  {asArray<string>(row.providers).join(', ')}
                </small>
                {isMissionActive(row.status) && (
                  <Button
                    className={styles.cancel}
                    disabled={Boolean(cancelling)}
                    onClick={() => void cancel(row)}
                  >
                    {cancelling === row.submissionId
                      ? t('flow.maestroMissionCancelling', 'Solicitando…')
                      : t('flow.maestroMissionCancel', 'Cancelar')}
                  </Button>
                )}
              </li>
            ))}
          </ul>
        )}
        {cancelFailed && (
          <InlineAlert
            tone="danger"
            title={t('flow.maestroMissionCancelFailedTitle', 'Cancelamento não confirmado')}
          >
            {t(
              'flow.maestroMissionCancelFailedText',
              'A solicitação foi registrada ou rejeitada pelo Maestro; o estado real permanece na fila.',
            )}
          </InlineAlert>
        )}
        {refreshing && snapshot && (
          <p className={styles.hint} aria-live="polite">
            {t('flow.maestroMissionRefreshing', 'Atualizando…')}
          </p>
        )}
        {usageImported > 0 && (
          <p className={styles.hint} aria-live="polite">
            {t(
              'flow.maestroMissionUsageImported',
              'Uso medido registrado no custo: {{count}} submissões',
              {
                count: usageImported,
              },
            )}
          </p>
        )}
      </details>
    </Card>
  );
}
