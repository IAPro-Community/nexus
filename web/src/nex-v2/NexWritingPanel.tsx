import { useLayoutEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { NexCopyReplyButton } from './NexCopyReplyButton';
import { NexCostReview, type PendingNexCost } from './NexCostReview';
import { previewNexWriting, sendNexV2Chat } from './nexV2Client';
import './nexWritingMessages';
import ui from './NexChatTab.module.scss';
import styles from './NexWritingPanel.module.scss';

type Quote = Exclude<Awaited<ReturnType<typeof previewNexWriting>>, string | undefined>;
type Review = { quote: Quote; message: string };
const button = ui.smallBtn + ' ' + ui.copyReplyButton;
const primary = ui.sendBtn + ' ' + ui.copyReplyButton;
const choices = {
  task: ['revise', 'email', 'translate'],
  tone: ['neutral', 'friendly', 'formal'],
  target: ['pt-BR', 'en', 'es'],
};

export default function NexWritingPanel({
  projectId,
  initialText,
  onClose,
  onSendingChange,
}: {
  projectId: string;
  initialText: string;
  onClose: () => void;
  onSendingChange?: (sending: boolean) => void;
}) {
  const { t, i18n } = useTranslation('nexWriting');
  const language = i18n.resolvedLanguage ?? i18n.language;
  const [original, setOriginal] = useState(initialText);
  const [settings, setSettings] = useState<Record<string, string>>({
    task: 'revise',
    tone: 'neutral',
    target: choices.target.includes(language) ? language : 'pt-BR',
  });
  const [review, setReview] = useState<Review>();
  const [approval, setApproval] = useState<PendingNexCost>();
  const [answer, setAnswer] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const pending = useRef<AbortController | null>(null);
  const title = useRef<HTMLElement>(null);
  const quote = review?.quote;
  const message =
    '[NEX-WRITING]\n' +
    t('instruction', {
      task: t(settings.task),
      tone: t(settings.tone),
      target: t(settings.target),
    }) +
    '\n' +
    original;
  const tooLong = new TextEncoder().encode(message).byteLength > 8000;

  useLayoutEffect(
    () => () => {
      pending.current?.abort();
      if (pending.current) onSendingChange?.(false);
      pending.current = null;
    },
    [onSendingChange],
  );
  useLayoutEffect(() => {
    title.current?.focus();
  }, [review, answer, approval, error]);

  function edit(reason = '') {
    pending.current?.abort();
    pending.current = null;
    onSendingChange?.(false);
    setBusy(false);
    setReview(undefined);
    setApproval(undefined);
    setAnswer('');
    setError(reason);
  }
  function back() {
    if (busy || (review && !answer)) edit(busy && review ? 'failed' : '');
    else onClose();
  }
  async function submit() {
    if (pending.current || !original.trim() || tooLong) return;
    const controller = new AbortController();
    pending.current = controller;
    const { signal } = controller;
    setBusy(true);
    setError('');
    try {
      if (!review) {
        const estimate = await previewNexWriting(projectId, signal);
        if (signal.aborted) return;
        if (typeof estimate === 'object') setReview({ quote: estimate, message });
        else setError(estimate ?? 'unavailable');
        return;
      }
      const consent = approval?.confirmation;
      if (!consent) {
        const fresh = await previewNexWriting(projectId, signal, review.quote.binding);
        if (signal.aborted) return;
        if (typeof fresh !== 'object') return edit(fresh ?? 'unavailable');
        if (
          (Object.keys(review.quote) as (keyof Quote)[]).some(
            (key) => review.quote[key] !== fresh[key],
          )
        )
          return edit('changed');
      }
      if (consent && consent.expiresAt <= Date.now()) return edit('failed');
      setApproval(undefined);
      onSendingChange?.(true);
      const result = await sendNexV2Chat(review.message, [], projectId, {
        persist: false,
        writing: review.quote,
        language: settings.target,
        costConfirmationToken: consent?.token,
        signal,
      });
      if (signal.aborted) return;
      const next = result.costConfirmation;
      const destination = review.quote;
      if (
        next &&
        !consent &&
        destination.fallback &&
        next.provider === destination.provider &&
        next.profile === destination.profile &&
        next.model === destination.model &&
        next.samples === destination.samples &&
        next.microUSD === destination.microUSD
      ) {
        setApproval({ confirmation: next, message: review.message, regenerate: false });
      } else if (
        result.source === 'configured_model' &&
        !result.incomplete &&
        result.answer.trim()
      ) {
        setAnswer(result.answer);
      } else edit(result.errorCode === 'request_conflict' ? 'changed' : 'failed');
    } finally {
      if (pending.current === controller) {
        pending.current = null;
        setBusy(false);
        if (review) onSendingChange?.(false);
      }
    }
  }

  if (approval)
    return (
      <NexCostReview review={approval} onCancel={() => edit()} onConfirm={() => void submit()} />
    );
  return (
    <section
      className={ui.chatContainer}
      data-nex-writing
      data-feature-tour-scope="nex-writing"
      aria-label={t('title')}
      onKeyDown={(event) => {
        if (event.key === 'Escape' && !event.nativeEvent.isComposing) {
          event.stopPropagation();
          back();
        }
      }}
    >
      <div className={ui.chatMessages} key={answer ? 'answer' : review ? 'review' : 'editor'}>
        <strong ref={title} tabIndex={-1} className={ui.welcomeTitle}>
          {t(answer ? 'result' : quote ? 'destination' : 'title')}
        </strong>
        {answer ? (
          <>
            <div className={styles.columns} data-nex-writing-columns>
              <div>
                <strong className={ui.sourceLabel}>{t('original')}</strong>
                <p className={ui.chatText} dir="auto">
                  {original}
                </p>
              </div>
              <div>
                <strong className={ui.sourceLabel}>{t(settings.target)}</strong>
                <p className={ui.chatText} dir="auto" lang={settings.target}>
                  {answer}
                </p>
              </div>
            </div>
            <p className={ui.sourceLabel}>{t('check')}</p>
          </>
        ) : quote ? (
          <>
            <strong className={ui.chatText} dir="ltr">
              {quote.destination}
            </strong>
            <strong className={ui.chatText}>
              {[quote.provider, quote.profile, quote.model].filter(Boolean).join(' · ')}
            </strong>
            <p className={ui.chatText} role="status">
              {quote.microUSD === undefined
                ? t('translation:nexCost.unknown')
                : t('translation:nexCost.estimate', {
                    amount: new Intl.NumberFormat(language, {
                      style: 'currency',
                      currency: 'USD',
                      maximumFractionDigits: 6,
                    }).format(quote.microUSD / 1000000),
                    samples: new Intl.NumberFormat(language).format(quote.samples),
                  })}
            </p>
            {quote.fallback && <p className={ui.chatText}>{t('fallback')}</p>}
            <p className={ui.chatText}>{t('notice')}</p>
            <div className={ui.proposalBox}>
              <strong className={ui.chatText}>
                {[settings.task, settings.tone, settings.target].map((key) => t(key)).join(' · ')}
              </strong>
              <p className={ui.chatText} dir="auto">
                {original}
              </p>
            </div>
          </>
        ) : (
          <>
            {error && (
              <p className={ui.chatText} role="alert">
                {t(error)}
              </p>
            )}
            <div className={ui.threadPicker}>
              <label>
                {t('original')}
                <textarea
                  data-nex-writing-input
                  className={ui.chatInput}
                  value={original}
                  placeholder={t('paste')}
                  readOnly={busy}
                  rows={3}
                  spellCheck={false}
                  onChange={(event) => setOriginal(event.target.value)}
                />
              </label>
              {tooLong && (
                <p className={ui.chatText} role="alert">
                  {t('tooLong')}
                </p>
              )}
              <div className={styles.options}>
                {Object.entries(choices).map(([field, values]) => (
                  <label key={field}>
                    {t(field)}
                    <select
                      disabled={busy}
                      data-nex-writing-option={field}
                      value={settings[field]}
                      onChange={(event) =>
                        setSettings({ ...settings, [field]: event.target.value })
                      }
                    >
                      {values.map((value) => (
                        <option key={value} value={value}>
                          {t(value)}
                        </option>
                      ))}
                    </select>
                  </label>
                ))}
              </div>
              <p className={ui.sourceLabel}>{t('local')}</p>
            </div>
          </>
        )}
      </div>
      <div className={ui.editingNotice}>
        <button type="button" className={button} data-nex-writing-back onClick={back}>
          {t(busy ? 'stop' : review && !answer ? 'edit' : 'exit')}
        </button>
        {answer ? (
          <>
            <button type="button" className={button} onClick={() => edit()}>
              {t('edit')}
            </button>
            <NexCopyReplyButton text={answer} />
          </>
        ) : (
          <button
            type="button"
            className={primary}
            key={review ? 'send' : 'preview'}
            data-nex-writing-submit
            disabled={busy || !original.trim() || tooLong}
            onClick={() => void submit()}
          >
            {busy ? t('working') : review ? t('translation:nexCost.confirm') : t('preview')}
          </button>
        )}
      </div>
    </section>
  );
}
