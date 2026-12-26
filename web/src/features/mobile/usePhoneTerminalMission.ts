import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
import type { TFunction } from 'i18next';
import {
  clearTerminalMissionPending,
  hasHandledTerminalPromotion,
  isTerminalMissionPending,
  markHandledTerminalPromotion,
  markTerminalMissionPending,
  rekeyHandledTerminalPromotions,
  rekeyTerminalMissionPending,
  restoreBlockedPrompt,
  withoutDelivered,
} from './terminalDraft';
import type { PhoneTerminalPromotion } from './phoneTerminalConnection';

/** Owns Mission admission status, replay deduplication, and draft preservation. */
export function usePhoneTerminalMission({
  draftKey,
  t,
  setDraft,
  setEditing,
  setFeedback,
}: {
  draftKey: string;
  t: TFunction;
  setDraft: React.Dispatch<React.SetStateAction<string>>;
  setEditing: React.Dispatch<React.SetStateAction<boolean>>;
  setFeedback: React.Dispatch<React.SetStateAction<string>>;
}) {
  const missionPrompt = useRef('');
  const missionPromptId = useRef('');
  const missionKey = useRef(draftKey);
  const [missionCheckRequired, setMissionCheckRequired] = useState(() =>
    isTerminalMissionPending(draftKey),
  );

  const promotionFeedback = useCallback(
    (promotion: { role: string; code: string; data?: string } | null) => {
      switch (promotion?.role) {
        case 'BLOCKED':
          if (promotion.code === 'MISSION_PROMPT_TOO_LARGE')
            return t('mobile.missionPromptTooLarge');
          return promotion.code === 'MISSION_ADMISSION_UNKNOWN'
            ? t('mobile.missionUnconfirmed')
            : t('mobile.missionBlocked');
        case 'PROMOTED':
          return t('mobile.missionStarted');
        case 'FALLBACK':
          return t('mobile.missionFallback');
        case 'DELEGATED':
          return t('mobile.turnDelegated');
        case 'ASK':
          return t('mobile.missionNeedsConfirmation');
        case 'CANCELLED':
          return promotion.code === 'MISSION_ADMISSION_CANCELLED'
            ? t('mobile.missionCancelled')
            : '';
        case 'STARTING':
          if (promotion.code === 'MISSION_ADMISSION_CANCEL_REQUESTED')
            return t('mobile.missionCancelPending');
          if (promotion.code === 'MISSION_ADMISSION_INPUT_PAUSED')
            return t('mobile.missionInputPaused');
          if (promotion.data?.trim()) return promotion.data.trim();
          return t('mobile.missionPending');
        default:
          return '';
      }
    },
    [t],
  );

  const handlePromotion = useCallback(
    (promotion: PhoneTerminalPromotion) => {
      const isTerminalRole = ['PROMOTED', 'BLOCKED', 'CANCELLED', 'FALLBACK'].includes(
        promotion.role,
      );
      const isUnknownAdmission =
        promotion.role === 'BLOCKED' && promotion.code === 'MISSION_ADMISSION_UNKNOWN';
      const isSettledOutcome = isTerminalRole && !isUnknownAdmission;
      const outcomeKey = promotion.admissionId || promotion.id || '';
      const alreadyHandled =
        isSettledOutcome && outcomeKey && hasHandledTerminalPromotion(draftKey, outcomeKey);
      if (alreadyHandled) {
        const matchesActive =
          !missionPromptId.current || !promotion.id || promotion.id === missionPromptId.current;
        if (matchesActive) {
          if (promotion.role === 'PROMOTED' || promotion.role === 'FALLBACK') {
            const submittedPrompt =
              missionPrompt.current ||
              (isTerminalMissionPending(draftKey) ? promotion.prompt || '' : '');
            if (submittedPrompt) setDraft((current) => withoutDelivered(current, submittedPrompt));
            missionPrompt.current = '';
            missionPromptId.current = '';
          } else if (promotion.role === 'BLOCKED' || promotion.role === 'CANCELLED') {
            missionPrompt.current = '';
            missionPromptId.current = '';
          }
          if (
            ['PROMOTED', 'FALLBACK', 'BLOCKED'].includes(promotion.role) ||
            (promotion.role === 'CANCELLED' && promotion.code === 'MISSION_ADMISSION_CANCELLED')
          ) {
            clearTerminalMissionPending(draftKey);
            setMissionCheckRequired(false);
          }
        }
        return;
      }
      const message = promotionFeedback(promotion);
      if (message) setFeedback(message);
      else if (promotion.role === 'CANCELLED') setFeedback(promotionFeedback(promotion));
      const sameAdmission =
        !promotion.id || !missionPromptId.current || promotion.id === missionPromptId.current;
      const promptToRestore =
        promotion.prompt ||
        (promotion.role === 'CANCELLED' && sameAdmission ? missionPrompt.current : '');
      if (promotion.role === 'STARTING' && promptToRestore) {
        const isNewAdmission = promotion.id
          ? promotion.id !== missionPromptId.current
          : missionPrompt.current !== promptToRestore;
        if (isNewAdmission) setDraft((current) => restoreBlockedPrompt(current, promptToRestore));
        missionPrompt.current = promptToRestore;
        missionPromptId.current = promotion.id || '';
      } else if (['BLOCKED', 'CANCELLED'].includes(promotion.role) && promptToRestore) {
        setDraft((current) => restoreBlockedPrompt(current, promptToRestore));
        setEditing(true);
      }
      if (promotion.role === 'PROMOTED' || promotion.role === 'FALLBACK') {
        const submittedPrompt = missionPrompt.current || promotion.prompt || '';
        missionPrompt.current = '';
        missionPromptId.current = '';
        if (submittedPrompt) setDraft((current) => withoutDelivered(current, submittedPrompt));
      } else if (['BLOCKED', 'CANCELLED'].includes(promotion.role)) {
        missionPrompt.current = '';
        missionPromptId.current = '';
      }
      if (
        promotion.role === 'STARTING' ||
        (promotion.role === 'BLOCKED' && promotion.code === 'MISSION_ADMISSION_UNKNOWN')
      ) {
        markTerminalMissionPending(draftKey);
        setMissionCheckRequired(true);
      } else if (
        promotion.role === 'CANCELLED' &&
        promotion.code === 'MISSION_ADMISSION_CANCELLED'
      ) {
        clearTerminalMissionPending(draftKey);
        setMissionCheckRequired(false);
      } else if (['PROMOTED', 'FALLBACK', 'BLOCKED'].includes(promotion.role)) {
        clearTerminalMissionPending(draftKey);
        setMissionCheckRequired(false);
      }
      if (isSettledOutcome && outcomeKey) {
        markHandledTerminalPromotion(draftKey, outcomeKey);
      }
    },
    [draftKey, promotionFeedback, setDraft, setEditing, setFeedback],
  );

  useLayoutEffect(() => {
    const previous = missionKey.current;
    if (previous === draftKey) return;
    missionKey.current = draftKey;
    rekeyHandledTerminalPromotions(previous, draftKey);
    setMissionCheckRequired(rekeyTerminalMissionPending(previous, draftKey, missionCheckRequired));
  }, [draftKey, missionCheckRequired]);

  useEffect(() => {
    if (missionCheckRequired) {
      setFeedback((current) => current || t('mobile.missionPending'));
    }
  }, [missionCheckRequired, setFeedback, t]);

  const clearMissionCheck = useCallback(() => {
    clearTerminalMissionPending(draftKey);
    missionPrompt.current = '';
    missionPromptId.current = '';
    setMissionCheckRequired(false);
    setFeedback('');
  }, [draftKey, setFeedback]);

  return {
    missionCheckRequired,
    promotionFeedback,
    handlePromotion,
    clearMissionCheck,
  };
}
