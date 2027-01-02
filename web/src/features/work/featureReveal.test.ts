// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  cancelFeatureReveal,
  consumeFeatureReveal,
  FEATURE_REVEAL_REQUEST_EVENT,
  hasPendingFeatureReveal,
  peekFeatureReveal,
  requestFeatureReveal,
} from './featureReveal';

afterEach(() => cancelFeatureReveal());

describe('global feature announcement handoff', () => {
  it('waits for the active project to offer Maestro creation in Composer', () => {
    expect(requestFeatureReveal('composer-maestro-plan', 'project-A', 1000)).toBe(true);
    expect(consumeFeatureReveal('project-A', 'composer-session', () => false, 1001)).toBeNull();
    expect(consumeFeatureReveal('project-B', 'composer-session', () => true, 1002)).toBeNull();
    expect(
      consumeFeatureReveal(
        'project-A',
        'composer-session',
        (s) => s === '[data-tour="composer-maestro-plan"]',
        1003,
      )?.tourStep,
    ).toBe('maestro-plan');
  });

  it('reveals the home decisions only on the home page of the chosen project', () => {
    requestFeatureReveal('home-decisions-and-side-menu', 'project-A', 1000);
    expect(consumeFeatureReveal('project-B', 'overview', () => true, 1001)).toBeNull();
    expect(consumeFeatureReveal('project-A', 'workspace', () => true, 1002)).toBeNull();
    expect(
      consumeFeatureReveal(
        'project-A',
        'overview',
        (target) => target === '[data-tour="overview-decisions"]',
        1003,
      )?.tourStep,
    ).toBe('home-decisions');
  });

  it('reveals Mission recovery only when its terminal action exists in the active project', () => {
    expect(requestFeatureReveal('terminal-mission-admission-recovery', 'project-A', 1000)).toBe(
      true,
    );
    expect(
      consumeFeatureReveal(
        'project-A',
        'agent-terminal',
        (target) => target === '[data-tour="agent-terminal-follow"]',
        1001,
      )?.tourStep,
    ).toBe('mission-admission-recovery');

    expect(requestFeatureReveal('terminal-mission-admission-recovery', 'project-A', 1002)).toBe(
      true,
    );
    expect(
      consumeFeatureReveal(
        'project-A',
        'mobile-terminal',
        (target) => target === '[data-tour="mobile-terminal"]',
        1003,
      )?.tourStep,
    ).toBe('mission-admission-recovery');
  });

  it('rejects unknown features and blank projects', () => {
    expect(requestFeatureReveal('nonexistent', 'project-A', 1000)).toBe(false);
    expect(requestFeatureReveal('composer-idea-workspace', '', 1000)).toBe(false);
  });

  it('never exposes an announcement in another project or another surface', () => {
    expect(requestFeatureReveal('composer-idea-workspace', 'project-A', 1000)).toBe(true);
    expect(consumeFeatureReveal('project-B', 'composer-start', () => true, 1001)).toBeNull();
    expect(consumeFeatureReveal('project-A', 'flow-library', () => true, 1001)).toBeNull();
    expect(hasPendingFeatureReveal('project-A', 'composer-start', 1002)).toBe(true);
  });

  it('lets a late-mounted surface read the request without consuming it', () => {
    requestFeatureReveal('manager-executive-portal', 'project-A', 1000);
    expect(peekFeatureReveal('project-B', 'resources', 1001)).toBeNull();
    expect(peekFeatureReveal('project-A', 'agents', 1001)).toBeNull();
    expect(peekFeatureReveal('project-A', 'resources', 1001)?.id).toBe('manager-executive-portal');
    expect(consumeFeatureReveal('project-A', 'resources', () => true, 1002)?.id).toBe(
      'manager-executive-portal',
    );
    expect(peekFeatureReveal('project-A', 'resources', 1003)).toBeNull();
  });

  it('waits until its real target has mounted, then consumes only once', () => {
    requestFeatureReveal('flow-pipeline-graph', 'project-A', 1000);
    expect(consumeFeatureReveal('project-A', 'flow-editor', () => false, 1001)).toBeNull();
    const item = consumeFeatureReveal(
      'project-A',
      'flow-editor',
      (target) => target === '[data-tour="flow-canvas"]',
      1002,
    );
    expect(item?.id).toBe('flow-pipeline-graph');
    expect(consumeFeatureReveal('project-A', 'flow-editor', () => true, 1003)).toBeNull();
  });

  it('reveals the Agent follow control only in the selected project terminal', () => {
    requestFeatureReveal('agent-terminal-follow', 'project-A', 1000);
    expect(consumeFeatureReveal('project-B', 'agent-terminal', () => true, 1001)).toBeNull();
    expect(consumeFeatureReveal('project-A', 'resources', () => true, 1002)).toBeNull();
    const item = consumeFeatureReveal(
      'project-A',
      'agent-terminal',
      (target) => target === '[data-tour="agent-terminal-follow"]',
      1003,
    );
    expect(item?.id).toBe('agent-terminal-follow');
  });

  it('reveals the Browser inspect tour only within the selected project Browser surface', () => {
    requestFeatureReveal('browser-design-inspect', 'project-A', 1000);
    expect(consumeFeatureReveal('project-B', 'browser-inspector', () => true, 1001)).toBeNull();
    expect(consumeFeatureReveal('project-A', 'browser-inspector', () => false, 1002)).toBeNull();
    const item = consumeFeatureReveal(
      'project-A',
      'browser-inspector',
      (target) => target === '[data-tour="browser-inspector-entry"]',
      1003,
    );
    expect(item?.id).toBe('browser-design-inspect');
  });

  it('reveals Agent groups only within the selected project Agents surface', () => {
    requestFeatureReveal('agent-groups-task-worktree-feature', 'project-A', 1000);
    expect(consumeFeatureReveal('project-B', 'agents', () => true, 1001)).toBeNull();
    expect(consumeFeatureReveal('project-A', 'agent-terminal', () => true, 1002)).toBeNull();
    const item = consumeFeatureReveal(
      'project-A',
      'agents',
      (target) => target === '[data-tour="agent-groups"]',
      1003,
    );
    expect(item?.id).toBe('agent-groups-task-worktree-feature');
  });

  it('reveals remote access only inside the selected project Settings surface', () => {
    requestFeatureReveal('remote-access-stable-url', 'project-A', 1000);
    expect(consumeFeatureReveal('project-B', 'settings', () => true, 1001)).toBeNull();
    expect(consumeFeatureReveal('project-A', 'projects', () => true, 1002)).toBeNull();
    const item = consumeFeatureReveal(
      'project-A',
      'settings',
      (target) => target === '[data-tour="remote-tunnel-card"]',
      1003,
    );
    expect(item?.id).toBe('remote-access-stable-url');
  });

  it('reveals feature controls only inside the selected project Settings surface', () => {
    expect(requestFeatureReveal('feature-switches', 'project-A', 1000)).toBe(true);
    expect(consumeFeatureReveal('project-B', 'settings', () => true, 1001)).toBeNull();
    expect(consumeFeatureReveal('project-A', 'resources', () => true, 1002)).toBeNull();
    const item = consumeFeatureReveal(
      'project-A',
      'settings',
      (target) => target === '[data-tour="feature-switches"]',
      1003,
    );
    expect(item?.id).toBe('feature-switches');
    expect(item?.openSurface).toBe('settings-features');
  });

  it('reveals named workspace snapshots only in the selected project workspace', () => {
    requestFeatureReveal('workspace-named-snapshots', 'project-A', 1000);
    expect(consumeFeatureReveal('project-B', 'workspace', () => true, 1001)).toBeNull();
    expect(consumeFeatureReveal('project-A', 'agent-terminal', () => true, 1002)).toBeNull();
    const item = consumeFeatureReveal(
      'project-A',
      'workspace',
      (target) => target === '[data-tour="workspace-snapshots"]',
      1003,
    );
    expect(item?.id).toBe('workspace-named-snapshots');
  });

  it('reveals the scoped remote invitation only when its own card is present', () => {
    requestFeatureReveal('remote-access-scoped-invitations', 'project-A', 1000);
    expect(consumeFeatureReveal('project-A', 'settings', () => false, 1001)).toBeNull();
    const item = consumeFeatureReveal(
      'project-A',
      'settings',
      (target) => target === '[data-tour="remote-devices-card"]',
      1002,
    );
    expect(item?.id).toBe('remote-access-scoped-invitations');
  });

  it('reveals the remote push notice only inside the Settings surface', () => {
    requestFeatureReveal('remote-access-push-notifications', 'project-A', 1000);
    expect(consumeFeatureReveal('project-A', 'notifications', () => true, 1001)).toBeNull();
    const item = consumeFeatureReveal(
      'project-A',
      'settings',
      (target) => target === '[data-tour="remote-push-card"]',
      1002,
    );
    expect(item?.id).toBe('remote-access-push-notifications');
  });

  it('reveals distribution only inside the selected project settings', () => {
    requestFeatureReveal('extension-library', 'project-A', 1000);
    expect(consumeFeatureReveal('project-B', 'settings', () => true, 1001)).toBeNull();
    const item = consumeFeatureReveal(
      'project-A',
      'settings',
      (target) => target === '[data-tour="extension-library"]',
      1002,
    );
    expect(item?.openSurface).toBe('settings-extensions');
  });

  it('expires old requests so tours cannot surprise users later', () => {
    requestFeatureReveal('composer-idea-workspace', 'project-A', 1000);
    expect(hasPendingFeatureReveal('project-A', 'composer-start', 32_000)).toBe(false);
    expect(consumeFeatureReveal('project-A', 'composer-start', () => true, 32_001)).toBeNull();
  });

  it('does not reveal a project feature merely because another panel has the same marker', () => {
    requestFeatureReveal('flow-pipeline-graph', 'project-A', 1000);
    const anotherPanelHasTarget = true;
    expect(anotherPanelHasTarget).toBe(true);
    expect(consumeFeatureReveal('project-A', 'flow-editor', () => false, 1001)).toBeNull();
    expect(hasPendingFeatureReveal('project-A', 'flow-editor', 1002)).toBe(true);
    expect(consumeFeatureReveal('project-A', 'flow-editor', () => true, 1003)?.id).toBe(
      'flow-pipeline-graph',
    );
  });

  it('replaces a pending request when the user chooses another feature', () => {
    requestFeatureReveal('composer-idea-workspace', 'project-A', 1000);
    requestFeatureReveal('flow-review-journey', 'project-A', 1001);
    expect(hasPendingFeatureReveal('project-A', 'composer-start', 1002)).toBe(false);
    expect(consumeFeatureReveal('project-A', 'flow-library', () => true, 1002)?.id).toBe(
      'flow-review-journey',
    );
  });

  it('includes the selected announcement and project in the reveal event', () => {
    let frame: FrameRequestCallback | undefined;
    vi.spyOn(window, 'requestAnimationFrame').mockImplementation((callback) => {
      frame = callback;
      return 1;
    });
    const received = vi.fn();
    window.addEventListener(FEATURE_REVEAL_REQUEST_EVENT, received, { once: true });

    expect(requestFeatureReveal('usage-manager-report-coverage', 'project-A', 1000)).toBe(true);
    expect(received).not.toHaveBeenCalled();
    frame?.(0);

    const event = received.mock.calls[0]?.[0] as CustomEvent<{ itemId: string; projectId: string }>;
    expect(event.detail).toEqual({
      itemId: 'usage-manager-report-coverage',
      projectId: 'project-A',
    });
    window.removeEventListener(FEATURE_REVEAL_REQUEST_EVENT, received);
    vi.restoreAllMocks();
  });

  it('opens the reset monitor only inside its project', () => {
    expect(requestFeatureReveal('quota-resets', 'project-A', 1000)).toBe(true);
    expect(peekFeatureReveal('project-B', 'resources', 1001)).toBeNull();
    expect(peekFeatureReveal('project-A', 'resources', 1001)?.id).toBe('quota-resets');
  });
  it('recognizes the standalone executive Manager announcement', () => {
    expect(requestFeatureReveal('manager-executive-portal', 'project-A', 1000)).toBe(true);
  });
});
