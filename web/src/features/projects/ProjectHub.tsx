import React, { useCallback, useEffect, useRef, useState } from 'react';
import {
  FolderGit2,
  Plus,
  Sparkles,
  FolderOpen,
  RefreshCw,
  CheckCircle2,
  AlertCircle,
} from 'lucide-react';
import { Button, Card, Input, IconButton } from '../../design-system';
import { nexus, type SystemDoctorReport } from '../../nexus/api';
import type { Project, ProviderAccount } from '../../types';
import { HubReadiness, useProviderReadiness } from '../../shared/useProviderReadiness';
import { useTranslation } from 'react-i18next';
import { DirectoryBrowserModal } from './DirectoryBrowserModal';
import { ToolImportButton } from './toolImport/ToolImportButton';
import { ProjectScanModal } from './ProjectScanModal';
import { selectProjectDirectory } from './projectDirectoryPicker';
import { getRepositoryPathPlaceholderKey } from './repositoryPathPlaceholder';
import { useSessionRole } from '../../shared/useSessionRole';
import styles from './ProjectHub.module.scss';
import { RegisterProviderModal } from '../usage/RegisterProviderModal';
import { AccountLoginModal } from '../usage/AccountLoginModal';
import {
  summarizeHostSessionImports,
  type HostSessionImportSummary,
} from '../../lib/hostSessionImport';
import { OFFICIAL_PROVIDER_INSTALL_GUIDES } from '../../shared/firstRunReadiness';

export const ProjectHub: React.FC<{
  children?: React.ReactNode;
  onCreated: (project: Project) => void;
}> = ({ children, onCreated }) => {
  const { t } = useTranslation();
  // The computer refuses a read-only device; offering the forms would only fail.
  const readOnly = useSessionRole() === 'viewer';
  const pathPlaceholder = t(
    getRepositoryPathPlaceholderKey(typeof navigator === 'undefined' ? '' : navigator.userAgent),
  );
  const [path, setPath] = useState('');
  const [name, setName] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const invalidPath =
    /^invalid project path:|is a system directory and cannot be registered as a project/i.test(
      error,
    );
  const errorId = React.useId();
  const [dirPickerOpen, setDirPickerOpen] = useState(false);
  const [scanModalOpen, setScanModalOpen] = useState(false);
  const [accountModalOpen, setAccountModalOpen] = useState(false);
  const [loginAccount, setLoginAccount] = useState<ProviderAccount | null>(null);
  const [loginBusy, setLoginBusy] = useState(false);
  const [setupError, setSetupError] = useState('');
  const [importingSessions, setImportingSessions] = useState(false);
  const [sessionImportSummary, setSessionImportSummary] = useState<HostSessionImportSummary | null>(
    null,
  );
  const detection = useProviderReadiness();
  const { readiness, refresh } = detection;
  const [doctor, setDoctor] = useState<SystemDoctorReport | null>(null);
  // The Welcome guide also mounts on the hub (see HubWelcomeMount); this entry
  // reopens it on demand through the same window event the workspace uses.
  const openGuide = () => {
    window.dispatchEvent(new CustomEvent('nexus:open-welcome'));
  };
  const checkDesktop = useCallback(async () => {
    setDoctor(await nexus.getSystemDoctor().catch(() => null));
  }, []);

  useEffect(() => {
    void checkDesktop();
  }, [checkDesktop]);

  const detectEnvironment = async () => {
    await Promise.all([refresh(), checkDesktop()]);
  };

  // Do not manufacture account identity from a discovered CLI. Read the backend ledger.
  const openExistingLogin = async (provider?: string, profile?: string) => {
    setSetupError('');
    setLoginBusy(true);
    try {
      const data = await nexus.listResources();
      const matches = (data.accounts || []).filter(
        (account) => !provider || account.provider === provider,
      );
      const account = profile
        ? matches.find((item) => item.profile === profile)
        : matches.find((item) => !item.authenticated) || matches[0];
      if (account) {
        setLoginAccount(account);
      } else {
        setSetupError(t('projects.readinessProfileMissing'));
      }
    } catch (err) {
      setSetupError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoginBusy(false);
    }
  };

  const desktopPrerequisite = doctor?.checks?.find(
    (check) =>
      (check.id === 'platform.webview2' || check.id === 'platform.webkitgtk') &&
      (check.status === 'WARN' || check.status === 'FAIL'),
  );

  const importHostSessions = async () => {
    setSetupError('');
    setImportingSessions(true);
    try {
      const result = await nexus.importHostSessions();
      setSessionImportSummary(summarizeHostSessionImports(result.results || []));
      await detectEnvironment();
    } catch (err) {
      setSetupError(err instanceof Error ? err.message : String(err));
    } finally {
      setImportingSessions(false);
    }
  };

  const create = async (customPath?: string, customName?: string) => {
    const targetPath = (customPath || path).trim();
    const targetName = (customName || name).trim();
    if (!targetPath || busy) return;
    setBusy(true);
    setError('');
    try {
      const proj = await nexus.createProject(targetPath, targetName || undefined);
      onCreated(proj);
      setPath('');
      setName('');
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  const handleDirectorySelected = (selectedPath: string, suggestedName?: string) => {
    setError('');
    setPath(selectedPath);
    if (suggestedName && !name) {
      setName(suggestedName);
    }
  };

  const handleBrowseDirectory = async () => {
    const selection = await selectProjectDirectory(t('projectManager.browseOS'));
    if (!selection.supported) {
      setDirPickerOpen(true);
      return;
    }
    if (selection.path) {
      pickDirectory(
        selection.path,
        selection.path.split(/[/\\]/).filter(Boolean).pop() || 'Project',
      );
    }
  };

  // The guide asks for a folder and opens it at once; the button on this screen
  // only fills the field.
  const createOnPick = useRef(false);
  const pickDirectory = (selectedPath: string, suggestedName?: string) => {
    handleDirectorySelected(selectedPath, suggestedName);
    if (!createOnPick.current) return;
    createOnPick.current = false;
    void create(selectedPath, suggestedName);
  };
  const browseFromGuide = useRef(handleBrowseDirectory);
  browseFromGuide.current = handleBrowseDirectory;
  useEffect(() => {
    const choose = () => {
      createOnPick.current = true;
      void browseFromGuide.current();
    };
    window.addEventListener('nexus:choose-project-folder', choose);
    return () => window.removeEventListener('nexus:choose-project-folder', choose);
  }, []);

  return (
    <>
      <main className={styles.root} data-testid="project-hub-root">
        <div className={styles.brand}>
          <span className={`nx-brand-mark nx-brand-mark--hero ${styles.brandMark}`}>
            <img src="./nexus-icon.png" alt="Nexus" className="nx-brand-mark__img" />
          </span>
          <span className="nx-eyebrow">{t('projects.brandEyebrow')}</span>
          <h1>{t('projects.headline')}</h1>
          <p>
            {readiness.status === 'needs-provider' ? t('onboarding.hubNoAi') : t('projects.intro')}
          </p>
        </div>

        {readOnly ? (
          <p className={styles.readOnly} role="status">
            {t('mobile.viewerNotice')}
          </p>
        ) : (
          <>
            {/* A project is chosen from a real local directory; never invent a path. */}
            <Card className={styles.create} data-testid="project-hub-create">
              <div className="nx-work-card-icon">
                <FolderGit2 size={20} />
              </div>
              <div className={styles.createHeader}>
                <div>
                  <strong>{t('projects.addRepo')}</strong>
                  <small>{t('projects.addDescription')}</small>
                </div>
                <div className={styles.osActions}>
                  <Button size="sm" tone="ghost" onClick={() => void handleBrowseDirectory()}>
                    <FolderOpen size={13} />
                    <span>{t('projectManager.browseOS')}</span>
                  </Button>
                  <Button size="sm" tone="ghost" onClick={() => setScanModalOpen(true)}>
                    <RefreshCw size={13} />
                    <span>{t('projectManager.scanOS')}</span>
                  </Button>
                  <ToolImportButton
                    onDone={(projects, chosen) => {
                      const project = chosen ?? projects[0];
                      if (project) onCreated(project);
                    }}
                  />
                </div>
              </div>

              <div className={styles.inputs}>
                <div className="nx-input-with-action">
                  <Input
                    value={path}
                    id="nexus-hub-project-path"
                    aria-label={t('projects.localPath')}
                    aria-invalid={invalidPath || undefined}
                    aria-describedby={invalidPath ? errorId : undefined}
                    onChange={(next) => {
                      setError('');
                      setPath(next);
                    }}
                    onEnter={() => create()}
                    placeholder={pathPlaceholder}
                    mono
                  />
                  <IconButton
                    label={t('projectManager.browseOS')}
                    onClick={() => void handleBrowseDirectory()}
                  >
                    <FolderOpen size={14} />
                  </IconButton>
                </div>
                <Input
                  value={name}
                  aria-label={t('rail.namePlaceholder')}
                  onChange={setName}
                  onEnter={() => create()}
                  placeholder={t('rail.namePlaceholder')}
                />
              </div>
              {error && (
                <p id={errorId} className={`nx-error-copy ${styles.error}`} role="alert">
                  {invalidPath ? t('projects.invalidLocalPath') : error}
                </p>
              )}
              <Button
                className={styles.submit}
                tone="brand"
                disabled={!path.trim() || busy}
                onClick={() => create()}
              >
                <Plus size={14} />
                {busy ? t('projects.adding') : t('projects.add')}
              </Button>
            </Card>

            {/* Show a truthful, unobtrusive setup assessment before the first project. */}
            <Card className={styles.readiness} data-testid="project-hub-readiness">
              <div className={styles.readinessHeader}>
                <span className={styles.readinessTitle}>
                  {readiness.status === 'ready' ? (
                    <CheckCircle2 size={17} aria-hidden="true" />
                  ) : (
                    <AlertCircle size={17} aria-hidden="true" />
                  )}
                  {t('projects.readinessEnvironment')}
                </span>
                <Button size="sm" tone="ghost" onClick={openGuide}>
                  {t('onboarding.guideCta')}
                </Button>
                <Button
                  size="sm"
                  tone="ghost"
                  disabled={readiness.status === 'checking' || importingSessions}
                  onClick={() => {
                    setSessionImportSummary(null);
                    setSetupError('');
                    void detectEnvironment();
                  }}
                >
                  <RefreshCw size={13} aria-hidden="true" />
                  {t('projects.readinessVerifyAgain')}
                </Button>
              </div>
              <div
                id="nexus-hub-readiness"
                tabIndex={-1}
                role="status"
                aria-live="polite"
                className={styles.readinessMessage}
              >
                <strong>{t(readiness.titleKey, readiness.titleParams)}</strong>
                <p>{t(readiness.descriptionKey)}</p>
              </div>
              {readiness.canImportSessions && (
                <>
                  <p className={styles.readinessMessage}>
                    {t('projects.readinessImportExplanation')}
                  </p>
                  <Button
                    size="sm"
                    tone="brand"
                    disabled={importingSessions || readiness.status === 'checking'}
                    onClick={() => void importHostSessions()}
                  >
                    <RefreshCw size={14} aria-hidden="true" />
                    {importingSessions
                      ? t('projects.readinessImporting')
                      : t('projects.readinessImportButton')}
                  </Button>
                </>
              )}
              {sessionImportSummary && (
                <p role="status" className={styles.readinessMessage}>
                  {t('projects.readinessImportResult', sessionImportSummary)}
                </p>
              )}
              {readiness.status === 'needs-account' && readiness.suggestedProvider && (
                <Button
                  data-hub-account
                  size="sm"
                  tone="brand"
                  onClick={() => setAccountModalOpen(true)}
                >
                  <Plus size={14} aria-hidden="true" />
                  {t('projects.readinessAddAccount', { provider: readiness.suggestedProvider })}
                </Button>
              )}
              {readiness.status === 'needs-login' && (
                <Button
                  size="sm"
                  tone="brand"
                  data-hub-account
                  disabled={loginBusy}
                  onClick={() => void openExistingLogin(readiness.suggestedProvider)}
                >
                  {t('projects.readinessCompleteLogin')}
                </Button>
              )}
              {readiness.status === 'needs-provider' && (
                <div className={styles.installGuides}>
                  <span>{t('projects.readinessOfficialInstall')}</span>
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
              )}
              {setupError && (
                <p role="alert" className={styles.readinessWarning}>
                  {setupError}
                </p>
              )}
              {desktopPrerequisite && (
                <p className={styles.readinessWarning}>
                  {t('projects.readinessDesktopPrerequisite')}
                </p>
              )}
            </Card>

            <div className={styles.tip}>
              <Sparkles size={15} />
              <span>{t('projects.tip')}</span>
            </div>
          </>
        )}
      </main>
      {!readOnly && <HubReadiness.Provider value={detection}>{children}</HubReadiness.Provider>}

      <DirectoryBrowserModal
        open={dirPickerOpen}
        onClose={() => {
          createOnPick.current = false;
          setDirPickerOpen(false);
        }}
        initialPath={path || undefined}
        onSelectPath={pickDirectory}
      />

      <ProjectScanModal
        open={scanModalOpen}
        onClose={() => setScanModalOpen(false)}
        onProjectImported={(proj) => onCreated(proj)}
      />

      <RegisterProviderModal
        isOpen={accountModalOpen}
        initialProvider={readiness.suggestedProvider}
        onClose={() => setAccountModalOpen(false)}
        onRegistered={async (provider, profile) => {
          await detectEnvironment();
          await openExistingLogin(provider, profile);
        }}
      />
      <AccountLoginModal
        account={loginAccount}
        isOpen={Boolean(loginAccount)}
        onClose={() => setLoginAccount(null)}
        onLoginSuccess={detectEnvironment}
      />
    </>
  );
};
