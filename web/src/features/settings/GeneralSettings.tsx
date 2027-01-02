import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { Button, ConfirmDialog, Switch } from '../../design-system';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';
import { ShortcutsCard } from './ShortcutsCard';
import { useWorkspace } from '../../workspace/WorkspaceProvider';
import {
  isWorkspaceAutoRestoreEnabled,
  setWorkspaceAutoRestoreEnabled,
  subscribeWorkspaceAutoRestore,
} from '../../workspace/workspaceRestorePrefs';
import type { useSystemUpdates } from './useSystemUpdates';
import { VersionsCard } from './VersionsCard';

export const GeneralSettings: React.FC<{
  updates: ReturnType<typeof useSystemUpdates>;
  onTour: () => void;
}> = ({ updates, onTour }) => {
  const { t } = useTranslation();
  const workspace = useWorkspace();
  const [confirming, setConfirming] = useState(false);
  const [autoRestore, setAutoRestore] = useState(isWorkspaceAutoRestoreEnabled);

  useEffect(() => subscribeWorkspaceAutoRestore(setAutoRestore), []);

  return (
    <>
      <VersionsCard updates={updates} />
      <SettingsCard title={t('settings.workspace')}>
        <div data-tour="workspace-auto-restore">
          <Switch
            checked={autoRestore}
            onChange={(checked) => {
              setAutoRestore(checked);
              setWorkspaceAutoRestoreEnabled(checked);
            }}
            label={t('settings.autoRestoreLabel')}
            description={t('settings.autoRestoreHint')}
          />
        </div>
        <SettingsRow label={t('settings.tourLabel')} hint={t('settings.tourHint')}>
          <Button onClick={onTour}>{t('settings.replayTour')}</Button>
        </SettingsRow>
        <SettingsRow label={t('settings.layoutLabel')} hint={t('settings.workspaceDescription')}>
          <Button onClick={() => setConfirming(true)}>{t('settings.reset')}</Button>
        </SettingsRow>
      </SettingsCard>
      <ShortcutsCard />
      <ConfirmDialog
        open={confirming}
        title={t('settings.resetTitle')}
        description={t('settings.workspaceResetHint')}
        confirmLabel={t('settings.reset')}
        tone="warning"
        onConfirm={() => {
          setConfirming(false);
          workspace.reset();
          toast.success(t('settings.resetDone'));
        }}
        onCancel={() => setConfirming(false)}
      />
    </>
  );
};
