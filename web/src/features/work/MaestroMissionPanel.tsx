import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Card, InlineAlert } from '../../design-system';
import { nexusApi } from '../../nexus/api';
import type { MaestroSubmissionSnapshot, MaestroSubmissionStatusRow, Project } from '../../types';
import { asArray } from '../../lib/safeArray';
import styles from './MaestroMissionPanel.module.scss';

const REFRESH_MS = 4000;
const ACTIVE_STATUSES = new Set(['PENDING_WORKER', 'CLAIMED', 'DISPATCHED', 'CANCEL_REQUESTED']);

// Monitor of Maestro-owned durable submissions for this project. It is an
// observation surface only: the Nexus never redispatches, reschedules or
// fabricates state. Maestro unavailability renders a distinct state without
// any local fallback execution.
export function MaestroMissionPanel({ project }: { project: Project }) {
  const { t } = useTranslation();
  const [snapshot, setSnapshot] = useState<MaestroSubmissionSnapshot | null>(null);
  const [open, setOpen] = useState(false);
  const [unavailable, setUnavailable] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [cancelling, setCancelling] = useState<string | null>(null);
  const [cancelFailed, setCancelFailed] = useState(false);
  const [usageImported, setUsageImported] = useState(0);
  const [refresh, setRefresh] = useState(0);
  const active = useRef<symbol | null>(null);
  const imported = useRef<string | null>(null);
  const importing = useRef<symbol | null>(null);

  useEffect(() => {
    setSnapshot(null);
    setUnavailable(false);
    setRefreshing(false);
    setCancelFailed(false);
    setCancelling(null);
    setUsageImported(0);
    imported.current = null;
    return () => {
      importing.current = null;
    };
  }, [project.id]);

  useEffect(() => {
    if (!open) return;
    const scope = Symbol();
    active.current = scope;
    let pending = false;
    let timer: number | undefined;

    // An import can span several pages. Keep observing the queue while it
    // runs, but never start a second import for the same mounted project.
    const importUsage = async (cursor: string) => {
      if (importing.current || imported.current === cursor) return;
      const request = Symbol();
      importing.current = request;
      try {
        const usage = await nexusApi.importMaestroSubmissionUsage(project.id);
        if (importing.current !== request) return;
        imported.current = cursor;
        if (usage.imported > 0) setUsageImported((count) => count + usage.imported);
      } catch {
        // Retry on the next poll without discarding the observed queue.
      } finally {
        if (importing.current === request) importing.current = null;
      }
    };

    // The Bridge deadline exceeds the refresh interval. Wait for settlement
    // before scheduling again so a slow but valid snapshot can be displayed.
    const poll = async () => {
      if (pending || document.hidden || active.current !== scope) return;
      window.clearTimeout(timer);
      pending = true;
      setRefreshing(true);
      try {
        const result = await nexusApi.listMaestroSubmissions(project.id, { limit: 20 });
        if (active.current !== scope) return;
        setSnapshot(result);
        setUnavailable(false);
        if (result.total > 0) void importUsage(result.cursor);
      } catch {
        if (active.current === scope) {
          setSnapshot(null);
          setUnavailable(true);
        }
      } finally {
        pending = false;
        if (active.current === scope) {
          setRefreshing(false);
          timer = window.setTimeout(poll, REFRESH_MS);
        }
      }
    };
    void poll();
    document.addEventListener('visibilitychange', poll);
    return () => {
      active.current = null;
      window.clearTimeout(timer);
      document.removeEventListener('visibilitychange', poll);
    };
  }, [open, project.id, refresh]);

  const cancel = async (row: MaestroSubmissionStatusRow) => {
    const scope = active.current;
    if (!scope || !ACTIVE_STATUSES.has(row.status) || cancelling) return;
    setCancelling(row.submissionId);
    setCancelFailed(false);
    try {
      await nexusApi.cancelMaestroSubmission(project.id, row.submissionId);
      if (active.current === scope) setRefresh((value) => value + 1);
    } catch {
      if (active.current === scope) setCancelFailed(true);
    } finally {
      if (active.current === scope) setCancelling(null);
    }
  };

  const rows = asArray<MaestroSubmissionStatusRow>(snapshot?.submissions);

  return (
    <Card className={styles.panel}>
      <details
        onToggle={(event) => {
          setOpen(event.currentTarget.open);
          if (!event.currentTarget.open) {
            setCancelling(null);
            setCancelFailed(false);
            setSnapshot(null);
          }
        }}
      >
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
                {ACTIVE_STATUSES.has(row.status) && (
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
