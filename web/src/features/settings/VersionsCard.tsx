import React from 'react';
import { ArrowUpCircle, RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert } from '../../design-system';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';
import type { useSystemUpdates } from './useSystemUpdates';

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
  const maestroMissing = !info?.maestro_available || info.maestro_version_status === 'missing';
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
        <SettingsRow
          label={maestroMissing ? 'Maestro' : `Maestro ${info.maestro_version}`}
          hint={
            maestroMissing
              ? info.maestro_available
                ? t('settings.maestroVersionUnknown')
                : t('settings.versions.maestroMissing')
              : info.update_available && info.maestro_latest_version
                ? t('settings.versions.available', { version: info.maestro_latest_version })
                : undefined
          }
        >
          {info.maestro_available ? (
            <Button onClick={() => void updates.updateMaestro()} disabled={busy}>
              {updating ? t('settings.updating') : t('settings.versions.updateMaestro')}
            </Button>
          ) : null}
        </SettingsRow>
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
          <InlineAlert tone={result.maestro_updated ? 'success' : 'info'}>
            {t(
              result.maestro_updated
                ? 'maestroControl.updateMaestroDone'
                : 'maestroControl.updateMaestroSame',
              { version: result.maestro_version },
            )}{' '}
            {t('maestroControl.nexusBinaryNote', { version: result.nexus_version })}
          </InlineAlert>
        </div>
      ) : null}
    </SettingsCard>
  );
};
