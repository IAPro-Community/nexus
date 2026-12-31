import type { NexOperationalMood } from './motion/nexBrain';
import { countAttentionItems, hasCriticalAttention } from './nexV2HudHelpers';
import type { NexV2HudState } from './nexV2Types';

export function isNexV2Hotkey(
  event: Pick<KeyboardEvent, 'ctrlKey' | 'metaKey' | 'altKey' | 'shiftKey' | 'key' | 'code'>,
  shortcut: string,
) {
  const modifiers = shortcut
    .toLowerCase()
    .split('+')
    .map((modifier) => modifier.trim());
  const usesMetaKey = modifiers.includes('cmd');
  const usesAltKey = modifiers.includes('alt') || modifiers.includes('option');
  const primaryModifierPressed = usesMetaKey ? event.metaKey : event.ctrlKey;
  return (
    primaryModifierPressed &&
    event.altKey === usesAltKey &&
    event.shiftKey &&
    (event.code ? event.code === 'KeyN' : event.key.toLowerCase() === 'n')
  );
}

/** Returns the keyboard to what opened a surface or, when that is gone, to Nex. */
export function giveFocusBack(trigger: HTMLElement | null): void {
  const target = trigger?.isConnected
    ? trigger
    : document.querySelector<HTMLElement>('[data-nex-launcher], [data-nex-compact-open]');
  target?.focus();
}

export function deriveNexV2Mood(
  hudState: NexV2HudState | null,
  offline: boolean,
): NexOperationalMood {
  if (offline) return 'offline';
  if (!hudState) return 'idle';
  if (hasCriticalAttention(hudState)) {
    return 'critical';
  }
  if (countAttentionItems(hudState) > 0) {
    return 'attention';
  }
  if (
    hudState.agents.some((a) => ['WORKING', 'RUNNING'].includes((a.status || '').toUpperCase())) ||
    hudState.missions.some((m) => ['RUNNING', 'EXECUTING'].includes((m.state || '').toUpperCase()))
  ) {
    return 'working';
  }
  return 'idle';
}
