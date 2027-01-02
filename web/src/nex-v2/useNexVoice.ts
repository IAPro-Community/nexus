import { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { NexActRequest } from './NexAvatarView';
import type { NexActId } from './motion/nexActs';
import { FACT_ACTS, NexFactTracker, type NexFact, type NexFactKind } from './motion/nexFacts';
import { createNexRandom } from './motion/nexRandom';
import {
  isNexSilent,
  NexSpeechDirector,
  type NexMoment,
  type NexUtterance,
} from './nexSpeechDirector';
import { countAttentionItems, resolveLowestQuotaPercent } from './nexV2HudHelpers';
import type { NexV2HudState, NexV2PresenceState } from './nexV2Types';

export interface NexSpeech {
  id: string;
  text: string;
}

const CHECK_MS = 20_000;
/** When several things change in one reading, Nex reacts to the weightiest. */
const WEIGHT: readonly NexFactKind[] = [
  'agent_failed',
  'needs_reply',
  'mission_waiting',
  'quota_low',
  'turn_finished',
  'quota_renewed',
  'agent_started',
];
const isWorking = (status: string | undefined) =>
  ['WORKING', 'RUNNING'].includes((status || '').toUpperCase());

export function countWorkingAgents(hud: NexV2HudState | null): number {
  return (hud?.agents ?? []).filter((agent) => isWorking(agent.status)).length;
}

/** Turns what changes in Nexus into gestures and, when welcome, into words. */
export function useNexVoice(
  hud: NexV2HudState | null,
  presence: NexV2PresenceState,
  { busy, offline }: { busy: boolean; offline: boolean },
) {
  const { i18n } = useTranslation();
  const [speech, setSpeech] = useState<NexSpeech | null>(null);
  const [request, setRequest] = useState<NexActRequest | null>(null);
  const [silent, setSilent] = useState(() => isNexSilent(presence, new Date()));
  const tracker = useRef(new NexFactTracker());
  const director = useRef<NexSpeechDirector | null>(null);
  const lines = useRef<typeof import('./nexLines') | null>(null);
  const latest = useRef({ hud, presence, busy, offline, language: i18n.language });
  latest.current = {
    hud,
    presence,
    busy,
    offline,
    language: i18n.resolvedLanguage ?? i18n.language,
  };

  const react = useCallback((act: NexActId) => {
    setRequest((last) => ({ act, tick: (last?.tick ?? 0) + 1 }));
  }, []);

  const moment = useCallback((): NexMoment => {
    const { hud: state, presence: now, busy: occupied, offline: lost } = latest.current;
    const at = new Date();
    return {
      now: at.getTime(),
      hour: at.getHours(),
      weekday: at.getDay(),
      level: now.talkLevel,
      silent: isNexSilent(now, at) || lost || now.paused || !now.showAvatar,
      busy: occupied || document.visibilityState !== 'visible',
      working: countWorkingAgents(state),
      waiting: countAttentionItems(state),
      lowestQuota: resolveLowestQuotaPercent(state),
    };
  }, []);

  const say = useCallback((utterance: NexUtterance | null) => {
    const catalog = lines.current;
    if (!utterance || !catalog) return false;
    const text = catalog.nexLine(utterance.id, latest.current.language);
    setSpeech({ id: utterance.id, text: catalog.fillNexLine(text, utterance.values) });
    return true;
  }, []);

  useEffect(() => {
    let mounted = true;
    const check = () => {
      setSilent(isNexSilent(latest.current.presence, new Date()));
      if (latest.current.hud && say(director.current?.smallTalk(moment()) ?? null)) react('speak');
    };
    void import('./nexLines').then((catalog) => {
      if (!mounted) return;
      lines.current = catalog;
      const now = Date.now();
      director.current = new NexSpeechDirector(catalog.nexLineSizes(), createNexRandom(now), now);
    });
    const timer = window.setInterval(check, CHECK_MS);
    return () => {
      mounted = false;
      window.clearInterval(timer);
    };
  }, [moment, react, say]);

  useEffect(() => {
    const facts: NexFact[] = tracker.current.observe(hud);
    if (facts.length === 0) return;
    const now = moment();
    let spoken = false;
    for (const fact of facts) {
      const remark = director.current?.remark(fact, now) ?? null;
      if (!spoken) spoken = say(remark);
    }
    const kind = WEIGHT.find((candidate) => facts.some((fact) => fact.kind === candidate));
    if (kind) react(FACT_ACTS[kind]);
  }, [hud, moment, react, say]);

  useEffect(() => {
    setSilent(isNexSilent(presence, new Date()));
  }, [presence]);
  useEffect(() => {
    if (silent || busy || offline) setSpeech(null);
  }, [busy, offline, silent]);

  /** Answers something the person just did, so silence does not apply. */
  const announce = useCallback((text: string) => setSpeech({ id: 'notice', text }), []);
  const dismissSpeech = useCallback(() => setSpeech(null), []);
  return { speech, request, silent, react, announce, dismissSpeech };
}
