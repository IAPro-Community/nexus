// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TerminalCommandSheet } from './TerminalCommandSheet';

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));

vi.mock('../../nexus/api', () => ({
  nexus: {
    listComposerSkillCatalog: vi.fn().mockResolvedValue([]),
    getProjectGitDiff: vi.fn().mockResolvedValue({ files: [{ path: 'src/app.ts' }] }),
  },
}));

describe('TerminalCommandSheet', () => {
  let host: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    host = document.createElement('div');
    document.body.appendChild(host);
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
  });

  it('lists all 8 harnesses explicitly and provides Insert and Send buttons', async () => {
    const onInsert = vi.fn();
    const onSendCommand = vi.fn();
    const onClose = vi.fn();
    const onSelectHarness = vi.fn();
    await act(async () => {
      root.render(
        <TerminalCommandSheet
          open
          onClose={onClose}
          provider="codex"
          projectId="proj-1"
          canSendDirect
          typing
          onInsert={onInsert}
          onSendCommand={onSendCommand}
          onRunShortcut={vi.fn()}
          onSelectHarness={onSelectHarness}
        />,
      );
    });

    for (const name of [
      'Codex',
      'Claude',
      'AGY',
      'Gemini',
      'OpenCode',
      'Cursor',
      'ZCode',
      'Shell',
    ]) {
      expect(document.body.textContent).toContain(name);
    }

    const sendBtn = Array.from(document.body.querySelectorAll('button')).find(
      (el) => el.textContent === 'mobile.commandsSheet.send',
    );
    expect(sendBtn).toBeDefined();
    act(() => sendBtn?.click());
    expect(onSendCommand).toHaveBeenCalledWith('/diff');
    expect(onClose).toHaveBeenCalled();

    const agyChip = Array.from(document.body.querySelectorAll('button')).find(
      (el) => el.textContent === 'AGY',
    );
    act(() => agyChip?.click());
    expect(onSelectHarness).toHaveBeenCalledWith('agy');
    expect(document.body.textContent).toContain('/goal');
  });

  it('loads modified files and inserts @path for agent harnesses', async () => {
    const onInsert = vi.fn();
    await act(async () => {
      root.render(
        <TerminalCommandSheet
          open
          onClose={vi.fn()}
          provider="codex"
          projectId="proj-1"
          canSendDirect
          typing
          onInsert={onInsert}
          onSendCommand={vi.fn()}
          onRunShortcut={vi.fn()}
        />,
      );
    });
    const filesTab = Array.from(document.body.querySelectorAll('button')).find(
      (el) => el.textContent === 'mobile.commandsSheet.tab.files',
    );
    act(() => filesTab?.click());
    await vi.waitFor(() => {
      expect(document.body.textContent).toContain('src/app.ts');
    });
    const insertBtn = Array.from(document.body.querySelectorAll('button')).find(
      (el) => el.textContent === 'mobile.commandsSheet.insert',
    );
    expect(insertBtn).toBeDefined();
    act(() => insertBtn?.click());
    expect(onInsert).toHaveBeenCalledWith('@src/app.ts ');
  });
});
