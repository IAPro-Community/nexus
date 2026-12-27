import React, { useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import type { AgentInboxItem } from './agentInboxModel';
import { StopAgentDialog } from './StopAgentDialog';
import { useAgentStop } from './useAgentStop';

const NOTICE = 'nexus-agent-stop';

/** Stopping an agent found by name: it is not on the screen, so a notice says how it goes. */
export const StopAgentRequest: React.FC<{
  item: AgentInboxItem;
  onStopped: () => void;
  onClose: () => void;
}> = ({ item, onStopped, onClose }) => {
  const { t } = useTranslation();
  const name = item.title;
  const { state, stop, dismiss } = useAgentStop(
    { runtimeId: item.runtime.runtime_id, agentId: item.runtime.agent_id },
    () => {
      toast.success(t('mobile.stop.done', { agent: name }), { id: NOTICE });
      onStopped();
      onClose();
    },
    'asking',
  );
  useEffect(() => {
    if (state === 'stopping')
      toast.loading(t('mobile.stop.stopping', { agent: name }), { id: NOTICE });
    else if (state === 'unconfirmed') toast.dismiss(NOTICE);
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
