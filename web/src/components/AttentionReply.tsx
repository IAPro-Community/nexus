import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Check, Send, Terminal } from 'lucide-react';
import { api } from '../api';
import type { RuntimeSession } from '../types';
import { sanitizeAttentionText } from './attentionText';
import { attentionResponseGuardForRuntime } from './attentionResponseGuard';
import { attentionCardActions } from './attentionActions';

/**
 * Answers an agent's question without opening its terminal. Shared by the
 * floating card and the phone's agent list: both must obey the same guard.
 */
export const AttentionReply: React.FC<{
  runtime: RuntimeSession;
  onOpenTerminal: (runtimeId: string) => void;
  /** Receives what was sent, in the words of the person. */
  onAnswered?: (answer: string) => void;
}> = ({ runtime, onOpenTerminal, onAnswered }) => {
  const { t } = useTranslation();
  const [inputText, setInputText] = useState('');
  const [sending, setSending] = useState(false);
  const [submitted, setSubmitted] = useState(false);
  const [answer, setAnswer] = useState('');
  const [responseError, setResponseError] = useState('');
  const promptKind = runtime.prompt_kind || 'free_text';
  const actions = attentionCardActions(runtime);

  const handleSend = async (text: string, label = text) => {
    const guard = attentionResponseGuardForRuntime(runtime);
    if (!text.trim() || sending || submitted || !guard) return;
    setSending(true);
    setResponseError('');
    try {
      await api.respondAttention(runtime.runtime_id, { input: text }, guard);
      setInputText('');
      setAnswer(label);
      onAnswered?.(label);
      // 202 means submitted to the runtime, NOT confirmed by its provider.
      // Preserve the card until an authoritative new state arrives or the
      // user explicitly dismisses it.
      setSubmitted(true);
    } catch {
      setResponseError(
        t(
          'attention.responseStale',
          'The request may have changed or the delivery is uncertain. Open the terminal to verify.',
        ),
      );
    } finally {
      setSending(false);
    }
  };

  const handleChoose = async (optionId: string, label: string) => {
    const guard = attentionResponseGuardForRuntime(runtime);
    if (!optionId || sending || submitted || !guard) return;
    setSending(true);
    setResponseError('');
    try {
      await api.respondAttention(runtime.runtime_id, { option_id: optionId }, guard);
      setAnswer(label);
      onAnswered?.(label);
      setSubmitted(true);
    } catch {
      setResponseError(
        t(
          'attention.responseStale',
          'The request may have changed or the delivery is uncertain. Open the terminal to verify.',
        ),
      );
    } finally {
      setSending(false);
    }
  };

  return (
    <>
      {submitted ? (
        <p role="status" className="nx-uui-notification__hint">
          {t('attention.submittedAwaitingProvider')} {t('attention.youAnswered', { answer })}
        </p>
      ) : null}
      {responseError ? (
        <p role="alert" className="nx-uui-notification__hint">
          {responseError}
        </p>
      ) : null}
      <div className="nx-uui-notification__footer">
        <div className="nx-uui-notification__quick-actions">
          {actions.showYesNo ? (
            <>
              <button
                type="button"
                // Same weight as "no": the screen must not suggest an approval.
                className="nx-uui-btn nx-uui-btn--secondary"
                onClick={() => handleSend('y', t('attention.yes'))}
                disabled={sending || submitted}
              >
                <Check size={13} />
                <span>{t('attention.yes', 'Yes (y)')}</span>
              </button>
              <button
                type="button"
                className="nx-uui-btn nx-uui-btn--secondary"
                onClick={() => handleSend('n', t('attention.no'))}
                disabled={sending || submitted}
              >
                <span>{t('attention.no', 'No (n)')}</span>
              </button>
            </>
          ) : null}
          {actions.showStructuredChoices
            ? (runtime.attention_options || []).map((option) => (
                <button
                  key={option.option_id}
                  type="button"
                  className="nx-uui-btn nx-uui-btn--secondary"
                  data-tour="attention-structured-choice"
                  onClick={() =>
                    void handleChoose(
                      option.option_id,
                      sanitizeAttentionText(option.name, option.option_id),
                    )
                  }
                  disabled={sending || submitted}
                >
                  <span>{sanitizeAttentionText(option.name, option.option_id)}</span>
                </button>
              ))
            : null}
          {actions.showOpenTerminal ? (
            <button
              type="button"
              className="nx-uui-btn nx-uui-btn--tertiary"
              onClick={() => onOpenTerminal(runtime.runtime_id)}
            >
              <Terminal size={13} />
              <span>{t('attention.viewTerminal', 'View Terminal')}</span>
            </button>
          ) : null}
        </div>

        {actions.showTextInput ? (
          <form
            className="nx-uui-notification__form"
            onSubmit={(e) => {
              e.preventDefault();
              void handleSend(inputText);
            }}
          >
            <input
              type="text"
              className="nx-uui-input"
              placeholder={
                promptKind === 'choice'
                  ? t('attention.placeholderChoice', 'Type choice number…')
                  : t('attention.placeholderText', 'Type response…')
              }
              value={inputText}
              onChange={(e) => setInputText(e.target.value)}
              disabled={sending || submitted}
            />
            <button
              type="submit"
              className="nx-uui-btn nx-uui-btn--icon-submit"
              disabled={!inputText.trim() || sending || submitted}
              aria-label={t('attention.sendResponse', 'Send response')}
              title={t('attention.sendResponse', 'Send response')}
            >
              <Send size={13} />
            </button>
          </form>
        ) : null}
      </div>
    </>
  );
};
