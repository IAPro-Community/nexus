import React, { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { formatLocaleDateTime } from '../../lib/localeDate';
import { nexus, type SystemDoctorReport } from '../../nexus/api';
import type { NexusSystemInfo } from '../../typeDefs/missions';
import { OptionalFeaturesPanel } from './OptionalFeaturesPanel';
import { SystemDiagnosticsCard } from './SystemDiagnosticsCard';

/** A build that was not stamped reports "unknown"; that is never shown as data. */
const known = (value?: string) => (value && value !== 'unknown' ? value : '');

export const DiagnosticsSettings: React.FC = () => {
  const { t, i18n } = useTranslation();
  const [info, setInfo] = useState<NexusSystemInfo | null>(null);
  const [report, setReport] = useState<SystemDoctorReport | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const check = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      setReport(await nexus.getSystemDoctor());
    } catch (reason) {
      setReport(null);
      setError(reason instanceof Error ? reason.message : String(reason));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    let active = true;
    void check();
    nexus.getSystemInfo().then(
      (next) => active && setInfo(next),
      () => undefined,
    );
    return () => {
      active = false;
    };
  }, [check]);

  const version = known(info?.serverVersion);
  const date = known(info?.build?.build_date);
  const build = [
    version && `Nexus ${version}`,
    known(info?.build?.commit),
    date && `${t('settings.buildInfo')} ${formatLocaleDateTime(date, i18n.language)}`,
  ].filter(Boolean);

  return (
    <>
      <div data-tour="settings-build-info">
        <SystemDiagnosticsCard
          report={report}
          loading={loading}
          error={error}
          build={build.join(' · ')}
          onRefresh={() => void check()}
        />
      </div>
      <OptionalFeaturesPanel />
    </>
  );
};
