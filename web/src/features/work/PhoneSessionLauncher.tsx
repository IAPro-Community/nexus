import React, { useEffect, useRef, useState } from 'react';
import { MessageSquarePlus, Play } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, Dialog, InlineAlert, Input, Select } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { Agent, Project } from '../../types';
import { VoiceCaptureButton } from '../voice/VoiceCaptureButton';
import { DirectSessionSetupError, startDirectSession } from './directSessionLifecycle';
import {
  buildDirectAgentName,
  directAccountTitle,
  directQuotaDisplay,
  directSchedulerContext,
  eligibleDirectResources,
  recommendedDirectAccountId,
  type DirectResourceLike,
} from './directSessionModel';
import {
  initialAccountId,
  lastPhoneSessionChoice,
  rememberPhoneSessionChoice,
} from './phoneSessionChoice';
import styles from './PhoneSessionLauncher.module.scss';

type Account = DirectResourceLike & {
  provider: string;
  profile: string;
  display_name?: string;
};

const MODEL_ID = /^[\w./:+-]{1,128}$/;

/** Names the provider only when the title of the account does not. */
const accountLabel = (account: Account) => {
  const title = directAccountTitle(account);
  return title.toLowerCase().includes(account.provider.toLowerCase())
    ? title
    : `${title}, ${account.provider}`;
};

/** Starting an agent from a phone: where, with which account, to do what. */
export const PhoneSessionLauncher: React.FC<{
  project: Project;
  projects: Project[];
  onClose: () => void;
  onStarted: (agent: Agent, projectId: string, prompt: string) => Promise<void>;
  /** The complete form, with specialties and execution targets. */
  onMoreOptions: () => void;
  /** Talking needs no agent: a conversation in the chosen project. */
  onChat: (projectId: string, text: string) => void;
}> = ({ project, projects, onClose, onStarted, onMoreOptions, onChat }) => {
  const { t } = useTranslation();
  const [last] = useState(lastPhoneSessionChoice);
  const [projectId, setProjectId] = useState(() =>
    projects.some((entry) => entry.id === last.projectId) ? last.projectId : project.id,
  );
  const [accounts, setAccounts] = useState<Account[] | null>(null);
  const [accountId, setAccountId] = useState('');
  const [model, setModel] = useState('');
  const [prompt, setPrompt] = useState('');
  const [starting, setStarting] = useState(false);
  const [error, setError] = useState('');
  // An agent that may be running must not be created a second time.
  const [uncertain, setUncertain] = useState(false);
  const busy = useRef(false);
  // A suggestion follows the project; a choice made by hand stays.
  const manualChoice = useRef(false);
  const target = projects.find((entry) => entry.id === projectId) ?? project;
  const policy = target.resource_policy;

  useEffect(() => {
    let active = true;
    const context = directSchedulerContext(policy);
    void Promise.allSettled([
      nexus.listResources(),
      nexus.recommendResources(
        {
          task_kind: 'coding',
          role: 'implementer',
          ...(context.preferProvider ? { prefer_provider: context.preferProvider } : {}),
          source: 'direct_session_launcher',
        },
        context.policy,
        target.canonical_path,
      ),
    ]).then(([resources, ranking]) => {
      if (!active) return;
      if (resources.status !== 'fulfilled') {
        setAccounts([]);
        setError(String(resources.reason));
        return;
      }
      const eligible = eligibleDirectResources(asArray<Account>(resources.value.accounts));
      const suggested = recommendedDirectAccountId(
        eligible,
        ranking.status === 'fulfilled' ? ranking.value : null,
      );
      setAccounts(eligible);
      setAccountId((current) =>
        manualChoice.current && eligible.some((entry) => entry.id === current)
          ? current
          : initialAccountId(
              eligible,
              last.projectId === target.id ? last.accountId : '',
              suggested,
            ),
      );
    });
    return () => {
      active = false;
    };
  }, [last.accountId, last.projectId, policy, target.id, target.canonical_path]);

  const account = accounts?.find((entry) => entry.id === accountId);
  const modelValid = !model.trim() || MODEL_ID.test(model.trim());

  const start = async () => {
    if (busy.current || uncertain || !account || !modelValid) return;
    busy.current = true;
    setStarting(true);
    setError('');
    let created: Agent | null = null;
    try {
      created = await startDirectSession(nexus, {
        projectId: target.id,
        name: buildDirectAgentName(prompt, account.provider, t('directSession.untitled')),
        provider: account.provider,
        profile: account.profile,
        model: model.trim() || undefined,
        workspace: target.canonical_path || undefined,
      });
      if (!created) return;
      rememberPhoneSessionChoice({ projectId: target.id, accountId: account.id });
      await onStarted(created, target.id, prompt.trim());
      onClose();
    } catch (reason) {
      const message = reason instanceof Error ? reason.message : String(reason);
      if (created) {
        setUncertain(true);
        setError(t('directSession.startedButNotOpened', { message, agentId: created.id }));
      } else if (reason instanceof DirectSessionSetupError && reason.recovery !== 'deleted') {
        setUncertain(true);
        setError(t('directSession.recoverableStartError', { message, agentId: reason.agentId }));
      } else setError(message);
    } finally {
      busy.current = false;
      setStarting(false);
    }
  };

  return (
    <Dialog
      open
      full
      title={t('mobile.start.title')}
      onClose={() => {
        if (!starting) onClose();
      }}
    >
      <form
        className={styles.form}
        onSubmit={(event) => {
          event.preventDefault();
          void start();
        }}
      >
        <label>
          <span>{t('mobile.start.project')}</span>
          <Select
            value={target.id}
            onChange={setProjectId}
            options={(projects.length ? projects : [project]).map((entry) => ({
              value: entry.id,
              label: entry.name,
            }))}
          />
        </label>
        <Button
          data-tour="mobile-new-chat"
          onClick={() => onChat(target.id, prompt.trim())}
          disabled={starting}
        >
          <MessageSquarePlus size={18} aria-hidden="true" /> {t('mobile.start.chatInstead')}
        </Button>
        <label>
          <span>{t('mobile.start.account')}</span>
          <Select
            value={accountId}
            onChange={(value) => {
              manualChoice.current = true;
              setAccountId(value);
            }}
            options={[
              ...(accountId
                ? []
                : [
                    {
                      value: '',
                      label: t(accounts ? 'mobile.start.choose' : 'mobile.start.loading'),
                    },
                  ]),
              ...(accounts ?? []).map((entry) => {
                const quota = directQuotaDisplay(entry);
                return {
                  value: entry.id,
                  label: [accountLabel(entry), quota].filter(Boolean).join(' · '),
                };
              }),
            ]}
          />
        </label>
        {accounts?.length === 0 && !error ? (
          <InlineAlert tone="warning">{t('mobile.start.noAccount')}</InlineAlert>
        ) : null}
        <div className={styles.prompt}>
          <label htmlFor="phone-session-prompt">{t('mobile.start.prompt')}</label>
          <VoiceCaptureButton
            context="terminal"
            onTranscript={(text) =>
              setPrompt((current) => (current.trim() ? `${current.trimEnd()} ${text}` : text))
            }
          />
          <textarea
            id="phone-session-prompt"
            rows={5}
            value={prompt}
            autoCapitalize="sentences"
            aria-describedby="phone-session-prompt-hint"
            onChange={(event) => setPrompt(event.target.value)}
          />
          <small id="phone-session-prompt-hint">{t('mobile.start.promptHint')}</small>
        </div>
        <details>
          <summary>{t('agents.advancedTitle')}</summary>
          <label>
            <span>{t('directSession.modelOverride')}</span>
            <Input
              value={model}
              onChange={setModel}
              placeholder={t('directSession.providerDefaultModel')}
              aria-label={t('directSession.modelOverride')}
            />
          </label>
          <Button onClick={onMoreOptions} disabled={starting}>
            {t('mobile.start.more')}
          </Button>
        </details>
        {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
        <Button
          type="submit"
          tone="brand"
          disabled={starting || uncertain || !account || !modelValid}
        >
          <Play size={18} aria-hidden="true" />
          {t(starting ? 'mobile.start.starting' : 'mobile.start.submit')}
        </Button>
      </form>
    </Dialog>
  );
};
