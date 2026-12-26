import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Switch } from '../../design-system';
import { nexus } from '../../nexus/api';
import type { LocalUsageStatus } from '../../types';
import { SettingsCard } from '../../shared/SettingsCard';
import { SettingsRow } from '../../shared/SettingsRow';

/** Controls the token counters read from the local CLI transcripts. */
export function LocalUsageSettings() {
  const { t, i18n } = useTranslation();
  const [status, setStatus] = useState<LocalUsageStatus>();
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState('');

  useEffect(() => {
    let active = true;
    nexus.getLocalUsage().then(
      (next) => active && setStatus(next),
      () => active && setMessage(t('settings.localUsageUnavailable')),
    );
    return () => {
      active = false;
    };
  }, [t]);

  const run = async (action: () => Promise<LocalUsageStatus>, done: string) => {
    setBusy(true);
    setMessage('');
    try {
      setStatus(await action());
      setMessage(done);
    } catch (reason) {
      setMessage(reason instanceof Error ? reason.message : String(reason));
    } finally {
      setBusy(false);
    }
  };
  const toggle = (enabled: boolean) => {
    if (busy) return;
    if (enabled && !status?.can_enable) {
      setMessage(t('settings.localUsageLocalOnly'));
      return;
    }
    void run(() => nexus.setLocalUsageEnabled(enabled), '');
  };
  const clear = () => {
    if (!window.confirm(t('settings.localUsageConfirmClear'))) return;
    void run(() => nexus.clearLocalUsage(), t('settings.localUsageCleared'));
  };
  const number = (value: number) =>
    new Intl.NumberFormat(i18n.language, { notation: 'compact', maximumFractionDigits: 1 }).format(
      value,
    );

  return (
    <SettingsCard title={t('settings.localUsage')} busy={busy}>
      {status ? (
        <>
          <Switch
            checked={status.enabled}
            onChange={toggle}
            label={t('settings.localUsageEnabled')}
            description={t('settings.localUsageDescription')}
          />
          <SettingsRow
            label={t('settings.localUsageStored')}
            hint={t('settings.localUsageSummary', {
              days: status.days,
              messages: number(status.messages),
              tokens: number(
                status.input_tokens + status.output_tokens + status.cache_write_tokens,
              ),
              cached: number(status.cache_read_tokens),
            })}
          >
            <Button onClick={clear} disabled={busy}>
              {t('settings.localUsageClear')}
            </Button>
          </SettingsRow>
        </>
      ) : null}
      <p role="status" aria-live="polite" hidden={!message}>
        {message}
      </p>
    </SettingsCard>
  );
}
