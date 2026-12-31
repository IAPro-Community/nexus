import React from 'react';
import { useTranslation } from 'react-i18next';
import { InlineAlert } from '../../design-system';
import type { MaestroUpdateResult } from './useSystemUpdates';

const REASONS = [
  'npm_missing',
  'registry_unavailable',
  'no_compatible_version',
  'install_failed',
  'not_detected',
];

/** What happened to Maestro: a failure is never shown as "nothing to update". */
export const MaestroUpdateNotice: React.FC<{ result: MaestroUpdateResult }> = ({ result }) => {
  const { t } = useTranslation();
  if (result.maestro_error) {
    const reason = REASONS.includes(result.maestro_error) ? result.maestro_error : 'install_failed';
    return (
      <InlineAlert tone="danger" title={t('maestroControl.updateMaestroFailed')}>
        {t(`maestroControl.failure.${reason}`)}
        {result.maestro_error_detail ? (
          <details>
            <summary>{t('maestroControl.failure.details')}</summary>
            <code>{result.maestro_error_detail}</code>
          </details>
        ) : null}
      </InlineAlert>
    );
  }
  return (
    <InlineAlert tone={result.maestro_updated ? 'success' : 'info'}>
      {t(
        result.maestro_updated
          ? 'maestroControl.updateMaestroDone'
          : 'maestroControl.updateMaestroSame',
        { version: result.maestro_version },
      )}{' '}
      {t('maestroControl.nexusBinaryNote', { version: result.nexus_version })}
    </InlineAlert>
  );
};
