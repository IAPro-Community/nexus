import { useCallback, useEffect, useState } from 'react';
import { nexus } from '../../nexus/api';
import { invalidateVoiceSettingsCache } from './VoiceCaptureButton';
import type { VoiceProviderUpdate, VoiceProviderView, VoiceSettingsView } from './voiceModel';

export type KeyEdit = { value: string; remove: boolean };

const message = (reason: unknown) => (reason instanceof Error ? reason.message : String(reason));
const inOrder = (providers?: VoiceProviderView[] | null) =>
  [...(providers || [])].sort((a, b) => a.priority - b.priority);

/** Draft of the voice preferences. Keys are write-only: the server never returns one. */
export function useVoiceSettings() {
  const [draft, setDraft] = useState<VoiceSettingsView | null>(null);
  const [keys, setKeys] = useState<Record<string, KeyEdit>>({});
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);
  const [error, setError] = useState('');

  const load = useCallback(async () => {
    setError('');
    try {
      setDraft(await nexus.getVoiceSettings());
    } catch (reason) {
      setError(message(reason));
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const edit = (patch: Partial<VoiceSettingsView>) => {
    setSaved(false);
    setDraft((current) => (current ? { ...current, ...patch } : current));
  };
  const providers = inOrder(draft?.providers);

  const editProvider = (id: string, patch: Partial<VoiceProviderView>) =>
    edit({ providers: providers.map((item) => (item.id === id ? { ...item, ...patch } : item)) });

  const moveProvider = (id: string, delta: -1 | 1) => {
    const index = providers.findIndex((item) => item.id === id);
    const target = index + delta;
    if (index < 0 || target < 0 || target >= providers.length) return;
    const next = [...providers];
    [next[index], next[target]] = [next[target], next[index]];
    edit({ providers: next.map((item, position) => ({ ...item, priority: position + 1 })) });
  };

  const editKey = (id: string, patch: Partial<KeyEdit>) => {
    setSaved(false);
    setKeys((current) => ({
      ...current,
      [id]: { ...(current[id] ?? { value: '', remove: false }), ...patch },
    }));
  };

  const save = async () => {
    if (!draft) return;
    setSaving(true);
    setSaved(false);
    setError('');
    try {
      const { version: _version, providers: _providers, ...general } = draft;
      const next = await nexus.putVoiceSettings({
        ...general,
        providers: providers.map((provider, index) => {
          const {
            has_api_key: _hasApiKey,
            configured: _configured,
            usage: _usage,
            ...config
          } = provider;
          return {
            ...config,
            priority: index + 1,
            api_key: keys[provider.id]?.value.trim() || undefined,
            clear_api_key: Boolean(keys[provider.id]?.remove),
          } satisfies VoiceProviderUpdate;
        }),
      });
      setDraft(next);
      setKeys({});
      setSaved(true);
      invalidateVoiceSettingsCache();
      window.dispatchEvent(new CustomEvent('nexus:voice-settings'));
    } catch (reason) {
      setError(message(reason));
    } finally {
      setSaving(false);
    }
  };

  return {
    draft,
    providers,
    keys,
    saving,
    saved,
    error,
    edit,
    editProvider,
    moveProvider,
    editKey,
    load,
    save,
  };
}
