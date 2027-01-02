export type AttentionPushReason =
  'QUESTION' | 'APPROVAL' | 'AUTH' | 'ERROR' | 'TASK_COMPLETED' | string;

export function attentionPushContext(
  reason: AttentionPushReason,
  attentionContext: string,
  taskSummary: string,
  formattedBody: string,
): string {
  if (reason === 'TASK_COMPLETED') return '';
  return attentionContext || taskSummary || formattedBody;
}

function truncate(text: string, max = 160): string {
  const clean = text.replace(/\s+/g, ' ').trim();
  if (clean.length <= max) return clean;
  return `${clean.slice(0, max - 1)}…`;
}

export function formatAttentionPushBody(input: {
  reason: AttentionPushReason;
  context: string;
  promptKind?: string;
  agentName?: string;
  projectName?: string;
  translate: (key: string, options?: Record<string, string>) => string;
  /** Cross-project or hidden-tab copy includes project name explicitly. */
  rich?: boolean;
}): string {
  const context = truncate(input.context || '');
  // An end has nothing to quote; a question without text is not one.
  if (!context && input.reason !== 'TASK_COMPLETED') return '';

  const agent = (input.agentName || '').trim();
  const project = (input.projectName || '').trim();
  const who = input.rich && project && agent ? `${project} · ${agent}` : agent || project;
  const leadKey =
    input.reason === 'ERROR'
      ? 'error'
      : input.reason === 'TASK_COMPLETED'
        ? 'completed'
        : input.reason === 'APPROVAL'
          ? 'approval'
          : input.reason === 'AUTH'
            ? 'auth'
            : input.promptKind === 'yn'
              ? 'confirmation'
              : 'question';
  const lead = input.translate(
    `notifications.pushCopy.${leadKey}${who ? 'WithWho' : ''}`,
    who ? { who } : undefined,
  );

  if (!context) return input.translate('notifications.pushCopy.leadOnly', { lead });
  return input.translate('notifications.pushCopy.body', {
    lead,
    context,
    action: input.translate('notifications.pushCopy.openAction'),
  });
}

/** Browser push is only useful when the tab is not already in front. */
export function shouldSendBrowserAttentionPush(opts: {
  permission: NotificationPermission | string;
  documentHidden?: boolean;
  reason: AttentionPushReason;
  context: string;
  promptKind?: string;
  notificationsEnabled?: boolean;
}): boolean {
  if (opts.notificationsEnabled === false) return false;
  if (opts.permission !== 'granted') return false;
  if (opts.documentHidden === false) return false;
  if (
    opts.reason !== 'QUESTION' &&
    opts.reason !== 'APPROVAL' &&
    opts.reason !== 'AUTH' &&
    opts.reason !== 'ERROR' &&
    opts.reason !== 'TASK_COMPLETED'
  ) {
    return false;
  }
  const context = (opts.context || '').trim();
  const completed = opts.reason === 'TASK_COMPLETED';
  if (!context && !completed) return false;
  if (opts.promptKind === 'none' && !completed) return false;
  if (/o agente requer atenção/i.test(context) || /atenção necessária no terminal/i.test(context)) {
    return false;
  }
  return true;
}
