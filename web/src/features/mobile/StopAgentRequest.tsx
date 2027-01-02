import React, { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import type { AgentInboxItem } from './agentInboxModel';
import { StopAgentDialog } from './StopAgentDialog';
import { useAgentStop } from './useAgentStop';

/** Stopping an agent found by name: it is not on the screen, so a notice says how it goes. */
export const StopAgentRequest: React.FC<{
  item: AgentInboxItem;
  onStopped: () => void;
  onClose: () => void;
}> = ({ item, onStopped, onClose }) => {
  const { t } = useTranslation();
  const name = item.title;
  // One notice per attempt: a notice reusing the id of one that is still
  // leaving the screen leaves with it, and the result would never be read.
  const notice = useRef<string | number>(undefined);
  const { state, stop, dismiss } = useAgentStop(
    { runtimeId: item.runtime.runtime_id, agentId: item.runtime.agent_id },
    () => {
      toast.success(t('mobile.stop.done', { agent: name }), { id: notice.current });
      onStopped();
      onClose();
    },
    'asking',
    // Another project was opened meanwhile: the notice is what is left to say it.
    () =>
      toast.error(t('mobile.stop.unconfirmed', { agent: name }), {
        id: notice.current,
        duration: Infinity,
        closeButton: true,
      }),
  );
  useEffect(() => {
    if (state === 'stopping')
      notice.current = toast.loading(t('mobile.stop.stopping', { agent: name }));
    else if (state === 'unconfirmed') toast.dismiss(notice.current);
  }, [name, state, t]);
  return (
    <StopAgentDialog
      state={state}
      name={name}
      projectName={item.projectName}
      onConfirm={() => void stop()}
      onDismiss={() => {
        dismiss();
        onClose();
      }}
    />
  );
};
