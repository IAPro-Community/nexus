import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { startDirectSession } from '../../features/work/directSessionLifecycle';
import {
  buildDirectAgentName,
  eligibleDirectResources,
} from '../../features/work/directSessionModel';
import { providerLoginCommand } from '../../lib/providerLoginCommand';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { Agent, Project, ProviderAccount, ProviderInfo } from '../../types';
import type { OnboardingStep } from './onboardingGuideModel';

const POLL_MS = 4000;
const GIVE_UP_MS = 15 * 60_000;

/** What a terminal the guide opened is expected to achieve. */
type Pending = { id: string; goal: 'installed' | 'signedIn' };

export type OnboardingHost = {
  project: Project;
  refreshAgents: () => Promise<void>;
  onTerminal: (runtimeId: string, title: string) => void;
  onAgent: (agent: Agent) => void;
  onClose: () => void;
  /** Brings the guide back once the terminal did its job. */
  onResume: (step: OnboardingStep) => void;
};

const accountsOf = async (providerId: string) =>
  asArray<ProviderAccount>((await nexus.listResources()).accounts).filter(
    (account) => account.provider === providerId,
  );

export function useOnboardingActions(host: OnboardingHost) {
  const { project, refreshAgents, onTerminal, onAgent, onClose, onResume } = host;
  const { t } = useTranslation();
  const [pending, setPending] = useState<Pending | null>(null);

  useEffect(() => {
    if (!pending) return;
    let stopped = false;
    let timer: ReturnType<typeof setTimeout>;
    const deadline = Date.now() + GIVE_UP_MS;
    const check = async () => {
      const list = asArray<ProviderInfo>(await nexus.listProviderInstallations().catch(() => null));
      if (stopped) return;
      const found = list.find((provider) => provider.id === pending.id);
      const done =
        pending.goal === 'installed'
          ? found?.installed
          : found?.registration_state === 'REGISTERED_AUTHENTICATED';
      if (done) {
        setPending(null);
        onResume(pending.goal === 'installed' ? 'ai' : 'open');
      } else if (Date.now() < deadline) {
        timer = setTimeout(() => void check(), POLL_MS);
      }
    };
    timer = setTimeout(() => void check(), POLL_MS);
    return () => {
      stopped = true;
      clearTimeout(timer);
    };
  }, [pending, onResume]);

  const watchTerminal = (runtimeId: string, title: string, next: Pending, notice: string) => {
    onTerminal(runtimeId, title);
    setPending(next);
    onClose();
    toast.info(notice);
  };

  const install = async (providerId: string) => {
    const { runtime } = await nexus.installProvider(providerId, project.id);
    watchTerminal(
      runtime.runtime_id,
      t('onboarding.terminal.install'),
      { id: providerId, goal: 'installed' },
      t('onboarding.installStarted'),
    );
  };

  const signIn = async (providerId: string) => {
    const accounts = await accountsOf(providerId);
    let profile = (accounts.find((account) => !account.authenticated) || accounts[0])?.profile;
    if (!profile) {
      const created = await nexus.registerProvider(providerId, providerId);
      profile = providerId;
      // The new profile can inherit a login already made on this computer.
      if (created.state === 'REGISTERED_AUTHENTICATED') {
        onResume('open');
        return;
      }
    }
    const { runtime } = await nexus.startProjectShell(project.id, {
      startup_command: providerLoginCommand(providerId, profile),
    });
    watchTerminal(
      runtime.runtime_id,
      t('onboarding.terminal.signIn'),
      { id: providerId, goal: 'signedIn' },
      t('onboarding.signInStarted'),
    );
  };

  const openAI = async (providerId: string) => {
    const account = eligibleDirectResources(await accountsOf(providerId))[0];
    if (!account) throw new Error(t('onboarding.open.noAccount'));
    const agent = await startDirectSession(nexus, {
      projectId: project.id,
      name: buildDirectAgentName('', providerId, t('directSession.untitled')),
      provider: providerId,
      profile: account.profile,
      workspace: project.canonical_path || undefined,
    });
    if (!agent) return;
    await refreshAgents();
    onClose();
    onAgent(agent);
  };

  return { install, signIn, openAI };
}
