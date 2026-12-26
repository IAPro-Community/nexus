import { useCallback, useEffect, useMemo, useState } from 'react';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { IntelligenceStatus, ProviderAccount } from '../../types';
import { intelligenceCLIProfiles } from './intelligenceProfiles';

const FIELDS = ['mode', 'provider', 'profile', 'base_url', 'model', 'api_key_env'] as const;
const message = (reason: unknown) => (reason instanceof Error ? reason.message : String(reason));

export type ProbeResult = { ok: boolean; detail: string };

/** Stored choice, the draft being edited and the real connection test. */
export function useIntelligence() {
  const [stored, setStored] = useState<IntelligenceStatus | null>(null);
  const [draft, setDraft] = useState<IntelligenceStatus>({ mode: 'OFF', available: false });
  const [accounts, setAccounts] = useState<ProviderAccount[]>([]);
  const [busy, setBusy] = useState<'' | 'saving' | 'testing'>('');
  const [error, setError] = useState('');
  const [probe, setProbe] = useState<ProbeResult | null>(null);

  const apply = (next: IntelligenceStatus) => {
    setStored(next);
    setDraft(next);
    setProbe(null);
  };

  const load = useCallback(async () => {
    setError('');
    try {
      const [status, resources] = await Promise.all([
        nexus.getIntelligence(),
        nexus.listResources(),
      ]);
      apply(status);
      setAccounts(asArray(resources.accounts));
    } catch (reason) {
      setError(message(reason));
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const changed =
    stored !== null && FIELDS.some((field) => (draft[field] || '') !== (stored[field] || ''));

  const save = async () => {
    setBusy('saving');
    setError('');
    try {
      const { mode, provider, profile, base_url, model, api_key_env } = draft;
      apply(
        await nexus.updateIntelligence({ mode, provider, profile, base_url, model, api_key_env }),
      );
    } catch (reason) {
      setError(message(reason));
    } finally {
      setBusy('');
    }
  };

  const test = async () => {
    setBusy('testing');
    setProbe(null);
    try {
      await nexus.probeIntelligence();
      setProbe({ ok: true, detail: '' });
    } catch (reason) {
      setProbe({ ok: false, detail: message(reason) });
    } finally {
      setBusy('');
    }
  };

  const profiles = useMemo(() => intelligenceCLIProfiles(accounts, draft), [accounts, draft]);
  const edit = (patch: Partial<IntelligenceStatus>) =>
    setDraft((current) => ({ ...current, ...patch }));

  return { stored, draft, profiles, busy, error, probe, changed, edit, load, save, test };
}
