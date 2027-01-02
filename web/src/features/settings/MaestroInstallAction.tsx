import React, { useState } from 'react';
import { ArrowUpCircle } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, ConfirmDialog } from '../../design-system';
import type { SystemUpdates } from './useSystemUpdates';

/**
 * Installs or updates Maestro. A first install asks before npm runs; without
 * npm there is nothing to offer, and the hint beside it says why.
 */
export const MaestroInstallAction: React.FC<{
  info: SystemUpdates;
  busy: boolean;
  updating: boolean;
  onRun: () => void;
}> = ({ info, busy, updating, onRun }) => {
  const { t } = useTranslation();
  const [asking, setAsking] = useState(false);
  const installed = info.maestro_available;
  if (!installed && !info.maestro_installable) return null;

  const outdated = info.maestro_version_status === 'incompatible';
  const label =
    installed || outdated
      ? t('settings.versions.updateMaestro')
      : t('settings.versions.installMaestro');
  const working =
    installed || outdated ? t('settings.updating') : t('settings.versions.installing');

  return (
    <>
      <Button
        tone={installed ? 'default' : 'brand'}
        onClick={() => (installed ? onRun() : setAsking(true))}
        disabled={busy}
      >
        <ArrowUpCircle size={14} aria-hidden="true" className={updating ? 'nx-spin' : undefined} />
        {updating ? working : label}
      </Button>
      <ConfirmDialog
        open={asking}
        tone="brand"
        title={t('settings.versions.installMaestroTitle')}
        description={t('settings.versions.installMaestroBody', {
          version: info.maestro_latest_version || info.maestro_minimum_version,
        })}
        confirmLabel={label}
        onConfirm={() => {
          setAsking(false);
          onRun();
        }}
        onCancel={() => setAsking(false)}
      />
    </>
  );
};
