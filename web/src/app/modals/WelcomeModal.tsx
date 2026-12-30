import React, { useState, useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { Compass, CheckCircle2, ArrowRight, Copy } from 'lucide-react';
import { Dialog, Button, Switch } from '../../design-system';
import { OnboardingGuide, type OnboardingGuideProps } from './OnboardingGuide';
import { appV3 } from '../../platform/wailsV3';
import { isLoopbackHostname } from '../../lib/networkHost';
import { useProviderReadiness } from '../../shared/useProviderReadiness';
import styles from './WelcomeModal.module.scss';

export const WelcomeModal: React.FC<
  Pick<
    OnboardingGuideProps,
    | 'project'
    | 'initialStep'
    | 'onContinueLocal'
    | 'onChooseFolder'
    | 'onInstall'
    | 'onSignIn'
    | 'onOpenAI'
    | 'onOpenAccounts'
  > & {
    open: boolean;
    onClose: () => void;
    onStartTour?: () => void;
  }
> = ({ open, onClose, onStartTour, ...guide }) => {
  const { t } = useTranslation();
  const { providers, readiness, refresh } = useProviderReadiness(open);
  const [localWebAddress, setLocalWebAddress] = useState<string | null>(null);
  const [localAddressCopied, setLocalAddressCopied] = useState(false);
  const [localAddressCopyError, setLocalAddressCopyError] = useState(false);
  const [desktopAutoStart, setDesktopAutoStart] = useState(false);
  const [desktopAutoStartSupported, setDesktopAutoStartSupported] = useState(false);
  const [desktopAutoStartPending, setDesktopAutoStartPending] = useState(false);
  const [desktopAutoStartError, setDesktopAutoStartError] = useState(false);
  const localAddressLabel = localWebAddress?.replace(/^https?:\/\//, '') ?? '';

  useEffect(() => {
    if (!open) return;
    let mounted = true;
    const setAddress = (rawURL: string) => {
      try {
        const url = new URL(rawURL);
        if (!isLoopbackHostname(url.hostname)) return;
        url.hostname = 'nexus.localhost';
        url.pathname = '/';
        url.search = '';
        url.hash = '';
        if (mounted) {
          setLocalWebAddress(url.origin);
          setLocalAddressCopied(false);
          setLocalAddressCopyError(false);
        }
      } catch {
        // A remote or malformed origin must not be presented as a local URL.
      }
    };

    if (typeof window !== 'undefined' && isLoopbackHostname(window.location.hostname)) {
      setAddress(window.location.origin);
    } else {
      setLocalWebAddress(null);
    }

    void (async () => {
      try {
        const bootstrap = await appV3.getBootstrapInfo();
        if (bootstrap?.serverUrl) setAddress(bootstrap.serverUrl);
      } catch {
        // Ordinary browser sessions do not expose the native Wails bridge.
      }
      try {
        const capabilities = await appV3.getCapabilities();
        if (!capabilities.autoStart) return;
        const enabled = await appV3.getDesktopAutoStartEnabled();
        if (mounted) {
          setDesktopAutoStart(enabled);
          setDesktopAutoStartSupported(true);
        }
      } catch {
        // Native setup controls stay hidden if the platform bridge is unavailable.
      }
    })();

    return () => {
      mounted = false;
    };
  }, [open]);

  const toggleDesktopAutoStart = async (enabled: boolean) => {
    if (desktopAutoStartPending) return;
    setDesktopAutoStartPending(true);
    setDesktopAutoStartError(false);
    try {
      await appV3.setDesktopAutoStartEnabled(enabled);
      setDesktopAutoStart(enabled);
    } catch {
      setDesktopAutoStartError(true);
    } finally {
      setDesktopAutoStartPending(false);
    }
  };

  const copyLocalAddress = async () => {
    if (!localWebAddress) return;
    setLocalAddressCopyError(false);
    try {
      await navigator.clipboard.writeText(localWebAddress);
      setLocalAddressCopied(true);
    } catch {
      setLocalAddressCopyError(true);
    }
  };

  return (
    <Dialog open={open} onClose={onClose} title={t('welcome.title')}>
      <div className="nx-welcome-modal">
        <p className="nx-welcome-subtitle">{t('welcome.subtitle')}</p>

        <OnboardingGuide
          providers={providers}
          readiness={readiness}
          onRetry={refresh}
          onClose={onClose}
          {...guide}
        />

        {(localWebAddress || desktopAutoStartSupported) && (
          <details className={styles.browserDetails}>
            <summary>{t('welcome.browserDetails')}</summary>
            <section
              className={styles.localSetup}
              data-tour="welcome-local-setup"
              aria-label={t('welcome.localSetupTitle')}
            >
              {localWebAddress && (
                <div className={styles.localAddressCard} data-tour="welcome-local-address">
                  <strong>{t('welcome.localAddressTitle')}</strong>
                  <div className={styles.localAddressRow}>
                    <a className={styles.localAddressLink} href={localWebAddress}>
                      {localAddressLabel}
                    </a>
                    <Button className={styles.copyButton} onClick={() => void copyLocalAddress()}>
                      {localAddressCopied ? (
                        <CheckCircle2 aria-hidden="true" size={14} />
                      ) : (
                        <Copy aria-hidden="true" size={14} />
                      )}
                      {t(
                        localAddressCopied
                          ? 'welcome.localAddressCopied'
                          : 'welcome.localAddressCopy',
                      )}
                    </Button>
                  </div>
                  <p>{t('welcome.localAddressDescription')}</p>
                  {localAddressCopyError && (
                    <p className={styles.setupError} role="alert">
                      {t('welcome.localAddressCopyError')}
                    </p>
                  )}
                  {localAddressCopied && (
                    <span className={styles.srOnly} role="status" aria-live="polite">
                      {t('welcome.localAddressCopied')}
                    </span>
                  )}
                </div>
              )}
              {desktopAutoStartSupported && (
                <div className={styles.autoStartCard} data-tour="welcome-desktop-autostart">
                  <Switch
                    checked={desktopAutoStart}
                    onChange={(enabled) => void toggleDesktopAutoStart(enabled)}
                    label={t('welcome.autoStartLabel')}
                    description={t('welcome.autoStartDescription')}
                    disabled={desktopAutoStartPending}
                  />
                  {desktopAutoStartError && (
                    <p className={styles.setupError} role="alert">
                      {t('welcome.autoStartError')}
                    </p>
                  )}
                </div>
              )}
            </section>
          </details>
        )}

        {/* Footer Actions */}
        <div className="nx-welcome-footer">
          {onStartTour && (
            <Button
              tone="default"
              onClick={() => {
                onClose();
                onStartTour();
              }}
            >
              <Compass size={14} />
              <span>{t('welcome.startTour')}</span>
              <ArrowRight size={13} />
            </Button>
          )}
          <Button onClick={onClose}>{t('welcome.close')}</Button>
        </div>
      </div>
    </Dialog>
  );
};
