import { describe, expect, it } from 'vitest';
import { findTourTarget } from './tourTargets';

const target = (visible: boolean) =>
  ({
    getBoundingClientRect: () => ({
      width: visible ? 100 : 0,
      height: 30,
      right: 100,
      bottom: 30,
    }),
  }) as unknown as HTMLElement;

const scope = (...elements: HTMLElement[]) =>
  ({
    querySelectorAll: (_selector: string) => elements,
  }) as unknown as ParentNode;

describe('contextual tour target resolution', () => {
  it('never falls back to another project or document', () => {
    const otherProjectTarget = target(true);
    expect(findTourTarget(null, '[data-tour="composer-goal"]')).toBeNull();
    expect(findTourTarget(scope(), '[data-tour="composer-goal"]')).toBeNull();
    expect(findTourTarget(scope(otherProjectTarget), '[data-tour="composer-goal"]')).toBe(
      otherProjectTarget,
    );
  });

  it('only reveals the visible Maestro destination inside its composer', () => {
    const button = target(true);
    expect(
      findTourTarget(scope(target(false), button), '[data-tour="composer-maestro-plan"]'),
    ).toBe(button);
  });

  it('skips hidden duplicates inside one workspace', () => {
    const hidden = target(false);
    const visible = target(true);
    expect(findTourTarget(scope(hidden, visible), '[data-tour="flow-canvas"]')).toBe(visible);
  });

  it('accepts targets that are below the viewport, ready for scrollIntoView', () => {
    const belowFold = {
      getBoundingClientRect: () => ({
        width: 150,
        height: 48,
        left: 20,
        top: 1800,
        right: 170,
        bottom: 1848,
      }),
    } as unknown as HTMLElement;
    expect(findTourTarget(scope(belowFold), '[data-tour="flow-run-status"]')).toBe(belowFold);
  });

  it('keeps the Agent follow announcement inside its own terminal scope', () => {
    const followControl = target(true);
    const selector = '[data-tour="agent-terminal-follow"]';
    expect(findTourTarget(scope(followControl), selector)).toBe(followControl);
    expect(findTourTarget(scope(), selector)).toBeNull();
  });

  it('resolves Mission admission cancellation only inside the active terminal surface', () => {
    const cancelControl = target(true);
    expect(findTourTarget(scope(cancelControl), '[data-tour="terminal-mission-cancel"]')).toBe(
      cancelControl,
    );
    expect(findTourTarget(null, '[data-tour="terminal-mission-cancel"]')).toBeNull();
  });

  it('keeps Mission recovery discoverable through persistent terminal anchors', () => {
    const desktopTarget = target(true);
    const mobileTarget = target(true);
    expect(findTourTarget(scope(desktopTarget), '[data-tour="agent-terminal-follow"]')).toBe(
      desktopTarget,
    );
    expect(findTourTarget(scope(mobileTarget), '[data-tour="mobile-terminal"]')).toBe(mobileTarget);
  });

  it('keeps Browser inspection target within its Browser surface scope', () => {
    const inspectControl = target(true);
    const selector = '[data-tour="browser-inspector-entry"]';
    expect(findTourTarget(scope(inspectControl), selector)).toBe(inspectControl);
    expect(findTourTarget(scope(), selector)).toBeNull();
  });

  it('keeps Agent group discovery inside the Agents surface scope', () => {
    const groupFilter = target(true);
    const selector = '[data-tour="agent-groups"]';
    expect(findTourTarget(scope(groupFilter), selector)).toBe(groupFilter);
    expect(findTourTarget(scope(), selector)).toBeNull();
  });

  it('keeps every remote access target inside the Settings surface scope', () => {
    const selectors = [
      '[data-tour="remote-tunnel-card"]',
      '[data-tour="remote-devices-card"]',
      '[data-tour="remote-push-card"]',
      '[data-tour="remote-recovery-card"]',
    ];
    for (const selector of selectors) {
      const remoteControl = target(true);
      expect(findTourTarget(scope(remoteControl), selector)).toBe(remoteControl);
      expect(findTourTarget(scope(), selector)).toBeNull();
    }
  });

  it('keeps the extension library within the settings instance', () => {
    const library = target(true);
    const selector = '[data-tour="extension-library"]';
    expect(findTourTarget(scope(library), selector)).toBe(library);
    expect(findTourTarget(scope(), selector)).toBeNull();
  });

  it('keeps notification category discovery inside the Settings surface scope', () => {
    const selector = '[data-tour="notification-category-settings"]';
    const categorySettings = target(true);
    expect(findTourTarget(scope(categorySettings), selector)).toBe(categorySettings);
    expect(findTourTarget(scope(), selector)).toBeNull();
  });

  it('keeps named workspace snapshot discovery inside the project taskbar scope', () => {
    const selector = '[data-tour="workspace-snapshots"]';
    const snapshotControl = target(true);
    expect(findTourTarget(scope(snapshotControl), selector)).toBe(snapshotControl);
    expect(findTourTarget(scope(), selector)).toBeNull();
  });

  it('keeps the Maestro install discovery inside the Settings surface scope', () => {
    const selector = '[data-tour="maestro-version"]';
    const row = target(true);
    expect(findTourTarget(scope(row), selector)).toBe(row);
    expect(findTourTarget(scope(), selector)).toBeNull();
  });

  it('keeps workspace auto-restore toggle discovery inside the Settings surface scope', () => {
    const selector = '[data-tour="workspace-auto-restore"]';
    const toggle = target(true);
    expect(findTourTarget(scope(toggle), selector)).toBe(toggle);
    expect(findTourTarget(scope(), selector)).toBeNull();
  });

  it('resolves the usage history entry only inside the current Manager surface', () => {
    const usageEntry = target(true);
    const selector = '[data-tour="manager-usage"]';
    expect(findTourTarget(scope(usageEntry), selector)).toBe(usageEntry);
    expect(findTourTarget(scope(), selector)).toBeNull();
  });

  it('finds the reset monitor only inside the active account surface', () => {
    const selector = '[data-tour="quota-resets"]';
    const monitor = target(true);
    expect(findTourTarget(scope(monitor), selector)).toBe(monitor);
    expect(findTourTarget(scope(), selector)).toBeNull();
  });
  it('resolves the manager executive entry only inside the current Manager surface', () => {
    const managerEntry = target(true);
    const selector = '[data-tour="manager-executive-overview"]';
    expect(findTourTarget(scope(managerEntry), selector)).toBe(managerEntry);
    expect(findTourTarget(scope(), selector)).toBeNull();
  });
});
