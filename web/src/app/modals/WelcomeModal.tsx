import React, { useState, useEffect, useId } from 'react';
import { useTranslation } from 'react-i18next';
import {
  Compass,
  Sparkles,
  Command,
  CheckCircle2,
  AlertCircle,
  ArrowRight,
  ShieldCheck,
  Copy,
} from 'lucide-react';
import { Dialog, Button, Badge, Switch } from '../../design-system';
import { OnboardingGuide } from './OnboardingGuide';
import { nexus } from '../../nexus/api';
import { appV3 } from '../../platform/wailsV3';
import { isLoopbackHostname } from '../../lib/networkHost';
import { useProviderReadiness } from '../../shared/useProviderReadiness';
import styles from './WelcomeModal.module.scss';

const tabs = [
  { id: 'overview', label: 'welcome.tabOverview', icon: Sparkles },
  { id: 'quickstart', label: 'welcome.tabQuickstart', icon: Compass },
  { id: 'shortcuts', label: 'welcome.tabShortcuts', icon: Command },
  { id: 'system', label: 'welcome.tabSystem', icon: ShieldCheck },
] as const;

export const WelcomeModal: React.FC<{
  open: boolean;
  onClose: () => void;
  onContinueLocal?: () => void;
  onStartTour?: () => void;
  onOpenAccounts: () => void;
}> = ({ open, onClose, onStartTour, onOpenAccounts, onContinueLocal }) => {
  const { t } = useTranslation();
  const baseId = useId();
  const [activeTab, setActiveTab] = useState<(typeof tabs)[number]['id']>('quickstart');
  const { providers, readiness, refresh } = useProviderReadiness(open);
  const navigate = (event: React.KeyboardEvent<HTMLButtonElement>, index: number) => {
    const destinations: Record<string, number> = {
      ArrowLeft: (index + tabs.length - 1) % tabs.length,
      ArrowRight: (index + 1) % tabs.length,
      Home: 0,
      End: tabs.length - 1,
    };
    const target = tabs[destinations[event.key]];
    if (!target) return;
    event.preventDefault();
    setActiveTab(target.id);
    document.getElementById(`${baseId}-tab-${target.id}`)?.focus();
  };
  // A build without a stamped version reports "unknown": show a neutral dash
  // instead of a broken-looking "vunknown" badge.
  const versionBadge = (version?: string) =>
    version && version !== 'unknown' ? `v${version}` : '—';

  const [sysInfo, setSysInfo] = useState<{
    nexus_version: string;
    maestro_version: string;
    maestro_available: boolean;
    update_available: boolean;
  } | null>(null);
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

  useEffect(() => {
    if (!open) return;
    let mounted = true;
    setSysInfo(null);
    void nexus
      .getSystemUpdates()
      .then((info) => {
        if (mounted) setSysInfo(info);
      })
      .catch(() => {
        // Keep the update status unknown. Provider detection is independent.
      });
    return () => {
      mounted = false;
    };
  }, [open]);

  return (
    <Dialog open={open} onClose={onClose} title={t('welcome.title')}>
      <div className="nx-welcome-modal">
        <p className="nx-welcome-subtitle">{t('welcome.subtitle')}</p>

        <div
          className={`nx-welcome-tabs ${styles.tabs}`}
          role="tablist"
          aria-label={t('welcome.title')}
        >
          {tabs.map(({ id, label, icon: Icon }, index) => (
            <button
              key={id}
              id={`${baseId}-tab-${id}`}
              type="button"
              role="tab"
              aria-selected={activeTab === id}
              aria-controls={`${baseId}-panel-${id}`}
              tabIndex={activeTab === id ? 0 : -1}
              className={`nx-welcome-tab ${activeTab === id ? 'nx-welcome-tab--active' : ''}`}
              onClick={() => setActiveTab(id)}
              onKeyDown={(event) => navigate(event, index)}
            >
              <Icon aria-hidden="true" size={14} />
              <span>{t(label)}</span>
            </button>
          ))}
        </div>

        <div className="nx-welcome-content">
          <div
            role="tabpanel"
            id={`${baseId}-panel-overview`}
            aria-labelledby={`${baseId}-tab-overview`}
            tabIndex={0}
            hidden={activeTab !== 'overview'}
            className={styles.panel}
          >
            <div className="nx-welcome-panel">
              <h3>{t('welcome.overviewTitle')}</h3>
              <p>{t('welcome.overviewP1')}</p>
              <p>{t('welcome.overviewP2')}</p>
              <div className="nx-welcome-alert">
                <ShieldCheck size={16} />
                <span>{t('welcome.honestyModel')}</span>
              </div>
            </div>
          </div>

          <div
            role="tabpanel"
            id={`${baseId}-panel-quickstart`}
            aria-labelledby={`${baseId}-tab-quickstart`}
            tabIndex={0}
            hidden={activeTab !== 'quickstart'}
            className={styles.panel}
          >
            <div className="nx-welcome-panel">
              {(localWebAddress || desktopAutoStartSupported) && (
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
                        <Button
                          className={styles.copyButton}
                          onClick={() => void copyLocalAddress()}
                        >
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
              )}
              <OnboardingGuide
                providers={providers}
                readiness={readiness}
                onRetry={refresh}
                onOpenAccounts={onOpenAccounts}
                onStartTour={onStartTour}
                onClose={onClose}
                onContinueLocal={onContinueLocal}
              />
            </div>
          </div>

          <div
            role="tabpanel"
            id={`${baseId}-panel-shortcuts`}
            aria-labelledby={`${baseId}-tab-shortcuts`}
            tabIndex={0}
            hidden={activeTab !== 'shortcuts'}
            className={styles.panel}
          >
            <div className="nx-welcome-panel">
              <h3>{t('welcome.shortcutsTitle')}</h3>
              <table className="nx-shortcuts-table">
                <tbody>
                  <tr>
                    <td>
                      <kbd>Ctrl</kbd> + <kbd>K</kbd> / <kbd>⌘</kbd> + <kbd>K</kbd>
                    </td>
                    <td>{t('welcome.cmdPalette')}</td>
                  </tr>
                  <tr>
                    <td>
                      <kbd>Ctrl</kbd> + <kbd>P</kbd> / <kbd>⌘</kbd> + <kbd>P</kbd>
                    </td>
                    <td>{t('welcome.projManager')}</td>
                  </tr>
                  <tr>
                    <td>
                      <code>/nexus help</code>
                    </td>
                    <td>{t('welcome.slashHelp')}</td>
                  </tr>
                  <tr>
                    <td>
                      <code>/nexus handoff &lt;account&gt;</code>
                    </td>
                    <td>{t('welcome.slashHandoff')}</td>
                  </tr>
                  <tr>
                    <td>
                      <code>/nexus continue --with &lt;prov&gt;</code>
                    </td>
                    <td>{t('welcome.slashContinue')}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <div
            role="tabpanel"
            id={`${baseId}-panel-system`}
            aria-labelledby={`${baseId}-tab-system`}
            tabIndex={0}
            hidden={activeTab !== 'system'}
            className={styles.panel}
          >
            <div className="nx-welcome-panel">
              <h3>{t('welcome.systemTitle')}</h3>
              <div className="nx-system-versions-card" role="status" aria-live="polite">
                <strong>{t(readiness.titleKey, readiness.titleParams)}</strong>
                <p>{t(readiness.descriptionKey)}</p>
                {readiness.status === 'needs-login' && (
                  <Button
                    size="sm"
                    tone="brand"
                    onClick={() => {
                      onClose();
                      onOpenAccounts();
                    }}
                  >
                    {t('projects.readinessCompleteLogin')}
                  </Button>
                )}
              </div>
              <div className="nx-system-versions-card">
                <div className="nx-version-row">
                  <span>{t('welcome.nexusVer')}</span>
                  <Badge tone="brand">{versionBadge(sysInfo?.nexus_version)}</Badge>
                </div>
                <div className="nx-version-row">
                  <span>{t('welcome.maestroVer')}</span>
                  <Badge
                    className={styles.statusBadge}
                    tone={sysInfo?.maestro_available ? 'success' : 'warning'}
                  >
                    {versionBadge(sysInfo?.maestro_version)}
                  </Badge>
                </div>
                <div className="nx-version-row">
                  <span>{t('welcome.maestroStatus')}</span>
                  <Badge
                    className={styles.statusBadge}
                    tone={sysInfo?.maestro_available ? 'success' : 'warning'}
                  >
                    {sysInfo === null ? null : sysInfo.maestro_available ? (
                      <CheckCircle2 size={12} />
                    ) : (
                      <AlertCircle size={12} />
                    )}
                    {sysInfo === null
                      ? t('status.UNKNOWN')
                      : sysInfo.maestro_available
                        ? t('status.AVAILABLE')
                        : t('status.DEGRADED')}
                  </Badge>
                </div>
                <div className="nx-version-row">
                  <span>{t('welcome.updates')}</span>
                  <span className={styles.updateStatus}>
                    {sysInfo === null ? (
                      // The update check failed or has not returned: claiming
                      // "up to date" would be a false success.
                      <span className={styles.updateWarning}>
                        {t('welcome.updateUnknown', 'Update status unavailable')}
                      </span>
                    ) : sysInfo.update_available ? (
                      <strong className={styles.updateWarning}>
                        {t('welcome.updateAvailable')}
                      </strong>
                    ) : (
                      <span className={styles.updateSuccess}>✓ {t('welcome.upToDate')}</span>
                    )}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>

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
