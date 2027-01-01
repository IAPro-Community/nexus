import React from 'react';
import { useTranslation } from 'react-i18next';
import { InlineAlert } from '../../design-system';
import { MaestroInstallAction } from './MaestroInstallAction';
import { MaestroUpdateNotice } from './MaestroUpdateNotice';
import { useSystemUpdates } from './useSystemUpdates';

/** Appears only when Maestro is missing or has a newer version to install. */
export const MaestroVersionNotice: React.FC = () => {
  const { t } = useTranslation();
  const { info, checking, updating, result, error, updateMaestro } = useSystemUpdates();
  const missing = info ? !info.maestro_available : false;
  const outdated = info?.maestro_version_status === 'incompatible';
  const newer = info?.update_available ? info.maestro_latest_version : undefined;
  if (!result && !error && !missing && !outdated && !newer) return null;

  return (
    <>
      {info && (missing || outdated || newer) ? (
        <InlineAlert tone="warning" title="Maestro">
          <p>
            {outdated
              ? t('settings.versions.maestroOutdated', { version: info.maestro_minimum_version })
              : missing
                ? t('settings.versions.maestroMissing')
                : t('settings.versions.available', { version: newer })}
            {missing && !info.maestro_installable
              ? `. ${t('settings.versions.maestroNeedsNpm')}`
              : null}
          </p>
          <MaestroInstallAction
            info={info}
            busy={checking || updating}
            updating={updating}
            onRun={() => void updateMaestro()}
          />
        </InlineAlert>
      ) : null}
      {result ? <MaestroUpdateNotice result={result} /> : null}
      {error ? (
        <InlineAlert
          tone="danger"
          // Without a reading, nothing was even tried.
          title={t(info ? 'maestroControl.updateMaestroFailed' : 'settings.versions.unknown')}
        >
          {error}
        </InlineAlert>
      ) : null}
    </>
  );
};
