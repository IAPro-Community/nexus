import { isDesktopApp as isDesktopShell } from '../platform/wailsHost';
import { callController } from './nexTransport';
import type {
  NexTalkLevel,
  NexV2HudMemoryMode,
  NexV2NotificationCooldownSec,
  NexV2NotificationLevel,
  NexV2PlatformCapabilities,
  NexV2PresenceState,
  NexV2PresetId,
} from './nexV2Types';
const LOCAL_STATE_KEY = 'nexus.nexV2.presenceState.v1';

export function defaultNexV2Hotkey(platform: string): string {
  return /mac|iphone|ipad/i.test(platform) ? 'Cmd+Option+Shift+N' : 'Ctrl+Alt+Shift+N';
}

export function presetSizePixels(presetId: string): number {
  switch (presetId) {
    case 'compact':
      return 128;
    case 'large':
      return 192;
    default:
      return 160;
  }
}

export function defaultPresenceState(): NexV2PresenceState {
  return {
    placement: {
      displayId: 'current',
      anchor: 'bottom-right',
      offsetX: 16,
      offsetY: 16,
      presetId: 'standard',
      scaleFactor: 1,
      alwaysOnTop: true,
    },
    showAvatar: true,
    compactBar: false,
    doNotDisturb: false,
    privacyMode: false,
    paused: false,
    reducedMotion: false,
    hotkey: defaultNexV2Hotkey(typeof navigator !== 'undefined' ? navigator.platform : ''),
    respectFullscreen: true,
    notificationLevel: 'important',
    notificationCooldownSec: 30,
    hudMemoryMode: 'persistent',
    talkLevel: 'chatty',
    stroll: true,
    quietStart: '22:00',
    quietEnd: '08:00',
  };
}

export function defaultPlatformCapabilities(): NexV2PlatformCapabilities {
  const platform = typeof navigator !== 'undefined' ? navigator.platform || 'linux' : 'linux';
  return {
    globalPositioning: true,
    clickThrough: false,
    globalHotkey: false,
    globalHotkeyReason: `Use tray or ${defaultNexV2Hotkey(platform)} inside Nex.`,
    secondaryWindow: true,
    tray: true,
    autoStart: true,
    platform,
  };
}

function readLocalState(): NexV2PresenceState {
  const base = defaultPresenceState();
  if (typeof window === 'undefined' || !window.localStorage) {
    return base;
  }
  try {
    const raw = window.localStorage.getItem(LOCAL_STATE_KEY);
    if (!raw) return base;
    const parsed = JSON.parse(raw) as Partial<NexV2PresenceState>;
    return {
      ...base,
      ...parsed,
      hotkey: base.hotkey,
      placement: {
        ...base.placement,
        ...(parsed.placement ?? {}),
      },
    };
  } catch {
    return base;
  }
}

function writeLocalState(state: NexV2PresenceState): NexV2PresenceState {
  if (typeof window !== 'undefined' && window.localStorage) {
    try {
      window.localStorage.setItem(LOCAL_STATE_KEY, JSON.stringify(state));
    } catch {
      // Ignore storage quota errors in restricted sandboxes.
    }
  }
  return state;
}

export async function loadNexV2Presence(): Promise<{
  state: NexV2PresenceState;
  capabilities: NexV2PlatformCapabilities;
}> {
  if (isDesktopShell()) {
    try {
      const [state, capabilities] = await Promise.all([
        callController<NexV2PresenceState>('GetPresenceState'),
        callController<NexV2PlatformCapabilities>('GetCapabilities'),
      ]);
      return { state, capabilities };
    } catch {
      // Fall through to deterministic browser fallback if binding unavailable.
    }
  }
  return {
    state: readLocalState(),
    capabilities: defaultPlatformCapabilities(),
  };
}

export async function updateNexV2PanelOpen(open: boolean): Promise<boolean> {
  if (isDesktopShell()) {
    try {
      return await callController<boolean>('SetPanelOpen', open);
    } catch {
      return open;
    }
  }
  return open;
}

export async function updateNexV2SettingsOpen(open: boolean): Promise<boolean> {
  if (isDesktopShell()) {
    try {
      return await callController<boolean>('SetSettingsOpen', open);
    } catch {
      return open;
    }
  }
  return open;
}

export async function updateNexV2OverlayVisible(visible: boolean): Promise<boolean> {
  if (isDesktopShell()) {
    try {
      return await callController<boolean>('SetOverlayVisible', visible);
    } catch {
      return visible;
    }
  }
  return visible;
}

export async function updateNexV2Preset(
  presetId: NexV2PresetId,
  current: NexV2PresenceState,
): Promise<NexV2PresenceState> {
  if (isDesktopShell()) {
    try {
      return await callController<NexV2PresenceState>('SetPreset', presetId);
    } catch {
      // Fallback below
    }
  }
  return writeLocalState({
    ...current,
    placement: { ...current.placement, presetId },
  });
}

async function updateBooleanControllerSetting(
  method: string,
  value: boolean,
  updater: (prev: NexV2PresenceState) => NexV2PresenceState,
  current: NexV2PresenceState,
): Promise<NexV2PresenceState> {
  if (isDesktopShell()) {
    try {
      return await callController<NexV2PresenceState>(method, value);
    } catch {
      // Fallback below
    }
  }
  return writeLocalState(updater(current));
}

export const updateNexV2ShowAvatar = (visible: boolean, current: NexV2PresenceState) =>
  updateBooleanControllerSetting(
    'SetShowAvatar',
    visible,
    (prev) => ({ ...prev, showAvatar: visible }),
    current,
  );

export const updateNexV2CompactBar = (enabled: boolean, current: NexV2PresenceState) =>
  updateBooleanControllerSetting(
    'SetCompactBar',
    enabled,
    (prev) => ({ ...prev, compactBar: enabled }),
    current,
  );

export async function updateNexV2DisplayMode(
  showAvatar: boolean,
  compactBar: boolean,
  current: NexV2PresenceState,
): Promise<NexV2PresenceState> {
  if (isDesktopShell()) {
    try {
      return await callController<NexV2PresenceState>('SetDisplayMode', showAvatar, compactBar);
    } catch {
      // Fallback below
    }
  }
  return writeLocalState({
    ...current,
    showAvatar,
    compactBar,
  });
}

export const updateNexV2AlwaysOnTop = (enabled: boolean, current: NexV2PresenceState) =>
  updateBooleanControllerSetting(
    'SetAlwaysOnTop',
    enabled,
    (prev) => ({ ...prev, placement: { ...prev.placement, alwaysOnTop: enabled } }),
    current,
  );

export const updateNexV2DoNotDisturb = (enabled: boolean, current: NexV2PresenceState) =>
  updateBooleanControllerSetting(
    'SetDoNotDisturb',
    enabled,
    (prev) => ({ ...prev, doNotDisturb: enabled }),
    current,
  );

export const updateNexV2PrivacyMode = (enabled: boolean, current: NexV2PresenceState) =>
  updateBooleanControllerSetting(
    'SetPrivacyMode',
    enabled,
    (prev) => ({ ...prev, privacyMode: enabled }),
    current,
  );

export const updateNexV2Paused = (paused: boolean, current: NexV2PresenceState) =>
  updateBooleanControllerSetting('SetPaused', paused, (prev) => ({ ...prev, paused }), current);

export const updateNexV2ReducedMotion = (enabled: boolean, current: NexV2PresenceState) =>
  updateBooleanControllerSetting(
    'SetReducedMotion',
    enabled,
    (prev) => ({ ...prev, reducedMotion: enabled }),
    current,
  );

export async function updateNexV2NotificationLevel(
  level: NexV2NotificationLevel,
  current: NexV2PresenceState,
): Promise<NexV2PresenceState> {
  if (isDesktopShell()) {
    try {
      const updated = await callController<NexV2PresenceState>('SetNotificationLevel', level);
      return writeLocalState(updated);
    } catch {
      // Fallback to localStorage below.
    }
  }
  return writeLocalState({ ...current, notificationLevel: level });
}

export async function updateNexV2NotificationCooldown(
  seconds: NexV2NotificationCooldownSec,
  current: NexV2PresenceState,
): Promise<NexV2PresenceState> {
  if (isDesktopShell()) {
    try {
      const updated = await callController<NexV2PresenceState>('SetNotificationCooldown', seconds);
      return writeLocalState(updated);
    } catch {
      // Fallback to localStorage below.
    }
  }
  return writeLocalState({ ...current, notificationCooldownSec: seconds });
}

export async function updateNexV2HudMemoryMode(
  mode: NexV2HudMemoryMode,
  current: NexV2PresenceState,
): Promise<NexV2PresenceState> {
  if (isDesktopShell()) {
    try {
      const updated = await callController<NexV2PresenceState>('SetHudMemoryMode', mode);
      return writeLocalState(updated);
    } catch {
      // Fallback to localStorage below.
    }
  }
  return writeLocalState({ ...current, hudMemoryMode: mode });
}

async function updateCompanion(
  method: string,
  args: unknown[],
  change: Partial<NexV2PresenceState>,
  current: NexV2PresenceState,
): Promise<NexV2PresenceState> {
  if (isDesktopShell()) {
    try {
      return await callController<NexV2PresenceState>(method, ...args);
    } catch {
      // Fallback below
    }
  }
  return writeLocalState({ ...current, ...change });
}

export const updateNexTalkLevel = (talkLevel: NexTalkLevel, current: NexV2PresenceState) =>
  updateCompanion('SetTalkLevel', [talkLevel], { talkLevel }, current);

export const updateNexStroll = (stroll: boolean, current: NexV2PresenceState) =>
  updateCompanion('SetStroll', [stroll], { stroll }, current);

export const updateNexQuietHours = (
  quietStart: string,
  quietEnd: string,
  current: NexV2PresenceState,
) => updateCompanion('SetQuietHours', [quietStart, quietEnd], { quietStart, quietEnd }, current);

/** Zero minutes lets Nex talk again. */
export const updateNexHush = (minutes: number, current: NexV2PresenceState) =>
  updateCompanion(
    'Hush',
    [minutes],
    { hushUntil: minutes > 0 ? Date.now() + minutes * 60_000 : 0 },
    current,
  );

/** The native window makes room for the card before it is drawn. */
export async function updateNexCardOpen(open: boolean): Promise<void> {
  if (!isDesktopShell()) return;
  await callController<boolean>('SetCardOpen', open).catch(() => undefined);
}

/** Nex waits for the mouse instead of walking away from it. */
export async function holdNexStroll(held: boolean): Promise<void> {
  if (!isDesktopShell()) return;
  await callController<null>('HoldStroll', held).catch(() => undefined);
}
