import React, { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert, Input, Spinner, Switch } from '../../design-system';
import { downloadAuthenticatedCsv } from '../../lib/downloadAuthenticatedCsv';
import { nexus } from '../../nexus/api';
import { SettingsCard } from '../../shared/SettingsCard';
import type { CapacityPreferences } from '../../types';
import { FieldGroup } from './FieldGroup';
import { localTimeOfUTC } from './localTimeOfUTC';
import { NumberField } from './NumberField';
import styles from './SettingsForm.module.scss';

const FIELDS = [
  ['warning_threshold', 'settings.capacityWarning'],
  ['critical_threshold', 'settings.capacityCritical'],
  ['exhausted_threshold', 'settings.capacityExhausted'],
  ['recovery_threshold', 'settings.capacityRecovery'],
  ['reminder_interval_seconds', 'settings.capacityReminder'],
] as const;

type Field = (typeof FIELDS)[number][0];
const message = (reason: unknown) => (reason instanceof Error ? reason.message : String(reason));

export const CapacityMonitorSettings: React.FC = () => {
  const { t } = useTranslation();
  const [prefs, setPrefs] = useState<CapacityPreferences | null>(null);
  const [draft, setDraft] = useState<Partial<Record<Field, string>>>({});
  const [error, setError] = useState('');
  const [saved, setSaved] = useState(false);
  const [saving, setSaving] = useState(false);

  const load = useCallback(async () => {
    try {
      setError('');
      setPrefs(await nexus.getCapacityPreferences());
    } catch (reason) {
      setError(message(reason));
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const patch = (next: Partial<CapacityPreferences>) => {
    setPrefs((current) => (current ? { ...current, ...next } : current));
    setSaved(false);
  };

  const save = async () => {
    if (!prefs) return;
    const number = (field: Field) => {
      const value = Number.parseFloat(draft[field] ?? '');
      return Number.isFinite(value) ? value : prefs[field];
    };
    const [warning, critical, exhausted, recovery] = FIELDS.map(([field]) => number(field));
    if (!(warning > critical && critical > exhausted && recovery > critical)) {
      setError(t('settings.capacityInvalidThresholds'));
      return;
    }
    setSaving(true);
    setError('');
    try {
      const next = await nexus.putCapacityPreferences({
        ...prefs,
        warning_threshold: warning,
        critical_threshold: critical,
        exhausted_threshold: exhausted,
        recovery_threshold: recovery,
        reminder_interval_seconds: Math.max(0, Math.trunc(number('reminder_interval_seconds'))),
      });
      setPrefs(next);
      setDraft({});
      setSaved(true);
    } catch (reason) {
      setError(message(reason));
    } finally {
      setSaving(false);
    }
  };

  const localHint = () => {
    const from = localTimeOfUTC(prefs?.quiet_hours_start_utc || '');
    const to = localTimeOfUTC(prefs?.quiet_hours_end_utc || '');
    return from && to ? t('settings.capacityQuietLocal', { from, to }) : undefined;
  };

  return (
    <SettingsCard
      title={t('settings.capacity')}
      hint={t('settings.capacityDescription')}
      busy={saving}
    >
      {error ? (
        <div>
          <InlineAlert tone="danger" title={t('settings.capacityError')}>
            {error}
          </InlineAlert>
        </div>
      ) : null}
      {!prefs ? (
        <div>
          {error ? (
            <Button onClick={() => void load()}>{t('settings.tryAgain')}</Button>
          ) : (
            <Spinner />
          )}
        </div>
      ) : (
        <>
          <Switch
            checked={prefs.enabled}
            onChange={(enabled) => patch({ enabled })}
            label={t('settings.capacityEnabled')}
            description={t('settings.capacityEnabledDescription')}
          />
          <Switch
            checked={prefs.background_enabled}
            onChange={(background_enabled) => patch({ background_enabled })}
            label={t('settings.capacityBackground')}
            description={t('settings.capacityBackgroundDescription')}
          />
          <FieldGroup title={t('settings.capacityThresholds')}>
            {FIELDS.map(([field, label]) => (
              <NumberField
                key={field}
                label={t(label)}
                whole={field === 'reminder_interval_seconds'}
                value={draft[field] ?? String(prefs[field])}
                onChange={(value) => {
                  setDraft((current) => ({ ...current, [field]: value }));
                  setSaved(false);
                }}
              />
            ))}
          </FieldGroup>
          <Switch
            checked={prefs.quiet_hours_enabled}
            onChange={(quiet_hours_enabled) => patch({ quiet_hours_enabled })}
            label={t('settings.capacityQuietHours')}
            description={t('settings.capacityQuietHint')}
          />
          {prefs.quiet_hours_enabled ? (
            <>
              <FieldGroup title={t('settings.capacityQuietPeriod')} hint={localHint()}>
                <label>
                  <span>{t('settings.capacityQuietStart')}</span>
                  <Input
                    type="time"
                    value={prefs.quiet_hours_start_utc}
                    onChange={(quiet_hours_start_utc) => patch({ quiet_hours_start_utc })}
                  />
                </label>
                <label>
                  <span>{t('settings.capacityQuietEnd')}</span>
                  <Input
                    type="time"
                    value={prefs.quiet_hours_end_utc}
                    onChange={(quiet_hours_end_utc) => patch({ quiet_hours_end_utc })}
                  />
                </label>
              </FieldGroup>
              <Switch
                checked={prefs.exhausted_bypass_quiet_hours}
                onChange={(exhausted_bypass_quiet_hours) => patch({ exhausted_bypass_quiet_hours })}
                label={t('settings.capacityExhaustedBypass')}
              />
            </>
          ) : null}
          <div className={styles.actions}>
            <Button
              tone="ghost"
              onClick={() =>
                void downloadAuthenticatedCsv(
                  '/api/v1/capacity/pace.csv',
                  'nexus-capacity-pace.csv',
                ).catch((reason) => setError(message(reason)))
              }
            >
              {t('settings.capacityExportPace')}
            </Button>
            <span role="status">{saved ? t('settings.capacitySaved') : ''}</span>
            <Button tone="brand" onClick={() => void save()} disabled={saving}>
              {saving ? t('settings.capacitySaving') : t('settings.capacitySave')}
            </Button>
          </div>
        </>
      )}
    </SettingsCard>
  );
};
