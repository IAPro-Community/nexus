import React, { useEffect, useMemo, useState } from 'react';
import {
  Accessibility,
  ArrowUpCircle,
  Bell,
  Gauge,
  Globe,
  MonitorCog,
  Palette,
  PanelsTopLeft,
  PackageOpen,
  RefreshCw,
  RotateCcw,
  Sparkles,
  Type,
} from 'lucide-react';
import { Badge, Button, Card, InlineAlert, Input, Segmented, Switch } from '../../design-system';
import {
  useTheme,
  type ThemeDensity,
  type ThemeFontFamily,
  type ThemeVisualFinish,
  type ThemeIconStyle,
} from '../../design-system';
import { useWorkspace } from '../../workspace/WorkspaceProvider';
import { nexus } from '../../nexus/api';
import { getPlatformBridge } from '../../platform';
import type { IntelligenceMode, IntelligenceStatus, ProviderAccount } from '../../types';
import type { NexusSystemInfo } from '../../typeDefs/missions';
import { useTranslation } from 'react-i18next';
import { formatLocaleDateTime } from '../../lib/localeDate';
import { asArray } from '../../lib/safeArray';
import { intelligenceCLIProfiles } from './intelligenceProfiles';
import { IntelligenceProviderCombo } from './IntelligenceProviderCombo';
import {
  loadNotificationPrefs,
  saveNotificationPrefs,
  type NotificationPrefs,
} from '../../notifications/notificationPrefs';
import { pushNotifications } from '../../notifications/PushNotificationManager';
import { SystemDiagnosticsCard } from './SystemDiagnosticsCard';
import { RemoteAccessTab } from './RemoteAccessTab';
import { FeatureTour } from '../work/FeatureTour';
import { IntelligenceMemoriesPanel } from './IntelligenceMemoriesPanel';
import { CapacityMonitorSettings } from './CapacityMonitorSettings';
import { ExtensionSettings } from './extensions/ExtensionSettings';
import { NotificationCategorySettings } from './NotificationCategorySettings';
import { CostIntelligenceSettings } from './CostIntelligenceSettings';
import { HudSettings } from '../hud/HudSettings';
import { VoiceSettings } from '../voice/VoiceSettings';
import { useOptionalFeatures } from '../../app/composerFlowFlag';
import { LanguageSettings } from './LanguageSettings';
import { OptionalFeaturesPanel } from './OptionalFeaturesPanel';
import type { SystemDoctorReport } from '../../nexus/api';
import styles from './SettingsSurface.module.scss';
import { ThemeAccordionSelector } from './ThemeAccordionSelector';

type SettingsTab =
  | 'appearance'
  | 'accessibility'
  | 'updates'
  | 'intelligence'
  | 'capacity'
  | 'hud'
  | 'extensions'
  | 'notifications'
  | 'remote';
const SETTINGS_TABS: SettingsTab[] = [
  'appearance',
  'accessibility',
  'updates',
  'intelligence',
  'capacity',
  'hud',
  'extensions',
  'notifications',
  'remote',
];

export const SettingsSurface: React.FC<{
  onTour: () => void;
  initialTab?: SettingsTab;
  /** Current project, used to scope feature discovery. */
  projectId?: string;
}> = ({ onTour, initialTab, projectId = 'global' }) => {
  const { VOICE_ACTIONS_ENABLED } = useOptionalFeatures();
  const theme = useTheme();
  const { t, i18n } = useTranslation();
  const workspace = useWorkspace();
  const [activeTab, setActiveTab] = useState<SettingsTab>(
    initialTab && SETTINGS_TABS.includes(initialTab) ? initialTab : 'appearance',
  );
  useEffect(() => {
    if (initialTab && SETTINGS_TABS.includes(initialTab)) setActiveTab(initialTab);
  }, [initialTab]);
  const onSettingsTabKeyDown = (event: React.KeyboardEvent<HTMLButtonElement>) => {
    const current = SETTINGS_TABS.indexOf(activeTab);
    if (event.key !== 'ArrowRight' && event.key !== 'ArrowLeft') return;
    event.preventDefault();
    const next =
      (current + (event.key === 'ArrowRight' ? 1 : -1) + SETTINGS_TABS.length) %
      SETTINGS_TABS.length;
    setActiveTab(SETTINGS_TABS[next]);
    document.getElementById(`settings-tab-${SETTINGS_TABS[next]}`)?.focus();
  };

  const [checkingUpdates, setCheckingUpdates] = useState(false);
  const [updateInfo, setUpdateInfo] = useState<{
    nexus_version: string;
    nexus_latest_version?: string;
    nexus_latest_sha?: string;
    nexus_update_available?: boolean;
    nexus_update_status?:
      'up_to_date' | 'update_available' | 'channel_not_published' | 'unavailable';
    nexus_update_error?: string;
    nexus_update_instruction?: string;
    nexus_installer_url?: string;
    nexus_release_url?: string;
    nexus_allows_self_update?: boolean;
    channel?: string;
    installation_method?: string;
    allows_self_update?: boolean;
    maestro_version: string;
    maestro_version_status?: 'detected' | 'missing';
    maestro_latest_version?: string;
    maestro_available: boolean;
    update_available?: boolean;
  } | null>(null);
  const [updating, setUpdating] = useState(false);
  const [updateSuccess, setUpdateSuccess] = useState(false);
  const [updateError, setUpdateError] = useState('');
  const [updateResult, setUpdateResult] = useState<{
    maestro_updated: boolean;
    maestro_version: string;
    nexus_version: string;
    error?: string;
  } | null>(null);
  const [doctorReport, setDoctorReport] = useState<SystemDoctorReport | null>(null);
  const [checkingDoctor, setCheckingDoctor] = useState(false);
  const [doctorError, setDoctorError] = useState('');
  const [intelligence, setIntelligence] = useState<IntelligenceStatus | null>(null);
  const [intelligenceDraft, setIntelligenceDraft] = useState<IntelligenceStatus>({
    mode: 'OFF',
    available: false,
  });
  const [intelligenceResources, setIntelligenceResources] = useState<ProviderAccount[]>([]);
  const [intelligenceSaving, setIntelligenceSaving] = useState(false);
  const [intelligenceError, setIntelligenceError] = useState('');
  const [intelligenceProbeBusy, setIntelligenceProbeBusy] = useState(false);
  const [intelligenceProbeResult, setIntelligenceProbeResult] = useState<'IDLE' | 'PASS' | 'FAIL'>(
    'IDLE',
  );
  const [intelligenceProbeMessage, setIntelligenceProbeMessage] = useState('');
  const [notifyPrefs, setNotifyPrefs] = useState<NotificationPrefs>(() => loadNotificationPrefs());
  const [buildInfo, setBuildInfo] = useState<NexusSystemInfo | null>(null);

  useEffect(() => {
    let cancelled = false;
    nexus
      .getSystemInfo()
      .then((info) => {
        if (!cancelled && info?.serverVersion) setBuildInfo(info);
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, []);

  const buildDateLabel = useMemo(() => {
    const raw = buildInfo?.build?.build_date;
    // The server reports "unknown" when the build was not stamped; it must not
    // reach the header as if it were a date.
    if (!raw || raw === 'unknown') return '';
    return formatLocaleDateTime(raw, i18n.language);
  }, [buildInfo, i18n.language]);

  // Header credentials: only show the parts the server actually knows. A dev
  // build without a commit used to render "vdev ·  · Servidor atualizado em unknown".
  const buildInfoParts = useMemo(() => {
    if (!buildInfo) return [] as string[];
    const parts: string[] = [];
    if (buildInfo.serverVersion && buildInfo.serverVersion !== 'unknown') {
      parts.push(`v${buildInfo.serverVersion}`);
    }
    const commit = buildInfo.build?.commit;
    if (commit && commit !== 'unknown') parts.push(commit);
    if (buildDateLabel) {
      parts.push(
        `${t('settings.buildInfo', 'Servidor atualizado nesta máquina em')} ${buildDateLabel}`,
      );
    }
    return parts;
  }, [buildInfo, buildDateLabel, t]);

  const updateNotifyPrefs = (patch: Partial<NotificationPrefs>) => {
    setNotifyPrefs((current) => {
      const next = { ...current, ...patch };
      saveNotificationPrefs(next);
      window.dispatchEvent(new CustomEvent('nexus:notification-prefs'));
      if (patch.notificationsEnabled === true) {
        void pushNotifications.requestPermission().then((perm) => {
          if (perm === 'granted') pushNotifications.confirmEnabled();
        });
      }
      return next;
    });
  };

  const checkUpdates = async (refresh = false) => {
    try {
      setCheckingUpdates(true);
      setUpdateError('');
      const data = await nexus.getSystemUpdates({ refresh });
      setUpdateInfo(data);
    } catch (error) {
      setUpdateInfo(null);
      setUpdateError(error instanceof Error ? error.message : String(error));
    } finally {
      setCheckingUpdates(false);
    }
  };

  const checkDoctor = async () => {
    try {
      setCheckingDoctor(true);
      setDoctorError('');
      setDoctorReport(await nexus.getSystemDoctor());
    } catch (error) {
      setDoctorReport(null);
      setDoctorError(error instanceof Error ? error.message : String(error));
    } finally {
      setCheckingDoctor(false);
    }
  };

  const loadIntelligence = async () => {
    try {
      setIntelligenceError('');
      const [status, resources] = await Promise.all([
        nexus.getIntelligence(),
        nexus.listResources(),
      ]);
      setIntelligence(status);
      setIntelligenceDraft(status);
      setIntelligenceProbeResult('IDLE');
      setIntelligenceProbeMessage('');
      setIntelligenceResources(asArray(resources.accounts));
    } catch (error) {
      setIntelligenceError(error instanceof Error ? error.message : String(error));
    }
  };

  useEffect(() => {
    void checkUpdates();
    void checkDoctor();
    void loadIntelligence();
  }, []);

  const handleDownloadNexus = async () => {
    if (!updateInfo?.nexus_update_available) return;
    const url = updateInfo.nexus_installer_url || updateInfo.nexus_release_url;
    if (!url || !url.startsWith('https://github.com/IAPro-Community/nexus/releases/')) {
      setUpdateError('O link oficial desta atualização ainda não está disponível.');
      return;
    }
    try {
      await getPlatformBridge().openExternal(url);
    } catch (error) {
      setUpdateError(error instanceof Error ? error.message : String(error));
    }
  };

  const handleUpdate = async () => {
    setUpdating(true);
    setUpdateSuccess(false);
    setUpdateError('');
    setUpdateResult(null);
    try {
      const res = await nexus.performSystemUpdate();
      setUpdateResult(res);
      setUpdateSuccess(true);
      window.dispatchEvent(new CustomEvent('nexus:system-updates'));
      void checkUpdates();
    } catch (error) {
      setUpdateError(error instanceof Error ? error.message : String(error));
    } finally {
      setUpdating(false);
    }
  };

  const cliResources = useMemo(
    () => intelligenceCLIProfiles(intelligenceResources, intelligenceDraft),
    [intelligenceResources, intelligenceDraft],
  );

  const intelligenceConfigChanged =
    !intelligence ||
    (['mode', 'provider', 'profile', 'base_url', 'model', 'api_key_env'] as const).some(
      (field) => (intelligenceDraft[field] || '') !== (intelligence[field] || ''),
    );

  const testIntelligenceConnection = async () => {
    if (intelligenceProbeBusy || intelligenceSaving || intelligenceConfigChanged) return;
    setIntelligenceProbeBusy(true);
    setIntelligenceProbeResult('IDLE');
    setIntelligenceProbeMessage('');
    try {
      await nexus.probeIntelligence();
      setIntelligenceProbeResult('PASS');
      setIntelligenceProbeMessage('O modelo respondeu à solicitação real do Nexus Intelligence.');
    } catch (error) {
      setIntelligenceProbeResult('FAIL');
      setIntelligenceProbeMessage(
        error instanceof Error
          ? error.message
          : 'Não foi possível concluir o teste. Verifique o provedor e tente novamente.',
      );
    } finally {
      setIntelligenceProbeBusy(false);
    }
  };

  const saveIntelligence = async () => {
    setIntelligenceSaving(true);
    setIntelligenceError('');
    try {
      const payload = {
        mode: intelligenceDraft.mode as IntelligenceMode,
        provider: intelligenceDraft.provider,
        profile: intelligenceDraft.profile,
        base_url: intelligenceDraft.base_url,
        model: intelligenceDraft.model,
        api_key_env: intelligenceDraft.api_key_env,
      };
      const next = await nexus.updateIntelligence(payload);
      setIntelligence(next);
      setIntelligenceDraft(next);
      setIntelligenceProbeResult('IDLE');
      setIntelligenceProbeMessage('');
    } catch (error) {
      setIntelligenceError(error instanceof Error ? error.message : String(error));
    } finally {
      setIntelligenceSaving(false);
    }
  };

  return (
    <div className="nx-surface-scroll" data-feature-tour-scope="settings">
      <div className="nx-page-header">
        <div>
          <span className="nx-eyebrow">{t('settings.eyebrow')}</span>
          <h1>{t('settings.title')}</h1>
          <p>{t('settings.intro')}</p>
          {buildInfoParts.length > 0 && (
            <p className={`nx-muted-copy ${styles.mutedTextSmall}`} data-tour="settings-build-info">
              {buildInfoParts.join(' · ')}
            </p>
          )}
        </div>
      </div>
      {/* 5 Modular Navigation Tabs */}
      <div className="nx-settings-tabs" role="tablist">
        <button
          type="button"
          role="tab"
          id="settings-tab-appearance"
          aria-controls="settings-panel"
          tabIndex={activeTab === 'appearance' ? 0 : -1}
          aria-selected={activeTab === 'appearance'}
          onKeyDown={onSettingsTabKeyDown}
          className={`nx-settings-tab ${activeTab === 'appearance' ? 'nx-settings-tab--active' : ''}`}
          onClick={() => setActiveTab('appearance')}
        >
          <Palette size={15} />
          <span>Aparência & Estilo</span>
        </button>
        <button
          type="button"
          role="tab"
          id="settings-tab-accessibility"
          aria-controls="settings-panel"
          tabIndex={activeTab === 'accessibility' ? 0 : -1}
          aria-selected={activeTab === 'accessibility'}
          onKeyDown={onSettingsTabKeyDown}
          className={`nx-settings-tab ${activeTab === 'accessibility' ? 'nx-settings-tab--active' : ''}`}
          onClick={() => setActiveTab('accessibility')}
        >
          <Accessibility size={15} />
          <span>Acessibilidade</span>
        </button>
        <button
          type="button"
          role="tab"
          id="settings-tab-updates"
          aria-controls="settings-panel"
          tabIndex={activeTab === 'updates' ? 0 : -1}
          aria-selected={activeTab === 'updates'}
          onKeyDown={onSettingsTabKeyDown}
          className={`nx-settings-tab ${activeTab === 'updates' ? 'nx-settings-tab--active' : ''}`}
          onClick={() => setActiveTab('updates')}
        >
          <ArrowUpCircle size={15} />
          <span>Atualizações & Sistema</span>
          {updateInfo?.update_available && (
            <span className={`nx-badge ${styles.updateBadge}`} data-tone="warning">
              Update
            </span>
          )}
        </button>
        <button
          type="button"
          role="tab"
          id="settings-tab-intelligence"
          aria-controls="settings-panel"
          tabIndex={activeTab === 'intelligence' ? 0 : -1}
          aria-selected={activeTab === 'intelligence'}
          onKeyDown={onSettingsTabKeyDown}
          className={`nx-settings-tab ${activeTab === 'intelligence' ? 'nx-settings-tab--active' : ''}`}
          onClick={() => setActiveTab('intelligence')}
        >
          <Sparkles size={15} />
          <span>Nexus Intelligence</span>
        </button>
        <button
          type="button"
          role="tab"
          id="settings-tab-capacity"
          aria-controls="settings-panel"
          tabIndex={activeTab === 'capacity' ? 0 : -1}
          aria-selected={activeTab === 'capacity'}
          onKeyDown={onSettingsTabKeyDown}
          className={`nx-settings-tab ${activeTab === 'capacity' ? 'nx-settings-tab--active' : ''}`}
          onClick={() => setActiveTab('capacity')}
        >
          <Gauge size={15} />
          <span>{t('settings.capacity', 'Capacity Monitor')}</span>
        </button>
        <button
          type="button"
          role="tab"
          id="settings-tab-hud"
          aria-controls="settings-panel"
          tabIndex={activeTab === 'hud' ? 0 : -1}
          aria-selected={activeTab === 'hud'}
          onKeyDown={onSettingsTabKeyDown}
          className={`nx-settings-tab ${activeTab === 'hud' ? 'nx-settings-tab--active' : ''}`}
          onClick={() => setActiveTab('hud')}
        >
          <PanelsTopLeft size={15} />
          <span>Nexus HUD</span>
        </button>
        <button
          type="button"
          role="tab"
          id="settings-tab-extensions"
          aria-controls="settings-panel"
          tabIndex={activeTab === 'extensions' ? 0 : -1}
          aria-selected={activeTab === 'extensions'}
          onKeyDown={onSettingsTabKeyDown}
          className={`nx-settings-tab ${activeTab === 'extensions' ? 'nx-settings-tab--active' : ''}`}
          onClick={() => setActiveTab('extensions')}
        >
          <PackageOpen size={15} aria-hidden="true" />
          <span>{t('extensions.title')}</span>
        </button>
        <button
          type="button"
          role="tab"
          id="settings-tab-notifications"
          aria-controls="settings-panel"
          tabIndex={activeTab === 'notifications' ? 0 : -1}
          aria-selected={activeTab === 'notifications'}
          onKeyDown={onSettingsTabKeyDown}
          className={`nx-settings-tab ${activeTab === 'notifications' ? 'nx-settings-tab--active' : ''}`}
          onClick={() => setActiveTab('notifications')}
        >
          <Bell size={15} />
          <span>Notificações</span>
        </button>
        <button
          type="button"
          role="tab"
          id="settings-tab-remote"
          aria-controls="settings-panel"
          tabIndex={activeTab === 'remote' ? 0 : -1}
          aria-selected={activeTab === 'remote'}
          onKeyDown={onSettingsTabKeyDown}
          className={`nx-settings-tab ${activeTab === 'remote' ? 'nx-settings-tab--active' : ''}`}
          onClick={() => setActiveTab('remote')}
        >
          <Globe size={15} />
          <span>{t('settings.remote.title')}</span>
        </button>
      </div>

      <div
        className="nx-settings-grid"
        id="settings-panel"
        role="tabpanel"
        aria-labelledby={`settings-tab-${activeTab}`}
        tabIndex={0}
      >
        {/* Tab 1: Appearance */}
        {activeTab === 'appearance' && (
          <>
            <LanguageSettings />
            <Card className={`nx-settings-card ${styles.gridFullWidth}`}>
              <div className="nx-settings-card__title">
                <Palette size={17} />
                <div>
                  <strong>{t('settings.theme')}</strong>
                  <small>{t('settings.themeDescription')}</small>
                </div>
              </div>

              <ThemeAccordionSelector theme={theme} />
              <section
                className={styles.finishSection}
                aria-label={t('settings.visualFinish', 'Acabamento visual')}
              >
                <div className="nx-settings-card__title">
                  <PanelsTopLeft size={17} />
                  <div>
                    <strong>{t('settings.visualFinish', 'Acabamento visual')}</strong>
                    <small>
                      {t(
                        'settings.visualFinishDescription',
                        'Independente das cores. Reduz efeitos sem alterar o terminal ou o contraste acessível.',
                      )}
                    </small>
                  </div>
                </div>
                <Segmented
                  ariaLabel={t('settings.visualFinish', 'Acabamento visual')}
                  value={theme.visualFinish}
                  onChange={(value) => theme.setVisualFinish(value as ThemeVisualFinish)}
                  options={[
                    { value: 'flat', label: t('settings.finishFlat', 'Flat') },
                    { value: 'standard', label: t('settings.finishStandard', 'Clássico') },
                    {
                      value: 'subtle-gradient',
                      label: t('settings.finishGradient', 'Degradê suave'),
                    },
                  ]}
                />
              </section>
            </Card>

            <Card className="nx-settings-card">
              <div className="nx-settings-card__title">
                <Type size={17} />
                <div>
                  <strong>{t('settings.fontFamily', 'Fonte da interface')}</strong>
                  <small>
                    {t(
                      'settings.fontFamilyDescription',
                      'Independentemente do tema; terminal mantém sua própria tipografia.',
                    )}
                  </small>
                </div>
              </div>
              <Segmented
                ariaLabel={t('settings.fontFamily', 'Fonte da interface')}
                value={theme.fontFamily}
                onChange={(value) => theme.setFontFamily(value as ThemeFontFamily)}
                options={[
                  {
                    value: 'default',
                    label: t('settings.fontDefault', 'Padrão'),
                  },
                  {
                    value: 'system',
                    label: t('settings.fontSystem', 'Sistema'),
                  },
                  {
                    value: 'readable',
                    label: t('settings.fontReadable', 'Leitura'),
                  },
                ]}
              />
            </Card>

            <Card className="nx-settings-card">
              <div className="nx-settings-card__title">
                <PanelsTopLeft size={17} />
                <div>
                  <strong>{t('settings.iconStyle', 'Traço dos ícones')}</strong>
                  <small>
                    {t(
                      'settings.iconStyleDescription',
                      'Ajusta a espessura dos ícones Lucide sem trocar os símbolos.',
                    )}
                  </small>
                </div>
              </div>
              <Segmented
                ariaLabel={t('settings.iconStyle', 'Traço dos ícones')}
                value={theme.iconStyle}
                onChange={(value) => theme.setIconStyle(value as ThemeIconStyle)}
                options={[
                  { value: 'light', label: t('settings.iconLight', 'Fino') },
                  {
                    value: 'default',
                    label: t('settings.iconDefault', 'Padrão'),
                  },
                  { value: 'bold', label: t('settings.iconBold', 'Marcado') },
                ]}
              />
            </Card>

            <Card className="nx-settings-card">
              <div className="nx-settings-card__title">
                <MonitorCog size={17} />
                <div>
                  <strong>{t('settings.workspace')}</strong>
                  <small>{t('settings.workspaceDescription')}</small>
                </div>
              </div>
              <p className={`nx-muted-copy ${styles.mutedTextSmall}`}>
                Restaura o layout original do projeto ativo, preservando workspaces e chaves
                seguras.
              </p>
              <Button tone="warning" onClick={workspace.reset}>
                <RotateCcw size={14} /> {t('settings.reset')}
              </Button>
            </Card>
          </>
        )}

        {/* Tab 2: Accessibility */}
        {activeTab === 'accessibility' && (
          <>
            <Card className="nx-settings-card">
              <div className="nx-settings-card__title">
                <Type size={17} />
                <div>
                  <strong>{t('settings.fontScale', 'Escala Tipográfica')}</strong>
                  <small>
                    {t(
                      'settings.fontScaleDesc',
                      'Ajuste proporcional do tamanho do texto sem distorcer o layout',
                    )}
                  </small>
                </div>
              </div>
              <div className="nx-font-scale-controls">
                <button
                  type="button"
                  className="nx-font-scale-btn"
                  data-active={(theme.fontScale || 1) <= 0.92}
                  onClick={() => theme.setFontScale(0.9)}
                >
                  A- (90%)
                </button>
                <button
                  type="button"
                  className="nx-font-scale-btn"
                  data-active={Math.abs((theme.fontScale || 1) - 1) < 0.04}
                  onClick={() => theme.setFontScale(1)}
                >
                  Padrão (100%)
                </button>
                <button
                  type="button"
                  className="nx-font-scale-btn"
                  data-active={(theme.fontScale || 1) >= 1.05 && (theme.fontScale || 1) < 1.15}
                  onClick={() => theme.setFontScale(1.1)}
                >
                  A+ (110%)
                </button>
                <button
                  type="button"
                  className="nx-font-scale-btn"
                  data-active={(theme.fontScale || 1) >= 1.15}
                  onClick={() => theme.setFontScale(1.2)}
                >
                  A++ (120%)
                </button>
              </div>
            </Card>

            <Card className="nx-settings-card">
              <div className="nx-settings-card__title">
                <Accessibility size={17} />
                <div>
                  <strong>{t('settings.accessibility')}</strong>
                  <small>{t('settings.accessibilityDescription')}</small>
                </div>
              </div>
              <Segmented
                ariaLabel={t('settings.density')}
                value={theme.density}
                onChange={(value) => theme.setDensity(value as ThemeDensity)}
                options={[
                  { value: 'compact', label: t('settings.compact') },
                  { value: 'comfortable', label: t('settings.comfortable') },
                ]}
              />
              <Switch
                checked={theme.reducedMotion}
                onChange={theme.setReducedMotion}
                label={t('settings.reduceMotion')}
                description={t('settings.reduceMotionDescription')}
              />
              <Button onClick={onTour}>{t('settings.replayTour')}</Button>
            </Card>

            {VOICE_ACTIONS_ENABLED && <VoiceSettings />}
          </>
        )}

        {/* Tab 3: Updates & System */}
        {activeTab === 'updates' && (
          <>
            <Card className={`nx-settings-card ${styles.gridFullWidth}`}>
              <div className="nx-settings-card__title">
                <ArrowUpCircle size={17} />
                <div>
                  <strong>{t('settings.updates')}</strong>
                  <small>{t('settings.updatesDescription')}</small>
                </div>
              </div>
              {updateInfo && (
                <div className={styles.infoList}>
                  <div className={styles.infoRow}>
                    <span>IAPro Nexus Core:</span>
                    <Badge tone="success">v{updateInfo.nexus_version}</Badge>
                  </div>
                  {updateInfo.nexus_latest_version && (
                    <div className={styles.infoRow}>
                      <span>{t('settings.nexusLatestVersion')}:</span>
                      <Badge tone={updateInfo.nexus_update_available ? 'warning' : 'success'}>
                        v{updateInfo.nexus_latest_version}
                      </Badge>
                    </div>
                  )}
                  {updateInfo.nexus_update_available &&
                    updateInfo.nexus_latest_sha &&
                    updateInfo.nexus_version === updateInfo.nexus_latest_version && (
                      <div className={styles.infoRow}>
                        <span>Nova compilação assinada:</span>
                        <Badge tone="info">{updateInfo.nexus_latest_sha.slice(0, 8)}</Badge>
                      </div>
                    )}
                  {updateInfo.channel && (
                    <div className={styles.infoRow}>
                      <span>Canal de Lançamento:</span>
                      <Badge tone="brand">{updateInfo.channel}</Badge>
                    </div>
                  )}
                  {updateInfo.installation_method && (
                    <div className={styles.infoRow}>
                      <span>Método de Instalação:</span>
                      <Badge tone="info">{updateInfo.installation_method}</Badge>
                    </div>
                  )}
                  <div className={styles.infoRow}>
                    <span>Orquestrador Maestro:</span>
                    <Badge tone={updateInfo.maestro_available ? 'brand' : 'warning'}>
                      {updateInfo.maestro_version_status === 'missing'
                        ? t('settings.maestroVersionUnknown')
                        : `v${updateInfo.maestro_version}`}
                    </Badge>
                  </div>
                  {updateInfo.nexus_update_status === 'channel_not_published' ? (
                    <InlineAlert tone="info" title={t('settings.nexusChannelNotPublishedTitle')}>
                      {t('settings.nexusChannelNotPublishedDescription', {
                        channel: updateInfo.channel || 'stable',
                        version: updateInfo.nexus_version,
                      })}
                    </InlineAlert>
                  ) : updateInfo.nexus_update_error ||
                    updateInfo.nexus_update_status === 'unavailable' ? (
                    <InlineAlert tone="warning" title={t('settings.nexusUpdateUnavailable')}>
                      {updateInfo.nexus_update_error}
                    </InlineAlert>
                  ) : updateInfo.nexus_update_available || updateInfo.update_available ? (
                    <InlineAlert tone="warning" title={t('settings.updateAvailable')}>
                      {t('settings.updateAvailableDescription', {
                        version:
                          updateInfo.nexus_latest_version ||
                          updateInfo.maestro_latest_version ||
                          t('settings.newBuild'),
                      })}
                      {updateInfo.nexus_update_available && (
                        <>
                          {' '}
                          {t('settings.nexusUpdateAction', {
                            action:
                              updateInfo.nexus_update_instruction ||
                              (updateInfo.nexus_allows_self_update ? 'nexus update' : ''),
                          })}
                        </>
                      )}
                    </InlineAlert>
                  ) : (
                    <InlineAlert tone="success" title={t('settings.upToDate')}>
                      {t('settings.upToDateDescription')}
                    </InlineAlert>
                  )}
                  {updateInfo.nexus_update_status === 'channel_not_published' &&
                    updateInfo.update_available && (
                      <InlineAlert tone="warning" title={t('settings.updateAvailable')}>
                        {t('settings.updateAvailableDescription', {
                          version: updateInfo.maestro_latest_version || t('settings.newBuild'),
                        })}
                      </InlineAlert>
                    )}
                </div>
              )}
              {updateError && (
                <InlineAlert tone="danger" title={t('settings.updateUnknown')}>
                  {updateError}
                </InlineAlert>
              )}
              {updateSuccess && updateResult && (
                <InlineAlert
                  tone={updateResult.maestro_updated ? 'success' : 'info'}
                  title={t('maestroControl.updateResult')}
                >
                  {updateResult.maestro_updated
                    ? t('maestroControl.updateMaestroDone', {
                        version: updateResult.maestro_version,
                      })
                    : t('maestroControl.updateMaestroSame', {
                        version: updateResult.maestro_version,
                      })}{' '}
                  {t('maestroControl.nexusBinaryNote', {
                    version: updateResult.nexus_version,
                  })}
                </InlineAlert>
              )}
              <div className={styles.btnGroup}>
                <Button
                  onClick={() => void checkUpdates(true)}
                  disabled={checkingUpdates || updating}
                >
                  <RefreshCw size={14} className={checkingUpdates ? 'nx-spin' : ''} />
                  {checkingUpdates ? t('settings.checkingUpdates') : t('settings.checkUpdatesNow')}
                </Button>
                {updateInfo?.nexus_update_status === 'channel_not_published' &&
                  updateInfo.nexus_release_url && (
                    <Button
                      tone="ghost"
                      onClick={() =>
                        void getPlatformBridge().openExternal(updateInfo.nexus_release_url!)
                      }
                      disabled={checkingUpdates || updating}
                    >
                      <ArrowUpCircle size={14} />
                      {t('settings.viewReleasesOnGitHub')}
                    </Button>
                  )}
                {updateInfo?.nexus_update_available && (
                  <Button
                    tone="brand"
                    onClick={() => void handleDownloadNexus()}
                    disabled={checkingUpdates || updating}
                  >
                    <ArrowUpCircle size={14} />
                    {updateInfo.nexus_installer_url
                      ? 'Baixar instalador oficial do Nexus'
                      : 'Ver release oficial do Nexus'}
                  </Button>
                )}
                {updateInfo?.maestro_available && (
                  <Button onClick={handleUpdate} disabled={updating}>
                    <RefreshCw size={14} className={updating ? 'nx-spin' : ''} />
                    {updating ? t('settings.updating') : 'Atualizar Maestro'}
                  </Button>
                )}
              </div>
            </Card>
            <SystemDiagnosticsCard
              report={doctorReport}
              loading={checkingDoctor}
              error={doctorError}
              onRefresh={() => void checkDoctor()}
            />
            <OptionalFeaturesPanel />
          </>
        )}

        {/* Tab 4: Intelligence */}
        {activeTab === 'intelligence' && (
          <Card className={`nx-settings-card ${styles.gridFullWidth}`}>
            <div className="nx-settings-card__title">
              <Sparkles size={17} />
              <div>
                <strong>Nexus Intelligence</strong>
                <small>
                  Planejamento semântico para Composer e Flow. O trabalho direto em terminais
                  continua sem isso.
                </small>
              </div>
            </div>
            <Segmented
              ariaLabel="Intelligence mode"
              value={intelligenceDraft.mode}
              onChange={(value) =>
                setIntelligenceDraft((prev) => ({
                  ...prev,
                  mode: value as IntelligenceMode,
                }))
              }
              options={[
                { value: 'OFF', label: 'Off' },
                { value: 'CLI', label: 'Coding CLI' },
                { value: 'OPENAI_COMPATIBLE', label: 'API' },
              ]}
            />
            {intelligenceDraft.mode === 'CLI' && (
              <IntelligenceProviderCombo
                accounts={cliResources}
                provider={intelligenceDraft.provider}
                profile={intelligenceDraft.profile}
                model={intelligenceDraft.model}
                onChange={(next) =>
                  setIntelligenceDraft((prev) => ({
                    ...prev,
                    provider: next.provider,
                    profile: next.profile,
                    model: next.model ?? prev.model,
                  }))
                }
              />
            )}
            {intelligenceDraft.mode === 'OPENAI_COMPATIBLE' && (
              <>
                <Input
                  value={intelligenceDraft.base_url || ''}
                  onChange={(value) =>
                    setIntelligenceDraft((prev) => ({
                      ...prev,
                      base_url: value,
                    }))
                  }
                  placeholder="Base URL (OpenAI-compatible)"
                />
                <Input
                  value={intelligenceDraft.api_key_env || ''}
                  onChange={(value) =>
                    setIntelligenceDraft((prev) => ({
                      ...prev,
                      api_key_env: value,
                    }))
                  }
                  placeholder="Environment variable containing API key"
                />
                {/* api_key_file is refused by the backend: a remote caller
                    could point base_url at themselves and exfiltrate the local
                    file's contents through the probe's Bearer header. Keys
                    come from environment variables only. */}
              </>
            )}
            {intelligenceDraft.mode !== 'OFF' && (
              <Input
                value={intelligenceDraft.model || ''}
                onChange={(value) => setIntelligenceDraft((prev) => ({ ...prev, model: value }))}
                placeholder="Modelo (sobrescrever o padrão)"
              />
            )}
            {intelligence && (
              <InlineAlert
                tone={
                  intelligence.available
                    ? 'success'
                    : intelligence.mode === 'OFF'
                      ? 'info'
                      : 'warning'
                }
                title={
                  intelligence.available
                    ? 'Provedor configurado (conexão ainda não verificada)'
                    : intelligence.mode === 'OFF'
                      ? 'Intelligence desligada'
                      : 'Provedor não pronto'
                }
              >
                {intelligence.error ||
                  (intelligence.mode === 'OFF'
                    ? 'Sessões diretas e WorkPlans manuais continuam funcionando.'
                    : `${intelligence.provider || 'Provider'} ${intelligence.profile || ''}`)}
              </InlineAlert>
            )}
            {intelligenceError && (
              <InlineAlert tone="danger" title="Intelligence configuration error">
                {intelligenceError}
              </InlineAlert>
            )}
            {intelligenceProbeResult !== 'IDLE' && (
              <InlineAlert
                tone={intelligenceProbeResult === 'PASS' ? 'success' : 'danger'}
                title={
                  intelligenceProbeResult === 'PASS'
                    ? 'Conexão com a IA verificada'
                    : 'Falha na conexão com a IA'
                }
              >
                {intelligenceProbeMessage}
              </InlineAlert>
            )}
            {intelligenceConfigChanged && intelligenceDraft.mode !== 'OFF' && (
              <p role="status">Salve as alterações antes de testar a conexão da IA.</p>
            )}
            <div className={styles.fieldGroupMargin}>
              <Button
                tone="brand"
                onClick={() => void saveIntelligence()}
                disabled={intelligenceSaving}
              >
                {intelligenceSaving ? 'Saving…' : 'Save Intelligence'}
              </Button>
              <Button
                disabled={
                  intelligenceProbeBusy ||
                  intelligenceSaving ||
                  intelligenceConfigChanged ||
                  intelligenceDraft.mode === 'OFF'
                }
                onClick={() => void testIntelligenceConnection()}
              >
                {intelligenceProbeBusy ? 'Testando provedor…' : 'Testar conexão real da IA'}
              </Button>
            </div>
            <IntelligenceMemoriesPanel />
          </Card>
        )}

        {activeTab === 'extensions' && <ExtensionSettings />}

        {/* Notifications */}
        {activeTab === 'notifications' && (
          <Card className={`nx-settings-card ${styles.gridFullWidth}`}>
            <div className="nx-settings-card__title">
              <Bell size={17} />
              <div>
                <strong>{t('settings.notifications', 'Notificações')}</strong>
                <small>
                  {t(
                    'settings.notificationsDescription',
                    'Avisos in-app e do navegador quando um agente pergunta ou conclui. Título e marcadores nas janelas continuam ativos.',
                  )}
                </small>
              </div>
            </div>
            <Switch
              checked={notifyPrefs.notificationsEnabled}
              onChange={(checked) => updateNotifyPrefs({ notificationsEnabled: checked })}
              label={t('settings.notificationsToggle', 'Notificações no Navegador')}
              description={t(
                'settings.notificationsToggleDescription',
                'Toasts e push do navegador (com a aba em segundo plano).',
              )}
            />
            <Switch
              checked={notifyPrefs.soundEnabled}
              onChange={(checked) => updateNotifyPrefs({ soundEnabled: checked })}
              label={t('settings.soundToggle', 'Sons de Alerta')}
              description={t(
                'settings.soundToggleDescription',
                'Beep curto ao receber atenção. Independente das notificações visuais.',
              )}
            />
            <NotificationCategorySettings />
          </Card>
        )}
        {activeTab === 'capacity' && (
          <>
            <CapacityMonitorSettings />
            <CostIntelligenceSettings />
          </>
        )}
        {activeTab === 'hud' && <HudSettings />}
        {activeTab === 'remote' && <RemoteAccessTab />}
        <FeatureTour projectId={projectId} surface="settings" />
      </div>
    </div>
  );
};
