import React, { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { ArrowLeft, ArrowRight, CheckCircle2, Download, Compass } from 'lucide-react';
import { Badge, Button, Switch } from '../../design-system';
import { nexus, type AccountPreferences } from '../../nexus/api';
import {
  OFFICIAL_PROVIDER_INSTALL_GUIDES,
  type FirstRunReadiness,
} from '../../features/projects/firstRunReadiness';
import { summarizeHostSessionImports } from '../../lib/hostSessionImport';
import { asArray } from '../../lib/safeArray';
import type { ProviderInfo } from '../../types';
import {
  ONBOARDING_STEPS,
  nextStep,
  previousStep,
  readOnboardingMode,
  stepIndex,
  writeOnboardingMode,
  type OnboardingMode,
  type OnboardingStep,
} from './onboardingGuideModel';
import styles from './OnboardingGuide.module.scss';

export type OnboardingGuideProps = {
  providers: ProviderInfo[];
  readiness: FirstRunReadiness;
  onOpenAccounts: () => void;
  onStartTour: () => void;
  onClose: () => void;
  /** Lets tests and deep links start on a specific step. */
  initialStep?: OnboardingStep;
};

const MODES: readonly OnboardingMode[] = ['terminal', 'projects'];

/**
 * Opt-in guided start: providers, accounts, how you will use Nexus, automatic
 * account switching and the next action. It never launches agents, confirms
 * costs or changes a plan; every action is an explicit button.
 */
export const OnboardingGuide: React.FC<OnboardingGuideProps> = ({
  providers,
  readiness,
  onOpenAccounts,
  onStartTour,
  onClose,
  initialStep = 'providers',
}) => {
  const { t } = useTranslation();
  const [step, setStep] = useState<OnboardingStep>(initialStep);
  const [mode, setMode] = useState<OnboardingMode | null>(() => readOnboardingMode());
  const [importing, setImporting] = useState(false);
  const [prefs, setPrefs] = useState<AccountPreferences | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (step !== 'balancing' || prefs) return;
    let cancelled = false;
    nexus
      .getAccountPreferences()
      .then((next) => {
        if (!cancelled) setPrefs(next);
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [step, prefs]);

  const importSessions = useCallback(async () => {
    setImporting(true);
    try {
      const { results } = await nexus.importHostSessions();
      const summary = summarizeHostSessionImports(asArray(results));
      toast.success(t('usage.importHostSessionsResult', summary));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setImporting(false);
    }
  }, [t]);

  const toggleFallback = useCallback(
    async (next: boolean) => {
      if (saving) return;
      setSaving(true);
      try {
        setPrefs(await nexus.setAccountPreferences({ automatic_fallback: next }));
      } catch (err) {
        toast.error(err instanceof Error ? err.message : String(err));
      } finally {
        setSaving(false);
      }
    },
    [saving],
  );

  const chooseMode = (next: OnboardingMode) => {
    setMode(next);
    writeOnboardingMode(next);
  };

  const installed = providers.filter((provider) => provider.installed);

  return (
    <div className={styles.guide} data-tour="onboarding-guide" data-feature-tour-scope="onboarding">
      <ol className={styles.progress} aria-label={t('onboarding.progressLabel')}>
        {ONBOARDING_STEPS.map((id, index) => (
          <li
            key={id}
            className={styles.progressItem}
            data-state={
              index < stepIndex(step) ? 'done' : index === stepIndex(step) ? 'current' : 'todo'
            }
            aria-current={id === step ? 'step' : undefined}
          >
            <span className={styles.progressIcon} aria-hidden="true">
              {index < stepIndex(step) ? (
                <CheckCircle2 size={14} />
              ) : (
                <span className={styles.progressNumber}>{index + 1}</span>
              )}
            </span>
            <span>{t(`onboarding.steps.${id}`)}</span>
          </li>
        ))}
      </ol>

      <div className={styles.body} role="region" aria-live="polite">
        <span className={styles.kicker}>
          {t('onboarding.stepOf', { n: stepIndex(step) + 1, total: ONBOARDING_STEPS.length })}
        </span>
        <h4 className={styles.heading}>{t(`onboarding.${step}.title`)}</h4>
        <p className={styles.text}>{t(`onboarding.${step}.body`)}</p>

        {step === 'providers' && (
          <>
            {installed.length > 0 ? (
              <ul className={styles.providerList}>
                {installed.map((provider) => (
                  <li key={provider.id} className={styles.providerRow}>
                    <span>{provider.display_name || provider.id}</span>
                    <Badge
                      tone={
                        provider.registration_state === 'REGISTERED_AUTHENTICATED'
                          ? 'success'
                          : 'warning'
                      }
                    >
                      {provider.registration_state === 'REGISTERED_AUTHENTICATED'
                        ? t('onboarding.providers.signedIn')
                        : t('onboarding.providers.needsLogin')}
                    </Badge>
                  </li>
                ))}
              </ul>
            ) : readiness.status === 'checking' ? (
              <p className={styles.muted}>{t('onboarding.providers.checking')}</p>
            ) : (
              <div className={styles.installBox}>
                <p className={styles.text}>{t('onboarding.providers.none')}</p>
                <div className={styles.links}>
                  {OFFICIAL_PROVIDER_INSTALL_GUIDES.map((guide) => (
                    <a
                      key={guide.label}
                      href={guide.href}
                      target="_blank"
                      rel="noopener noreferrer"
                    >
                      {guide.label}
                    </a>
                  ))}
                </div>
              </div>
            )}
          </>
        )}

        {step === 'accounts' && (
          <div className={styles.actions}>
            <p className={styles.status} role="status">
              {t(readiness.titleKey, readiness.titleParams)}
            </p>
            <Button
              size="sm"
              tone="brand"
              disabled={importing || !readiness.canImportSessions}
              onClick={() => void importSessions()}
            >
              <Download size={13} />
              {t('onboarding.accounts.import')}
            </Button>
            <Button
              size="sm"
              onClick={() => {
                onClose();
                onOpenAccounts();
              }}
            >
              {t('onboarding.accounts.manage')}
              <ArrowRight size={13} />
            </Button>
          </div>
        )}

        {step === 'mode' && (
          <div className={styles.choices} role="radiogroup" aria-label={t('onboarding.mode.title')}>
            {MODES.map((option) => (
              <button
                key={option}
                type="button"
                role="radio"
                aria-checked={mode === option}
                className={styles.choice}
                data-selected={mode === option ? 'true' : 'false'}
                onClick={() => chooseMode(option)}
              >
                <strong>{t(`onboarding.mode.${option}.title`)}</strong>
                <span>{t(`onboarding.mode.${option}.body`)}</span>
                <code className={styles.choiceHint}>
                  {option === 'terminal' ? 'nexus codex' : 'nexus'}
                </code>
              </button>
            ))}
          </div>
        )}

        {step === 'balancing' &&
          (prefs ? (
            <Switch
              checked={prefs.automatic_fallback}
              onChange={(next) => void toggleFallback(next)}
              label={t('usage.balancing.fallbackLabel')}
              description={t('usage.balancing.fallbackDescription')}
            />
          ) : (
            <p className={styles.muted}>{t('onboarding.balancing.unavailable')}</p>
          ))}

        {step === 'done' && (
          <>
            <ul className={styles.commands}>
              {['codex', 'accounts', 'explain', 'setup'].map((key) => (
                <li key={key}>
                  <code>{t(`onboarding.done.commands.${key}.cmd`)}</code>
                  <span>{t(`onboarding.done.commands.${key}.desc`)}</span>
                </li>
              ))}
            </ul>
            <div className={styles.actions}>
              {mode === 'terminal' ? (
                <Button
                  tone="brand"
                  onClick={() => {
                    onClose();
                    onOpenAccounts();
                  }}
                >
                  {t('onboarding.done.openAccounts')}
                  <ArrowRight size={13} />
                </Button>
              ) : (
                <Button
                  tone="brand"
                  onClick={() => {
                    onClose();
                    onStartTour();
                  }}
                >
                  <Compass size={14} />
                  {t('onboarding.done.startTour')}
                </Button>
              )}
              <Button onClick={onClose}>{t('onboarding.done.close')}</Button>
            </div>
          </>
        )}
      </div>

      <div className={styles.nav}>
        <Button
          size="sm"
          tone="ghost"
          disabled={step === 'providers'}
          onClick={() => setStep(previousStep(step))}
        >
          <ArrowLeft size={13} />
          {t('onboarding.back')}
        </Button>
        {step !== 'done' && (
          <Button size="sm" tone="brand" onClick={() => setStep(nextStep(step))}>
            {t('onboarding.next')}
            <ArrowRight size={13} />
          </Button>
        )}
      </div>
    </div>
  );
};
