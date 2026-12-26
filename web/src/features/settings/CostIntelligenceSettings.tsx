import React, { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert, Spinner, Switch } from '../../design-system';
import { nexus } from '../../nexus/api';
import type { CostPreferences } from '../../types';
import { downloadAuthenticatedCsv } from '../../lib/downloadAuthenticatedCsv';
import { SettingsCard } from '../../shared/SettingsCard';
import { FieldGroup } from './FieldGroup';
import { NumberField } from './NumberField';
import styles from './SettingsForm.module.scss';

const numberValue = (raw: string, fallback: number): number => {
  const value = Number.parseFloat(raw);
  return Number.isFinite(value) ? value : fallback;
};

const dollarsToMicroUSD = (raw: string, fallbackMicroUSD: number): number => {
  const fallbackUSD = fallbackMicroUSD / 1_000_000;
  return Math.max(0, Math.round(numberValue(raw, fallbackUSD) * 1_000_000));
};

const microUSDToDollars = (value: number): string => {
  if (!value) return '0';
  return String(value / 1_000_000);
};

export const CostIntelligenceSettings: React.FC = () => {
  const { t } = useTranslation();
  const [prefs, setPrefs] = useState<CostPreferences | null>(null);
  const [draft, setDraft] = useState({
    windowDays: '',
    softUSD: '',
    hardUSD: '',
    emergencyUSD: '',
    anomalyMultiplier: '',
    anomalyMinimumSamples: '',
    anomalyMinUSD: '',
  });
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);
  const [error, setError] = useState('');

  const applyPreferences = useCallback((next: CostPreferences) => {
    setPrefs(next);
    setDraft({
      windowDays: String(next.window_days),
      softUSD: microUSDToDollars(next.soft_limit_microusd),
      hardUSD: microUSDToDollars(next.hard_limit_microusd),
      emergencyUSD: microUSDToDollars(next.emergency_limit_microusd),
      anomalyMultiplier: String(next.anomaly_multiplier),
      anomalyMinimumSamples: String(next.anomaly_minimum_samples),
      anomalyMinUSD: microUSDToDollars(next.anomaly_min_cost_microusd),
    });
  }, []);

  const refresh = useCallback(async () => {
    try {
      setError('');
      applyPreferences(await nexus.getCostPreferences());
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }, [applyPreferences]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const patch = (next: Partial<CostPreferences>) => {
    setPrefs((current) => (current ? { ...current, ...next } : current));
    setSaved(false);
  };

  const save = async () => {
    if (!prefs) return;

    const soft = dollarsToMicroUSD(draft.softUSD, prefs.soft_limit_microusd);
    const hard = dollarsToMicroUSD(draft.hardUSD, prefs.hard_limit_microusd);
    const emergency = dollarsToMicroUSD(draft.emergencyUSD, prefs.emergency_limit_microusd);
    const configured = [soft, hard, emergency].filter((value) => value > 0);
    if (configured.some((value, index) => index > 0 && value <= configured[index - 1])) {
      setError(t('settings.costInvalidBudgets'));
      return;
    }

    const windowDays = Math.trunc(numberValue(draft.windowDays, prefs.window_days));
    const multiplier = numberValue(draft.anomalyMultiplier, prefs.anomaly_multiplier);
    const minimumSamples = Math.trunc(
      numberValue(draft.anomalyMinimumSamples, prefs.anomaly_minimum_samples),
    );
    if (windowDays < 1 || windowDays > 365 || multiplier < 1 || minimumSamples < 3) {
      setError(t('settings.costInvalidPolicy'));
      return;
    }

    setSaving(true);
    setSaved(false);
    try {
      setError('');
      const next = await nexus.putCostPreferences({
        ...prefs,
        window_days: windowDays,
        soft_limit_microusd: soft,
        hard_limit_microusd: hard,
        emergency_limit_microusd: emergency,
        anomaly_multiplier: multiplier,
        anomaly_minimum_samples: minimumSamples,
        anomaly_min_cost_microusd: dollarsToMicroUSD(
          draft.anomalyMinUSD,
          prefs.anomaly_min_cost_microusd,
        ),
      });
      applyPreferences(next);
      setSaved(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setSaving(false);
    }
  };

  const field = (key: keyof typeof draft, label: string, whole = false) => (
    <NumberField
      label={label}
      whole={whole}
      value={draft[key]}
      onChange={(value) => {
        setDraft((current) => ({ ...current, [key]: value }));
        setSaved(false);
      }}
    />
  );

  return (
    <SettingsCard
      title={t('settings.costIntelligence')}
      hint={t('settings.costIntelligenceDescription')}
      busy={saving}
    >
      {error ? (
        <div>
          <InlineAlert tone="danger" title={t('settings.costUnavailable')}>
            {error}
          </InlineAlert>
        </div>
      ) : null}
      {!prefs ? (
        <div>
          {error ? (
            <Button onClick={() => void refresh()}>{t('settings.tryAgain')}</Button>
          ) : (
            <Spinner />
          )}
        </div>
      ) : (
        <>
          <Switch
            checked={prefs.enabled}
            onChange={(enabled) => patch({ enabled })}
            label={t('settings.costEnabled')}
            description={t('settings.costEnabledDescription')}
          />
          <FieldGroup title={t('settings.costBudgets')} hint={t('settings.costBudgetNote')}>
            {field('windowDays', t('settings.costWindowDays'), true)}
            {field('softUSD', t('settings.costSoftUSD'))}
            {field('hardUSD', t('settings.costHardUSD'))}
            {field('emergencyUSD', t('settings.costEmergencyUSD'))}
          </FieldGroup>
          <FieldGroup title={t('settings.costAnomalyPolicy')} hint={t('settings.costAnomalyNote')}>
            {field('anomalyMultiplier', t('settings.costAnomalyMultiplier'))}
            {field('anomalyMinimumSamples', t('settings.costAnomalySamples'), true)}
            {field('anomalyMinUSD', t('settings.costAnomalyMinUSD'))}
          </FieldGroup>
          <div className={styles.actions}>
            <Button
              tone="ghost"
              onClick={() =>
                void downloadAuthenticatedCsv(
                  '/api/v1/cost/observations.csv?days=30',
                  'nexus-cost-observations.csv',
                ).catch((err) => setError(err instanceof Error ? err.message : String(err)))
              }
            >
              {t('settings.costExport')}
            </Button>
            <span role="status">{saved ? t('settings.costSaved') : ''}</span>
            <Button tone="brand" onClick={() => void save()} disabled={saving}>
              {saving ? t('settings.costSaving') : t('settings.costSave')}
            </Button>
          </div>
        </>
      )}
    </SettingsCard>
  );
};
