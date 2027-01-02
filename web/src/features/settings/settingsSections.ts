export const SETTINGS_SECTIONS = [
  'general',
  'appearance',
  'notifications',
  'remote',
  'limits',
  'intelligence',
  'extensions',
  'features',
  'voice',
  'diagnostics',
] as const;

export type SettingsSection = (typeof SETTINGS_SECTIONS)[number];

/** Names used by links written before the sections were reorganized. */
const FORMER_NAMES: Record<string, SettingsSection> = {
  updates: 'general',
  accessibility: 'appearance',
  capacity: 'limits',
  // The page HUD is gone; Nex keeps its own settings in its window.
  hud: 'notifications',
};

export function resolveSettingsSection(value: unknown): SettingsSection | null {
  if (typeof value !== 'string') return null;
  if ((SETTINGS_SECTIONS as readonly string[]).includes(value)) return value as SettingsSection;
  return Object.hasOwn(FORMER_NAMES, value) ? FORMER_NAMES[value] : null;
}

const SECTION_EVENT = 'nexus:settings-section';
let pending: SettingsSection | null = null;

/**
 * Chooses the section Settings shows. Opening a surface that is already open
 * only brings it to the front and drops its data, so the choice travels here:
 * an open Settings hears the event, a new one reads the pending value.
 */
export function requestSettingsSection(value: string): void {
  const section = resolveSettingsSection(value);
  if (!section) return;
  pending = section;
  window.dispatchEvent(new Event(SECTION_EVENT));
}

export function pendingSettingsSection(): SettingsSection | null {
  return pending;
}

export function onSettingsSectionRequest(listener: (section: SettingsSection) => void): () => void {
  const deliver = () => {
    if (!pending) return;
    const section = pending;
    pending = null;
    listener(section);
  };
  // Also covers a request made while the screen was still loading.
  deliver();
  window.addEventListener(SECTION_EVENT, deliver);
  return () => window.removeEventListener(SECTION_EVENT, deliver);
}

/** 'settings-remote' → 'remote'; null for every other surface kind. */
export function settingsSectionFromKind(kind: string): SettingsSection | null {
  return kind.startsWith('settings-') ? resolveSettingsSection(kind.slice(9)) : null;
}
