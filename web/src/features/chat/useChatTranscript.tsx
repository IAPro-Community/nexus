import React, { useCallback, useMemo, type RefObject } from 'react';
import { useTranslation } from 'react-i18next';
import type { WorkspaceChatTurn } from '../../nexus/api';
import type { ProviderChoice } from './ChatThread';
import { ChatTurnFiles } from './ChatTurnFiles';
import { filesByTurn, turnsToEvents } from './chatTurns';

/** What the conversation shows: its turns, and the message still on its way. */
export function useChatTranscript({
  projectId,
  sessionId,
  turns,
  pending,
  providers,
}: {
  projectId: string;
  sessionId: RefObject<string>;
  turns: WorkspaceChatTurn[];
  pending: string;
  providers: ProviderChoice[];
}) {
  const { t } = useTranslation();
  const events = useMemo(() => {
    const name = (id: string) => providers.find(({ value }) => value === id)?.label ?? id;
    const known = turnsToEvents(turns, t, name);
    return pending
      ? [
          ...known,
          {
            id: 'pending',
            sessionId: sessionId.current ?? '',
            sequence: Number.MAX_SAFE_INTEGER,
            kind: 'user' as const,
            content: pending,
            createdAt: new Date().toISOString(),
          },
        ]
      : known;
  }, [turns, pending, providers, sessionId, t]);
  const sentFiles = useMemo(() => filesByTurn(turns), [turns]);
  const messageExtra = useCallback(
    (id: string) => {
      const files = sentFiles.get(id);
      return files ? <ChatTurnFiles projectId={projectId} files={files} /> : null;
    },
    [projectId, sentFiles],
  );
  return { events, messageExtra };
}
