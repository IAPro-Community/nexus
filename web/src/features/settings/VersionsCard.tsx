import React from 'react';
import { ArrowUpCircle, RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert } from '../../design-system';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';
import { MaestroInstallAction } from './MaestroInstallAction';
import { MaestroUpdateNotice } from './MaestroUpdateNotice';
import type { SystemUpdates, useSystemUpdates } from './useSystemUpdates';

/** Nexus is downloaded; Maestro is updated in place. The two never share a button. */
export const VersionsCard: React.FC<{ updates: ReturnType<typeof useSystemUpdates> }> = ({
  updates,
}) => {
  const { t } = useTranslation();
  const { info, checking, updating, result, error } = updates;
  const busy = checking || updating;

  const nexusState = () => {
    if (!info) return checking ? t('settings.versions.checking') : t('settings.versions.unknown');
    switch (info.nexus_update_status) {
      case 'up_to_date':
        return t('settings.versions.current');
      case 'channel_not_published':
        return t('settings.versions.unpublished', { channel: info.channel || 'stable' });
      case 'update_available':
        return info.nexus_latest_version && info.nexus_latest_version !== info.nexus_version
          ? t('settings.versions.available', { version: info.nexus_latest_version })
          : t('settings.versions.newBuild', { build: (info.nexus_latest_sha || '').slice(0, 8) });
      default:
        return t('settings.versions.unknown');
    }
  };
  const maestroHint = (current: SystemUpdates) => {
    if (!current.maestro_available) {
      const found =
        current.maestro_version_status === 'incompatible'
          ? t('settings.versions.maestroOutdated', { version: current.maestro_minimum_version })
          : t('settings.versions.maestroMissing');
      return current.maestro_installable
        ? found
        : `${found}. ${t('settings.versions.maestroNeedsNpm')}`;
    }
    if (current.maestro_version_status === 'missing') return t('settings.maestroVersionUnknown');
    return current.update_available && current.maestro_latest_version
      ? t('settings.versions.available', { version: current.maestro_latest_version })
      : undefined;
  };
  const hasRelease =
    info?.nexus_update_available || info?.nexus_update_status === 'channel_not_published';

  return (
    <SettingsCard title={t('settings.versions.title')} busy={busy}>
      <SettingsRow
        label={info?.nexus_version ? `Nexus ${info.nexus_version}` : 'Nexus'}
        hint={
          <>
            {nexusState()}
            {info?.nexus_update_available && info.nexus_update_instruction
              ? ` · ${info.nexus_update_instruction}`
              : ''}
          </>
        }
      >
        {hasRelease ? (
          <Button
            tone={info?.nexus_update_available ? 'brand' : 'default'}
            onClick={() => void updates.openRelease()}
            disabled={busy}
          >
            <ArrowUpCircle size={14} aria-hidden="true" />
            {!info?.nexus_update_available
              ? t('settings.viewReleasesOnGitHub')
              : info.nexus_installer_url
                ? t('settings.versions.download')
                : t('settings.versions.viewRelease')}
          </Button>
        ) : null}
      </SettingsRow>
      {info ? (
        <div data-tour="maestro-version">
          <SettingsRow
            label={
              info.maestro_version_status === 'missing' || info.maestro_version === 'unknown'
                ? 'Maestro'
                : `Maestro ${info.maestro_version}`
            }
            hint={maestroHint(info)}
          >
            <MaestroInstallAction
              info={info}
              busy={busy}
              updating={updating}
              onRun={() => void updates.updateMaestro()}
            />
          </SettingsRow>
        </div>
      ) : null}
      <SettingsRow
        label={t('settings.versions.lookup')}
        hint={
          info
            ? t('settings.versions.install', {
                channel: info.channel || 'stable',
                method:
                  info.installation_method?.toLowerCase() || t('settings.versions.unknownMethod'),
              })
            : undefined
        }
      >
        <Button onClick={() => void updates.check(true)} disabled={busy}>
          <RefreshCw size={14} aria-hidden="true" className={checking ? 'nx-spin' : undefined} />
          {checking ? t('settings.checkingUpdates') : t('settings.checkUpdatesNow')}
        </Button>
      </SettingsRow>
      {error || info?.nexus_update_error ? (
        <div>
          <InlineAlert tone={error ? 'danger' : 'warning'} title={t('settings.updateUnknown')}>
            {error || info?.nexus_update_error}
          </InlineAlert>
        </div>
      ) : null}
      {result ? (
        <div>
          <MaestroUpdateNotice result={result} />
        </div>
      ) : null}
    </SettingsCard>
  );
};
