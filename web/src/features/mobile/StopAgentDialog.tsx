import React, { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { ConfirmDialog } from '../../design-system';
import type { AgentStopState } from './useAgentStop';

/** The one question asked before an agent is stopped, wherever it was asked from. */
export const StopAgentDialog: React.FC<{
  state: AgentStopState;
  name: string;
  projectName?: string;
  onConfirm: () => void;
  onDismiss: () => void;
}> = ({ state, name, projectName, onConfirm, onDismiss }) => {
  const { t } = useTranslation();
  const unconfirmed = state === 'unconfirmed';
  // Confirming also closes the dialog, which it reports as a cancel. That is
  // not the person giving up: the answer of the server is still to come.
  const confirmed = useRef(false);
  useEffect(() => {
    confirmed.current = false;
  }, [state]);
  return (
    <ConfirmDialog
      open={state === 'asking' || unconfirmed}
      title={
        unconfirmed
          ? t('mobile.stop.unconfirmedTitle')
          : t('mobile.stop.confirmTitle', { agent: name })
      }
      description={
        unconfirmed
          ? t('mobile.stop.unconfirmed', { agent: name })
          : t('mobile.stop.confirm', { project: projectName || '—' })
      }
      confirmLabel={unconfirmed ? t('mobile.stop.again') : t('mobile.stop.yes')}
      cancelLabel={t('common.cancel')}
      onConfirm={() => {
        confirmed.current = true;
        onConfirm();
      }}
      onCancel={() => {
        if (!confirmed.current && state !== 'stopping') onDismiss();
      }}
    />
  );
};
