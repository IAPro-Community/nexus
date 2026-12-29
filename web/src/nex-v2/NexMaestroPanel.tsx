import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  confirmNexMaestroAction,
  listNexMaestroSubmissions,
  NexMaestroError,
  nexMaestroObservedStatus,
  proposeNexMaestroAction,
  reconcileNexMaestroAction,
  type NexMaestroAction,
  type NexMaestroList,
} from './nexMaestroClient';
import type { NexV2ActionReceipt } from './nexV2Types';
import './nexMaestroMessages';
import styles from './NexChatTab.module.scss';

interface MaestroProps {
  projectId: string;
  onReceipt: (receipt: NexV2ActionReceipt) => void;
  onClose: () => void;
}

type Screen =
  | { kind: 'list' }
  | { kind: 'review' | 'result' | 'unknown'; receipt: NexV2ActionReceipt }
  | { kind: 'error'; code: NexMaestroError['code'] | 'expired' };

const button = styles.smallBtn + ' ' + styles.copyReplyButton;
const primary = styles.primarySmallBtn + ' ' + styles.copyReplyButton;

export function NexMaestroPanel({ projectId, onReceipt, onClose }: MaestroProps) {
  const { t, i18n } = useTranslation('nexMaestro');
  const [list, setList] = useState<NexMaestroList>();
  const [id, setId] = useState('');
  const [screen, setScreen] = useState<Screen>({ kind: 'list' });
  const [checked, setChecked] = useState(false);
  const [busy, setBusy] = useState(false);
  const request = useRef<AbortController | null>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  const selected = list?.submissions.find((item) => item.submissionId === id);
  const receipt = 'receipt' in screen ? screen.receipt : undefined;
  const review = screen.kind === 'review' ? screen.receipt : undefined;
  const cancel = receipt?.action_id === 'cancel_maestro_submission';
  const expiry = review ? Date.parse(review.created_at) + 300000 : 0;
  const numbers = new Intl.NumberFormat(i18n.language);

  const run = useCallback(
    async (
      task: (signal: AbortSignal) => Promise<NexMaestroList | NexV2ActionReceipt>,
      decision?: NexV2ActionReceipt,
    ) => {
      if (request.current) return;
      const controller = new AbortController();
      request.current = controller;
      setBusy(true);
      try {
        const result = await task(controller.signal);
        if (controller.signal.aborted) return;
        if ('submissions' in result) {
          setList(result);
          setId('');
          setScreen({ kind: 'list' });
        } else {
          setChecked(false);
          onReceipt(result);
          setScreen({ kind: result.status === 'PROPOSED' ? 'review' : 'result', receipt: result });
        }
      } catch (error) {
        if (controller.signal.aborted) return;
        const code = error instanceof NexMaestroError ? error.code : 'unavailable';
        setScreen(
          code === 'unknown' && decision
            ? { kind: 'unknown', receipt: decision }
            : { kind: 'error', code },
        );
      } finally {
        if (request.current === controller) {
          request.current = null;
          setBusy(false);
        }
      }
    },
    [onReceipt],
  );

  const reload = useCallback(
    () => void run((signal) => listNexMaestroSubmissions(projectId, signal)),
    [projectId, run],
  );
  useLayoutEffect(() => {
    reload();
    return () => {
      request.current?.abort();
      request.current = null;
    };
  }, [reload]);

  useEffect(() => {
    heading.current?.focus();
    if (!review) return;
    const timer = window.setTimeout(
      () => {
        if (!request.current) setScreen({ kind: 'error', code: 'expired' });
      },
      Math.max(0, expiry - Date.now()),
    );
    return () => window.clearTimeout(timer);
  }, [expiry, review, screen]);

  const propose = (action: NexMaestroAction) =>
    void run((signal) => proposeNexMaestroAction(projectId, id, action, signal));
  const decide = (approved: boolean) => {
    if (!review || request.current || (approved && cancel && !checked)) return;
    if (Date.now() >= expiry) return setScreen({ kind: 'error', code: 'expired' });
    void run((signal) => confirmNexMaestroAction(review, approved, signal), review);
  };

  return (
    <section
      className={styles.chatContainer}
      data-nex-maestro-panel
      aria-label={t('title')}
      onKeyDown={(event) => {
        if (event.key !== 'Escape') return;
        event.stopPropagation();
        onClose();
      }}
    >
      <div className={styles.chatMessages}>
        <h3 ref={heading} tabIndex={-1} className={styles.chatText}>
          {t('title')}
          {receipt && ' · ' + t(cancel ? 'cancelTitle' : 'readTitle')}
        </h3>
        <p className={styles.chatText}>
          {t('project', {
            id: list?.projectName ? list.projectName + ' · ' + projectId : projectId,
          })}
        </p>
        {screen.kind === 'list' &&
          list &&
          (list.submissions.length ? (
            <>
              {list.total > list.submissions.length && (
                <p className={styles.chatText}>
                  {t('partial', {
                    shown: numbers.format(list.submissions.length),
                    total: numbers.format(list.total),
                  })}
                </p>
              )}
              <div>
                <div className={styles.threadPicker}>
                  <select
                    aria-label={t('submission')}
                    value={id}
                    data-nex-maestro-submission
                    disabled={busy}
                    onChange={(event) => setId(event.target.value)}
                  >
                    <option value="">{t('choose')}</option>
                    {list.submissions.map((item) => (
                      <option key={item.submissionId} value={item.submissionId}>
                        {t(item.status)} · {item.submissionId}
                      </option>
                    ))}
                  </select>
                </div>
              </div>
              {selected && (
                <>
                  <p className={styles.chatText}>{selected.submissionId}</p>
                  <div className={styles.toolbar}>
                    <button
                      type="button"
                      className={primary}
                      data-nex-maestro-read
                      disabled={busy}
                      onClick={() => propose('read_maestro_submission')}
                    >
                      {t('read')}
                    </button>
                    {list.canCancel &&
                      ['PENDING_WORKER', 'CLAIMED', 'DISPATCHED'].includes(selected.status) && (
                        <button
                          type="button"
                          className={button}
                          data-nex-maestro-cancel
                          disabled={busy}
                          onClick={() => propose('cancel_maestro_submission')}
                        >
                          {t('cancel')}
                        </button>
                      )}
                  </div>
                </>
              )}
            </>
          ) : (
            <p className={styles.chatText} role="status">
              {t('empty')}
            </p>
          ))}
        {receipt && (
          <p className={styles.chatText}>
            <strong>{receipt.params?.submission_id}</strong>
            {review && ' · ' + t(review.params?.status ?? 'unavailable')}
          </p>
        )}
        {review && (
          <>
            <p className={styles.chatText}>{t(cancel ? 'cancelHint' : 'readHint')}</p>
            {cancel && (
              <label className={styles.chatText}>
                <input
                  type="checkbox"
                  data-nex-maestro-checked
                  checked={checked}
                  disabled={busy}
                  onChange={(event) => setChecked(event.target.checked)}
                />
                {t('checked')}
              </label>
            )}
          </>
        )}
        {screen.kind === 'result' && (
          <p className={styles.chatText} role="status" data-nex-maestro-result>
            {t(
              nexMaestroObservedStatus(screen.receipt) ??
                (screen.receipt.status === 'FAILED' ? 'actionFailed' : screen.receipt.status),
            )}
          </p>
        )}
        {screen.kind === 'error' && (
          <p className={styles.chatText} role="alert">
            {t(screen.code)}
          </p>
        )}
        {screen.kind === 'unknown' && (
          <>
            <p className={styles.chatText} role="alert">
              {t('unknown')}
            </p>
            <div className={styles.toolbar}>
              <button
                type="button"
                className={primary}
                data-nex-maestro-reconcile
                disabled={busy}
                onClick={() =>
                  void run(
                    (signal) => reconcileNexMaestroAction(screen.receipt, signal),
                    screen.receipt,
                  )
                }
              >
                {t('reconcile')}
              </button>
            </div>
          </>
        )}
        {busy && (
          <p className={styles.chatText} role="status">
            {t('busy')}
          </p>
        )}
      </div>
      <div className={styles.editingNotice}>
        {review ? (
          <>
            <button
              type="button"
              data-nex-maestro-deny
              className={button}
              disabled={busy}
              onClick={() => decide(false)}
            >
              {t('deny')}
            </button>
            <button
              type="button"
              data-nex-maestro-confirm
              className={busy || (cancel && !checked) ? button : primary}
              disabled={busy || (cancel && !checked)}
              onClick={() => decide(true)}
            >
              {t(cancel ? 'confirmCancel' : 'confirmRead')}
            </button>
          </>
        ) : (
          <button type="button" className={button} data-nex-maestro-back onClick={onClose}>
            {t('back')}
          </button>
        )}
        {!review && screen.kind !== 'unknown' && (
          <button
            type="button"
            className={button}
            data-nex-maestro-refresh
            disabled={busy}
            onClick={reload}
          >
            {t('refresh')}
          </button>
        )}
      </div>
    </section>
  );
}
