import { useCallback, useEffect, useRef, useState, type RefObject } from 'react';
import { nexus, type WorkspaceChatResolvedResource } from '../../nexus/api';
import type { ProviderChoice } from './ChatThread';

const namesProvider = (text: string, providers: ProviderChoice[]) => {
  const words = text.toLowerCase().split(/[^\p{L}\p{N}]+/u);
  return providers.some(({ value, label }) =>
    [value, label].some((name) => words.includes(name.toLowerCase())),
  );
};

/**
 * The account that will run the next message, asked of the computer with the
 * same choices, and with the words when they name a provider.
 */
export function useChatAccountPreview({
  projectId,
  sessionId,
  provider,
  profile,
  model,
  mode,
  providers,
  busy,
}: {
  projectId: string;
  sessionId: RefObject<string>;
  provider: string;
  profile: string;
  model: string;
  mode: 'SAFE' | 'YOLO';
  providers: ProviderChoice[];
  /** Asked again after each answer: an account may have reached its limit. */
  busy: boolean;
}) {
  const [resolved, setResolved] = useState<WorkspaceChatResolvedResource | null>(null);
  const [named, setNamed] = useState('');
  const known = useRef(providers);
  known.current = providers;

  useEffect(() => {
    if (!nexus.resolveWorkspaceChatResource) return;
    let active = true;
    const timer = window.setTimeout(
      () => {
        void nexus
          .resolveWorkspaceChatResource(projectId, sessionId.current ?? '', {
            provider,
            profile,
            model,
            execution_mode: mode,
            ...(named ? { content: named } : {}),
          })
          .then((result) => {
            if (active && result) setResolved(result);
          })
          .catch(() => {
            if (active) setResolved(null);
          });
      },
      named ? 600 : 150,
    );
    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [projectId, sessionId, provider, profile, model, mode, named, busy]);

  const onText = useCallback((text: string) => {
    setNamed(namesProvider(text, known.current) ? text : '');
  }, []);

  return { resolved, onText };
}
