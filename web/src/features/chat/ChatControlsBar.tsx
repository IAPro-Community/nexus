import React, { useState, useId } from 'react';
import { SlidersHorizontal } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, Input, Select } from '../../design-system';
import type { WorkspaceChatResolvedResource } from '../../nexus/api';
import { asArray } from '../../lib/safeArray';
import { useCompactViewport } from '../../shared/useCompactViewport';
import type { AccountGlance } from '../usage/accountGlance';
import { useQuotaText } from '../usage/useQuotaText';
import type { ProviderChoice } from './ChatThread';
import styles from './ChatControlsBar.module.scss';

export type ChatAccountOption = {
  provider: string;
  profile: string;
  label: string;
  /** What is left of the account's limits, when somebody measured it. */
  quota?: AccountGlance;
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
  /** The external Maestro classifies each message before the agent gets it. */
  viaMaestro?: boolean;
  onMaestro?: (on: boolean) => void;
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
  viaMaestro = false,
  onMaestro,
}) => {
  const { t } = useTranslation();
  const modelListId = useId();
  const quotaText = useQuotaText();
  // On a phone the message comes first; the choices are one tap away.
  const phone = useCompactViewport();
  const [open, setOpen] = useState(false);
  const showControls = !phone || open;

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

  // Still shown when it was turned on before, so it can be turned off.
  const offersMaestro = Boolean(onMaestro && (resolved?.maestro || viaMaestro));
  const maestroMissing = viaMaestro && resolved !== null && resolved.maestro !== 'ready';

  const blocked = !activeLabel && resolved?.eligible === false;
  const usable = blocked
    ? asArray<{ provider: string; profile: string }>(resolved?.alternatives)
    : [];
  // Nothing failed yet: the person only has to pick one.
  const toChoose = usable.length > 0 && !provider && !profile;
  const reason = !blocked
    ? ''
    : /answer in safe mode/.test(resolved?.reason ?? '')
      ? t('workspaceChat.reasonSafeMode')
      : /cannot change files from the chat/.test(resolved?.reason ?? '')
        ? t('workspaceChat.reasonNoWrite')
        : /read_only_review/.test(resolved?.reason ?? '')
          ? t('workspaceChat.reasonReadOnly')
          : /quota unknown/i.test(resolved?.reason ?? '') && !profile
            ? t(
                usable.length > 0
                  ? 'workspaceChat.reasonQuotaUnknown'
                  : 'workspaceChat.reasonNoAccount',
              )
            : resolved?.reason || '';
  const account = resolved?.eligible
    ? accounts.find(
        (item) =>
          item.provider.toLowerCase() === resolved.provider?.toLowerCase() &&
          item.profile === resolved.profile,
      )
    : undefined;

  return (
    <div className={styles.controls} data-chat-controls="v1">
      {phone ? (
        <Button
          size="sm"
          className={styles.toggle}
          aria-expanded={open}
          onClick={() => setOpen(!open)}
        >
          <SlidersHorizontal size={15} aria-hidden="true" />
          {t(open ? 'workspaceChat.hideControls' : 'workspaceChat.showControls')}
        </Button>
      ) : null}
      {showControls ? (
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
          <datalist id={modelListId}>
            {asArray<string>(resolved?.models).map((name) => (
              <option key={name} value={name} />
            ))}
          </datalist>
          <Input
            list={modelListId}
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
          {offersMaestro ? (
            <Select
              value={viaMaestro ? 'maestro' : 'direct'}
              disabled={disabled}
              onChange={(value) => onMaestro?.(value === 'maestro')}
              aria-label={t('workspaceChat.maestroStep')}
              options={[
                { value: 'direct', label: t('workspaceChat.maestroOff') },
                { value: 'maestro', label: t('workspaceChat.maestroOn') },
              ]}
            />
          ) : null}
        </div>
      ) : null}
      <div className={styles.meta}>
        <span
          className={styles.resolved}
          data-chat-resolved-account
          data-eligible={activeLabel || resolved?.eligible !== false ? 'true' : 'false'}
          data-choose={toChoose || undefined}
          title={resolved?.reason || undefined}
        >
          {toChoose ? t('workspaceChat.accountToChoose') : resolvedText}
        </span>
        {reason && (showControls || blocked) ? <span data-chat-reason>{reason}</span> : null}
        {usable.length > 0 ? (
          <span className={styles.usable} data-chat-alternatives>
            {usable.map((option) => (
              <Button
                key={`${option.provider}/${option.profile}`}
                size="sm"
                disabled={disabled}
                onClick={() => onAccount(option.profile, option.provider)}
              >
                {t('workspaceChat.useAccount', {
                  account: `${providers.find(({ value }) => value === option.provider)?.label ?? option.provider} · ${option.profile}`,
                })}
              </Button>
            ))}
          </span>
        ) : null}
        {account && !activeLabel ? (
          <span data-chat-quota>
            {t('workspaceChat.quota', { quota: quotaText(account.quota) })}
          </span>
        ) : null}
        {viaMaestro ? (
          <span data-chat-maestro={maestroMissing ? 'missing' : 'on'}>
            {t(maestroMissing ? 'workspaceChat.maestroMissing' : 'workspaceChat.maestroHint')}
          </span>
        ) : null}
        {showControls || mode === 'YOLO' ? (
          <span className={styles.consequence} data-chat-mode-consequence data-mode={mode}>
            {t(
              mode === 'YOLO'
                ? 'workspaceChat.executionYoloConsequence'
                : 'workspaceChat.executionSafeConsequence',
            )}
          </span>
        ) : null}
      </div>
    </div>
  );
};
