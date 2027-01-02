// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createPresentationState, type WorkspacePresentationState } from '../presentation';
import * as rules from '../presentation';
import type { WorkspaceSurface } from '../model';

const store = vi.hoisted(() => ({ value: {} as Record<string, unknown> }));
vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string, options?: { name?: string; agent?: string }) =>
      [key, options?.name ?? options?.agent].filter(Boolean).join(' '),
  }),
}));
vi.mock('../WorkspacePresentationProvider', () => ({
  useWorkspacePresentation: () => store.value,
}));
vi.mock('../WorkspaceProvider', () => ({
  useWorkspace: () => ({ reset: vi.fn(), close: vi.fn() }),
}));
vi.mock('../../features/work/FeatureTour', () => ({ FeatureTour: () => null }));

import { TerminalsEmpty } from './TerminalsEmpty';
import { TerminalsHost } from './TerminalsHost';

const agent = (id: string, name: string, data: Record<string, string> = {}): WorkspaceSurface => ({
  id,
  viewId: `view:${id}`,
  logicalKey: id,
  type: 'terminal',
  title: name,
  data: { agentName: name, providerLabel: 'codex:work', ...data },
  closable: true,
});
const surfaces = [
  agent('a', 'Revisor', { attentionKind: 'needs_user', unreadAttention: 'true' }),
  agent('b', 'Backend', { attentionKind: 'working' }),
  { ...agent('c', 'Shell'), type: 'project-shell' as const, data: {} },
];

const mounts = vi.fn();
const Live: React.FC<{ id: string }> = ({ id }) => {
  React.useEffect(() => {
    mounts(id);
  }, [id]);
  return <textarea className="xterm-helper-textarea" aria-label={id} />;
};
const renderLive = (surface: WorkspaceSurface) => <Live id={surface.id} />;
const onClose = vi.fn();
const onShell = vi.fn();

const Harness: React.FC<{ initial: WorkspacePresentationState; list: WorkspaceSurface[] }> = ({
  initial,
  list,
}) => {
  const [state, setState] = React.useState(initial);
  store.value = {
    state,
    focus: (id: string) => setState((s) => rules.focusDesktopWindow(s, id)),
    setActivePty: (id: string) => setState((s) => rules.setActivePtyView(s, id)),
    setMode: (mode: rules.WorkspacePresentationMode) =>
      setState((s) => rules.setPresentationMode(s, mode)),
    minimize: (id: string) => setState((s) => rules.toggleDesktopMinimize(s, id)),
    restore: (id: string) => setState((s) => rules.restoreDesktopWindow(s, id)),
    maximize: (id: string) => setState((s) => rules.toggleDesktopMaximize(s, id)),
    setCanvas: () => undefined,
    setSplitOrientation: () => undefined,
    setSplitPrimary: (id: string) => setState((s) => rules.setTerminalSplitPrimary(s, id)),
    setSplitRatio: () => undefined,
  };
  return (
    <TerminalsHost
      ptySurfaces={list}
      renderSurface={renderLive}
      onRequestClose={onClose}
      createActions={{ onProjectShell: onShell }}
      active
    />
  );
};

describe('Terminals', () => {
  let host: HTMLDivElement;
  let root: Root;
  const show = (mode: rules.WorkspacePresentationMode, list = surfaces) => {
    const initial = rules.setPresentationMode(
      rules.syncDesktopWindows(createPresentationState('DESKTOP'), list),
      mode,
    );
    act(() => root.render(<Harness initial={initial} list={list} />));
  };
  const button = (name: string) =>
    [...host.querySelectorAll('button')].find(
      (item) => (item.getAttribute('aria-label') || item.textContent?.trim()) === name,
    ) as HTMLButtonElement;
  const click = (name: string) => act(() => button(name).click());
  const frame = (id: string) => host.querySelector<HTMLElement>(`[data-view-id="view:${id}"]`)!;

  beforeEach(() => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    vi.stubGlobal('matchMedia', () => ({
      matches: false,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    }));
    mounts.mockClear();
    onClose.mockClear();
    onShell.mockClear();
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.unstubAllGlobals();
  });

  it('says what each terminal is doing and stays silent without evidence', () => {
    show('MOSAIC');
    expect(frame('a').textContent).toContain('terminalsView.state.needs_user');
    expect(frame('a').querySelector('[aria-label="terminalsView.unread"]')).not.toBeNull();
    expect(frame('a').textContent).toContain('codex, work');
    expect(frame('b').textContent).toContain('terminalsView.state.working');
    expect(frame('c').querySelector('[data-terminal-state]')).toBeNull();
    expect(frame('a').dataset.attention).toBe('true');
    expect(frame('b').dataset.attention).toBeUndefined();
  });

  it('expands a tile over the others without remounting any terminal', () => {
    show('MOSAIC');
    click('terminalsView.expand Revisor');
    expect(frame('a').dataset.maximized).toBe('true');
    expect(frame('b').hasAttribute('inert')).toBe(true);
    expect(frame('b').hidden).toBe(false);
    click('terminalsView.backToMosaic Revisor');
    expect(frame('b').hasAttribute('inert')).toBe(false);
    expect(mounts).toHaveBeenCalledTimes(3);
  });

  it('shows the mosaic again when another terminal is called', () => {
    show('MOSAIC');
    click('terminalsView.expand Revisor');
    act(() => (store.value.focus as (id: string) => void)('view:b'));
    expect(frame('a').dataset.maximized).toBe('false');
    expect(frame('b').hasAttribute('inert')).toBe(false);
  });

  it('keeps a minimized terminal alive and names it in the bar', () => {
    show('MOSAIC');
    act(() => (store.value.minimize as (id: string) => void)('view:b'));
    expect(frame('b').hidden).toBe(true);
    const chip = document.getElementById('nx-restore-view:b')!;
    expect(chip.textContent).toContain('Backend');
    expect(chip.textContent).toContain('terminalsView.state.working');
    act(() => chip.click());
    expect(frame('b').hidden).toBe(false);
    expect(mounts).toHaveBeenCalledTimes(3);
  });

  it('switches tabs with the arrow keys and keeps the hidden terminals mounted', () => {
    show('TABS');
    const tabs = [...host.querySelectorAll<HTMLButtonElement>('[role="tab"]')];
    expect(tabs.map((tab) => tab.tabIndex)).toEqual([-1, -1, 0]);
    tabs[2].focus();
    act(() => {
      tabs[2].dispatchEvent(new KeyboardEvent('keydown', { key: 'Home', bubbles: true }));
    });
    expect(tabs[0].getAttribute('aria-selected')).toBe('true');
    expect(host.querySelectorAll('[role="tabpanel"]')).toHaveLength(3);
    act(() => {
      tabs[0].dispatchEvent(new KeyboardEvent('keydown', { key: 'Delete', bubbles: true }));
    });
    expect(onClose).toHaveBeenCalledWith(surfaces[0]);
  });

  it('offers Split only when there are two terminals to show', () => {
    show('TABS', surfaces.slice(0, 1));
    expect(button('workspace.splitShort').disabled).toBe(true);
    act(() => root.unmount());
    root = createRoot(host);
    show('SPLIT');
    expect(host.querySelectorAll('[role="tabpanel"]:not([hidden])')).toHaveLength(2);
    expect(host.querySelector('[role="separator"]')).not.toBeNull();
  });

  it('offers the terminals already running when this window shows none', () => {
    const open = vi.fn();
    act(() =>
      root.render(
        <TerminalsEmpty createActions={{ running: [{ id: 'rt-1', title: 'Backend', open }] }} />,
      ),
    );
    const list = host.querySelector('[data-tour="terminals-running"]')!;
    expect(list.textContent).toContain('terminalsView.runningHere');
    expect(list.textContent).toContain('Backend');
    click('terminalsView.openRunning Backend');
    expect(open).toHaveBeenCalledTimes(1);
  });

  it('opens a terminal only when asked', () => {
    show('DESKTOP', []);
    expect(host.textContent).toContain('workspace.noTerminalsOpen');
    expect(onShell).not.toHaveBeenCalled();
    click('terminalsView.newTerminal');
    expect(onShell).toHaveBeenCalledTimes(1);
  });
});
