import React from 'react';
import { useTranslation } from 'react-i18next';
import { Input, Select } from '../../design-system';
import type { WorkspaceChatResolvedResource } from '../../nexus/api';
import type { ProviderChoice } from './ChatThread';
import styles from './ChatControlsBar.module.scss';

export type ChatAccountOption = {
  provider: string;
  profile: string;
  label: string;
  availability?: string;
};

export interface ChatControlsBarProps {
  providers: ProviderChoice[];
  accounts: ChatAccountOption[];
  provider: string;
  profile: string;
  model: string;
  mode: 'SAFE' | 'YOLO';
  resolved: WorkspaceChatResolvedResource | null;
  activeLabel?: string;
  disabled?: boolean;
  onProvider: (provider: string) => void;
  onAccount: (profile: string, provider: string) => void;
  onModel: (model: string) => void;
  /** The typed model is final: worth saving. */
  onModelDone: () => void;
  onMode: (mode: 'SAFE' | 'YOLO') => void;
}

/**
 * Per-conversation execution controls: provider, account profile, optional
 * model override, SAFE/YOLO mode with plain-language consequences, and the
 * exact account that will execute (or is executing) this turn.
 */
export const ChatControlsBar: React.FC<ChatControlsBarProps> = ({
  providers,
  accounts,
  provider,
  profile,
  model,
  mode,
  resolved,
  activeLabel,
  disabled = false,
  onProvider,
  onAccount,
  onModel,
  onModelDone,
  onMode,
}) => {
  const { t } = useTranslation();

  const matchingAccounts = accounts.filter(
    (account) => !provider || account.provider.toLowerCase() === provider.toLowerCase(),
  );
  // Two agents can have accounts with the same name.
  const valueOf = (account: ChatAccountOption) =>
    provider ? account.profile : `${account.provider}/${account.profile}`;
  const accountOptions = [
    { value: '', label: t('workspaceChat.accountAuto') },
    ...matchingAccounts.map((account) => ({
      value: valueOf(account),
      label: provider ? account.profile : `${account.provider} · ${account.profile}`,
    })),
  ];
  if (profile && !accountOptions.some((option) => option.value === profile)) {
    accountOptions.push({ value: profile, label: profile });
  }

  const resolvedText = activeLabel
    ? t('workspaceChat.runningAccount', { account: activeLabel })
    : resolved
      ? resolved.eligible
        ? t('workspaceChat.resolvedAccount', {
            account:
              resolved.display_name ||
              (resolved.profile
                ? `${resolved.provider} · ${resolved.profile}`
                : resolved.provider || t('workspaceChat.accountUnknown')),
          })
        : t('workspaceChat.resolvedIneligible', {
            account: resolved.provider
              ? resolved.profile
                ? `${resolved.provider} · ${resolved.profile}`
                : resolved.provider
              : t('workspaceChat.accountUnknown'),
          })
      : provider
        ? t('workspaceChat.resolvedAccount', {
            account: profile ? `${provider} · ${profile}` : provider,
          })
        : t('workspaceChat.resolvedPending');

  return (
    <div className={styles.controls} data-chat-controls="v1">
      <div className={styles.row}>
        <Select
          value={provider}
          disabled={disabled}
          onChange={onProvider}
          aria-label={t('workspaceChat.providerPreference')}
          options={[{ value: '', label: t('workspaceChat.providerAuto') }, ...providers]}
        />
        <Select
          value={profile}
          disabled={disabled}
          onChange={(value) => {
            const account = matchingAccounts.find((item) => valueOf(item) === value);
            onAccount(account?.profile ?? '', account?.provider ?? provider);
          }}
          aria-label={t('workspaceChat.accountPreference')}
          options={accountOptions}
        />
        <Input
          value={model}
          disabled={disabled}
          maxLength={120}
          aria-label={t('workspaceChat.modelPreference')}
          placeholder={t('workspaceChat.modelAuto')}
          onChange={onModel}
          onBlur={onModelDone}
        />
        <Select
          value={mode}
          disabled={disabled}
          onChange={(value) => onMode(value === 'YOLO' ? 'YOLO' : 'SAFE')}
          aria-label={t('workspaceChat.executionMode')}
          options={[
            { value: 'SAFE', label: t('workspaceChat.executionSafe') },
            { value: 'YOLO', label: t('workspaceChat.executionYolo') },
          ]}
        />
      </div>
      <div className={styles.meta}>
        <span
          className={styles.resolved}
          data-chat-resolved-account
          data-eligible={activeLabel || resolved?.eligible !== false ? 'true' : 'false'}
          title={resolved?.reason || undefined}
        >
          {resolvedText}
        </span>
        <span className={styles.consequence} data-chat-mode-consequence data-mode={mode}>
          {t(
            mode === 'YOLO'
              ? 'workspaceChat.executionYoloConsequence'
              : 'workspaceChat.executionSafeConsequence',
          )}
        </span>
      </div>
    </div>
  );
};
