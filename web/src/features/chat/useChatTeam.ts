import { useCallback, useEffect, useRef, useState } from 'react';
import {
  nexus,
  type WorkspaceChatPromotion,
  type WorkspaceChatPromotionProposal,
} from '../../nexus/api';

const POLL_MS = 1500;
const OVER = ['COMPLETED', 'PARTIAL', 'FAILED', 'CANCELED'];
const storageKey = (sessionId: string) => `nexus:chat:team:${sessionId}`;
const messageOf = (cause: unknown) => (cause instanceof Error ? cause.message : String(cause));

function remember(sessionId: string, promotionId: string) {
  try {
    if (promotionId) window.sessionStorage.setItem(storageKey(sessionId), promotionId);
    else window.sessionStorage.removeItem(storageKey(sessionId));
  } catch {
    /* Without storage the team is only followed while this conversation is open. */
  }
}

function recall(sessionId: string) {
  try {
    return window.sessionStorage.getItem(storageKey(sessionId)) || '';
  } catch {
    return '';
  }
}

export const isTeamOver = (promotion: WorkspaceChatPromotion) =>
  OVER.includes(promotion.status.toUpperCase());

/**
 * A team is proposed, approved or declined by the person, then followed by the
 * state the server records. Nothing runs before the approval.
 */
export function useChatTeam({
  projectId,
  sessionId,
  ensureSession,
  reload,
}: {
  projectId: string;
  sessionId: string;
  ensureSession: (text: string) => Promise<string>;
  reload: (sessionId: string) => Promise<void>;
}) {
  const [promotion, setPromotion] = useState<WorkspaceChatPromotion | null>(null);
  const [facts, setFacts] = useState<Pick<WorkspaceChatPromotionProposal, 'limits' | 'cost'>>({});
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [unsentText, setUnsentText] = useState('');
  const request = useRef<{ text: string; key: string; stored: boolean } | null>(null);
  const reloadRef = useRef(reload);
  reloadRef.current = reload;

  const during = useCallback(async (work: () => Promise<void>) => {
    setError('');
    setBusy(true);
    try {
      await work();
      return true;
    } catch (cause) {
      setError(messageOf(cause));
      return false;
    } finally {
      setBusy(false);
    }
  }, []);

  // Coming back to the conversation finds its team again.
  const opened = useRef(sessionId);
  useEffect(() => {
    const id = opened.current ? recall(opened.current) : '';
    if (!id) return undefined;
    let current = true;
    nexus
      .getWorkspaceChatTeamPromotion(projectId, opened.current, id)
      .then((found) => current && setPromotion(found))
      .catch(() => undefined);
    return () => {
      current = false;
    };
  }, [projectId]);

  const watching = promotion && promotion.status === 'RUNNING' ? promotion.id : '';
  useEffect(() => {
    if (!watching || !sessionId) return undefined;
    let current = true;
    const timer = window.setInterval(() => {
      nexus
        .getWorkspaceChatTeamPromotion(projectId, sessionId, watching)
        .then((fresh) => {
          if (!current) return;
          setPromotion(fresh);
          if (isTeamOver(fresh)) void reloadRef.current(sessionId);
        })
        .catch(() => undefined);
    }, POLL_MS);
    return () => {
      current = false;
      window.clearInterval(timer);
    };
  }, [watching, projectId, sessionId]);

  const propose = (text: string, provider: string) =>
    during(async () => {
      setUnsentText(text);
      const id = await ensureSession(text);
      setUnsentText('');
      if (request.current?.text !== text) {
        request.current = { text, key: `team_${crypto.randomUUID()}`, stored: false };
      }
      // The message is kept first: the proposal answers it, it does not replace it.
      if (!request.current.stored) {
        await nexus.appendWorkspaceChatTurn(projectId, id, text);
        request.current.stored = true;
      }
      await reload(id);
      const result = await nexus.proposeWorkspaceChatTeam(
        projectId,
        id,
        text,
        request.current.key,
        provider || undefined,
      );
      setFacts(result.proposal);
      setPromotion({ ...result.promotion, goal: text, steps: stepsOf(result) });
      remember(id, result.promotion.id);
    });

  const approve = () =>
    during(async () => {
      if (!promotion) return;
      setPromotion(
        await nexus.approveWorkspaceChatTeam(projectId, sessionId, promotion.id, promotion.goal),
      );
      request.current = null;
      await reload(sessionId);
    });

  const cancel = () =>
    during(async () => {
      if (!promotion) return;
      setPromotion(await nexus.cancelWorkspaceChatTeam(projectId, sessionId, promotion.id));
    });

  const dismiss = () => {
    remember(sessionId, '');
    request.current = null;
    setPromotion(null);
  };

  /** Refusing never starts anything. */
  const decline = async () => {
    const done = await cancel();
    if (done) dismiss();
    return done;
  };

  return { promotion, facts, busy, error, unsentText, propose, approve, cancel, decline, dismiss };
}

/** The proposal knows the permissions of each step; the record knows its state. */
function stepsOf(result: {
  promotion: WorkspaceChatPromotion;
  proposal: WorkspaceChatPromotionProposal;
}) {
  return (result.proposal.steps ?? []).map((step) => ({
    ...step,
    status: result.promotion.steps?.find(({ id }) => id === step.id)?.status ?? 'PENDING',
  }));
}
