import React, { useCallback, useEffect, useState } from 'react';
import { Copy } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { api } from '../../api';
import { Button, Dialog, IconButton, InlineAlert, Select, Spinner } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { agentLabel } from '../../shared/runtimeAgent';
import type { TypedAgentAccount, TypedAgentOffer } from '../../types';
import { useSessionMove } from './sessionMove';
import styles from './UseNexusAccountDialog.module.scss';

/**
 * Continues a typed agent's conversation with a Nexus account. Nothing happens
 * before the person confirms the exact command shown here.
 */
export const UseNexusAccountDialog: React.FC<{
  runtimeId: string;
  provider: string;
  onClose: () => void;
  onDone: () => void | Promise<void>;
}> = ({ runtimeId, provider, onClose, onDone }) => {
  const { t } = useTranslation();
  const [offer, setOffer] = useState<TypedAgentOffer | null>(null);
  const [failed, setFailed] = useState('');
  const [chosen, setChosen] = useState('');
  const [back, setBack] = useState<string | null>(null);

  const load = useCallback(async () => {
    setFailed('');
    try {
      const next = await api.typedAgent(runtimeId);
      const accounts = asArray<TypedAgentAccount>(next.accounts);
      setOffer(next);
      setChosen(
        (current) =>
          (
            accounts.find((item) => item.profile_id === current) ??
            accounts.find((item) => item.suggested) ??
            accounts[0]
          )?.profile_id ?? '',
      );
    } catch (cause) {
      setOffer(null);
      setFailed(cause instanceof Error ? cause.message : String(cause));
    }
  }, [runtimeId]);
  useEffect(() => void load(), [load]);

  const { busy, error, run } = useSessionMove(onDone);
  const accounts = asArray<TypedAgentAccount>(offer?.accounts);
  const account = accounts.find((item) => item.profile_id === chosen);
  const dropped = asArray<string>(offer?.dropped);
  const blocked = offer?.blocked ? t(`apiErrors.${offer.blocked}`) : '';
  const agent = agentLabel(provider);

  const copy = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      toast.success(t('typedAgent.copied'));
    } catch {
      toast.error(t('typedAgent.notCopied'));
    }
  };
  const command = (text: string, label: string) => (
    <div className={styles.command}>
      <code aria-label={label}>
        {text.split(' ').map((word, index) => (
          // Broken between words, never inside an option.
          <React.Fragment key={index}>
            {index > 0 ? ' ' : null}
            <span>{word}</span>
          </React.Fragment>
        ))}
      </code>
      <IconButton label={t('typedAgent.copy')} onClick={() => void copy(text)}>
        <Copy size={14} aria-hidden="true" />
      </IconButton>
    </div>
  );

  return (
    <Dialog open onClose={onClose} title={t('typedAgent.title', { agent })}>
      <div className={styles.body}>
        {back !== null ? (
          <>
            <InlineAlert tone="success">{t('typedAgent.sent', { account: chosen })}</InlineAlert>
            {back ? (
              <>
                <p className={styles.hint}>{t('typedAgent.backHint')}</p>
                {command(back, t('typedAgent.backCommand'))}
              </>
            ) : null}
          </>
        ) : !offer && !failed ? (
          <Spinner label={t('typedAgent.loading')} />
        ) : failed ? (
          <InlineAlert tone="danger">{failed}</InlineAlert>
        ) : accounts.length === 0 ? (
          <InlineAlert tone="warning">{t('typedAgent.noAccount', { agent })}</InlineAlert>
        ) : blocked && !account?.command ? (
          <InlineAlert tone="warning">{blocked}</InlineAlert>
        ) : (
          <>
            <p className={styles.hint}>{t('typedAgent.hint', { agent })}</p>
            <Select
              label={t('sessions.account')}
              value={chosen}
              onChange={setChosen}
              disabled={busy}
              options={accounts.map((item) => ({
                value: item.profile_id,
                label: item.same_as_computer
                  ? t('typedAgent.sameAccount', { account: item.profile_id })
                  : item.profile_id,
              }))}
            />
            {account?.command ? command(account.command, t('typedAgent.command')) : null}
            {dropped.length > 0 ? (
              <p className={styles.hint}>
                {t('typedAgent.dropped', { options: dropped.join(', ') })}
              </p>
            ) : null}
            {blocked ? <InlineAlert tone="warning">{blocked}</InlineAlert> : null}
            {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
          </>
        )}
        <div className="nx-dialog-actions">
          <Button onClick={onClose}>
            {back !== null ? t('common.close') : t('common.cancel')}
          </Button>
          {back !== null ? null : failed || blocked || error ? (
            <Button disabled={busy} onClick={() => void load()}>
              {t('typedAgent.checkAgain')}
            </Button>
          ) : null}
          {back === null && offer && !blocked && accounts.length > 0 ? (
            <Button
              tone="brand"
              disabled={busy || !account?.command}
              onClick={() =>
                void run(async () => {
                  const done = await api.switchTypedAgent(runtimeId, {
                    profile_id: chosen,
                    provider_session_id: offer.provider_session_id ?? '',
                    started_at: offer.started_at,
                  });
                  setBack(done.return_command ?? '');
                })
              }
            >
              {busy ? t('typedAgent.switching') : t('typedAgent.confirm')}
            </Button>
          ) : null}
        </div>
      </div>
    </Dialog>
  );
};
