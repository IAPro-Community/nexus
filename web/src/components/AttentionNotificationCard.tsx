import React from 'react';
import { useTranslation } from 'react-i18next';
import { AlertCircle, HelpCircle, X } from 'lucide-react';
import type { RuntimeSession } from '../types';
import { sanitizeAttentionText } from './attentionText';
import { AttentionReply } from './AttentionReply';
import { attentionCardActions } from './attentionActions';

export interface AttentionNotificationCardProps {
  runtime: RuntimeSession;
  onFocusRuntime: (runtimeId: string) => void;
  onDismiss: (runtimeId: string) => void;
}

export const AttentionNotificationCard: React.FC<AttentionNotificationCardProps> = ({
  runtime,
  onFocusRuntime,
  onDismiss,
}) => {
  const { t } = useTranslation();

  const projName = sanitizeAttentionText(runtime.project_name, t('rail.projects', 'Project'));
  const promptKind = runtime.prompt_kind || 'free_text';
  const isApproval = runtime.attention_reason === 'APPROVAL';
  const contextText = sanitizeAttentionText(runtime.attention_context, '');
  const runtimeLabel =
    runtime.title && runtime.title !== runtime.runtime_id
      ? runtime.title
      : runtime.runtime_id.length > 16
        ? `${runtime.runtime_id.slice(0, 16)}…`
        : runtime.runtime_id;
  const actions = attentionCardActions(runtime);

  if (!contextText) {
    return null;
  }

  const dialogLabel = isApproval
    ? t('attention.approvalRequired', {
        project: projName,
        defaultValue: `Approval required in ${projName}`,
      })
    : t('attention.agentWaiting', {
        project: projName,
        defaultValue: `Agent waiting in ${projName}`,
      });

  return (
    <article
      className="nx-uui-notification"
      role="alertdialog"
      aria-live="assertive"
      aria-label={dialogLabel}
    >
      <div className="nx-uui-notification__container">
        <div
          className={`nx-uui-notification__icon-wrap nx-uui-notification__icon-wrap--${isApproval ? 'rose' : 'amber'}`}
        >
          {isApproval ? (
            <AlertCircle className="nx-uui-notification__icon text-[var(--nx-danger)]" size={20} />
          ) : (
            <HelpCircle className="nx-uui-notification__icon text-[var(--nx-warning)]" size={20} />
          )}
        </div>

        <div className="nx-uui-notification__content">
          <div className="nx-uui-notification__header">
            <div className="nx-uui-notification__badges">
              <span className="nx-uui-badge nx-uui-badge--brand">{projName}</span>
              <span className={`nx-uui-badge nx-uui-badge--${isApproval ? 'rose' : 'amber'}`}>
                {isApproval
                  ? t('attention.approval', 'Approval')
                  : promptKind === 'yn'
                    ? t('attention.yesNo', 'Yes/No')
                    : promptKind === 'choice'
                      ? t('attention.choice', 'Choice')
                      : t('attention.response', 'Response')}
              </span>
              <span className="nx-uui-notification__id" title={runtime.runtime_id}>
                {runtimeLabel}
              </span>
            </div>
            <button
              type="button"
              className="nx-uui-notification__close"
              onClick={() => onDismiss(runtime.runtime_id)}
              aria-label={t('attention.dismiss', 'Dismiss notification')}
              title={t('attention.dismissTitle', 'Dismiss')}
            >
              <X size={15} />
            </button>
          </div>

          <p className="nx-uui-notification__text">
            {promptKind === 'yn'
              ? t('attention.confirmationPending', {
                  context: contextText,
                  defaultValue: `Confirmation pending: ${contextText}`,
                })
              : promptKind === 'choice'
                ? t('attention.choicePending', {
                    context: contextText,
                    defaultValue: `Choice pending: ${contextText}`,
                  })
                : contextText}
          </p>
          <p
            className="nx-uui-notification__hint"
            style={{ margin: '4px 0 0', fontSize: '0.786rem', color: 'var(--nx-muted)' }}
          >
            {!actions.showTextInput
              ? t('attention.openTerminalToRespond', 'Open the agent terminal to respond securely.')
              : t('attention.hint', 'Reply here or open the agent terminal.')}
          </p>

          <AttentionReply runtime={runtime} onOpenTerminal={onFocusRuntime} />
        </div>
      </div>
    </article>
  );
};
