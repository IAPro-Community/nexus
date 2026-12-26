import React from 'react';
import { CheckCircle2, RefreshCw, TriangleAlert, XCircle } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, InlineAlert } from '../../design-system';
import type { SystemDoctorCheck, SystemDoctorReport } from '../../nexus/api';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';
import { asArray } from '../../lib/safeArray';
import styles from './SystemDiagnosticsCard.module.scss';

type Props = {
  report: SystemDoctorReport | null;
  loading: boolean;
  error: string;
  /** Version, commit and date of the running server, already formatted. */
  build: string;
  onRefresh: () => void;
};

const statusTone = (status: string): 'success' | 'warning' | 'danger' | 'default' => {
  if (status === 'PASS') return 'success';
  if (status === 'WARN') return 'warning';
  if (status === 'FAIL') return 'danger';
  return 'default';
};

const STATUS_KEYS = {
  PASS: 'settings.checkPass',
  WARN: 'settings.checkWarn',
  FAIL: 'settings.checkFail',
  SKIPPED: 'settings.checkSkipped',
} as const;

const urgency = (status: string) => (status === 'FAIL' ? 0 : status === 'PASS' ? 2 : 1);

const StatusIcon: React.FC<{ status: string }> = ({ status }) => {
  if (status === 'PASS') return <CheckCircle2 size={14} aria-hidden="true" />;
  if (status === 'FAIL') return <XCircle size={14} aria-hidden="true" />;
  return <TriangleAlert size={14} aria-hidden="true" />;
};

export const SystemDiagnosticsCard: React.FC<Props> = ({
  report,
  loading,
  error,
  build,
  onRefresh,
}) => {
  const { t } = useTranslation();
  // What needs action comes first; the server order is kept inside each group.
  const checks = [...asArray<SystemDoctorCheck>(report?.checks)].sort(
    (a, b) => urgency(a.status) - urgency(b.status),
  );

  return (
    <SettingsCard
      title={t('settings.diagnostics')}
      hint={t('settings.diagnosticsDescription')}
      busy={loading}
    >
      <SettingsRow
        label={
          report
            ? t('settings.diagnosticsPlatform', { os: report.os, arch: report.arch })
            : t('settings.diagnosticsPlatformLabel')
        }
        hint={build || (report ? undefined : t('settings.diagnosticsUnavailable'))}
      >
        <Button onClick={onRefresh} disabled={loading}>
          <RefreshCw size={14} className={loading ? 'nx-spin' : undefined} aria-hidden="true" />
          {loading ? t('settings.diagnosticsChecking') : t('settings.diagnosticsRefresh')}
        </Button>
      </SettingsRow>
      {error ? (
        <div>
          <InlineAlert tone="danger" title={t('settings.diagnosticsError')}>
            {error}
          </InlineAlert>
        </div>
      ) : null}
      {report ? (
        <ul className={styles.checks} aria-label={t('settings.diagnosticsChecks')}>
          {checks.map((check) => (
            <li key={check.id}>
              <Badge tone={statusTone(check.status)}>
                <StatusIcon status={check.status} />{' '}
                {check.status in STATUS_KEYS
                  ? t(STATUS_KEYS[check.status as keyof typeof STATUS_KEYS])
                  : check.status}
              </Badge>
              <div>
                <p>{check.summary}</p>
                {check.remediation && check.status !== 'PASS' ? (
                  <p>
                    {t('settings.diagnosticsRemediation')}: {check.remediation}
                  </p>
                ) : null}
                <code>{check.id}</code>
              </div>
            </li>
          ))}
        </ul>
      ) : null}
    </SettingsCard>
  );
};
