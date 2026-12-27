// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { nexus } from '../../nexus/api';
import * as attachments from '../../nexus/chatAttachments';
import { applyOptionalFeatureSnapshot } from '../../app/composerFlowFlag';
import { ChatThread } from './ChatThread';
import { checkChatFile } from './chatFiles';

const stored = (id: string, name: string, extra = {}) => ({
  id,
  session_id: 'wcs1',
  name,
  kind: 'text',
  mime_type: 'text/plain',
  size_bytes: 4,
  ...extra,
});
const run = {
  id: 'run1',
  session_id: 'wcs1',
  status: 'COMPLETED',
  created_at: '2026-12-24T12:00:00Z',
};

describe('files in a project conversation', () => {
  let host: HTMLDivElement;
  let root: Root;
  beforeEach(async () => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    Element.prototype.scrollTo ??= () => undefined;
    vi.stubGlobal(
      'ResizeObserver',
      class {
        observe() {}
        unobserve() {}
        disconnect() {}
      },
    );
    vi.stubGlobal('matchMedia', () => ({
      matches: false,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    }));
    URL.createObjectURL = vi.fn(() => 'blob:x');
    URL.revokeObjectURL = vi.fn();
    applyOptionalFeatureSnapshot(null);
    vi.spyOn(nexus, 'listWorkspaceChatTurns').mockResolvedValue([]);
    vi.spyOn(nexus, 'resolveWorkspaceChatResource').mockResolvedValue(null as never);
    vi.spyOn(nexus, 'getWorkspaceChatRun').mockResolvedValue(run as never);
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
    await act(async () =>
      root.render(
        <ChatThread
          projectId="prj"
          session={{ id: 'wcs1', project_id: 'prj', title: 'x' } as never}
          providers={[]}
          onCreated={vi.fn()}
          onChanged={vi.fn()}
        />,
      ),
    );
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  const pick = async (...files: File[]) => {
    const input = host.querySelector<HTMLInputElement>('input[type="file"]')!;
    Object.defineProperty(input, 'files', { configurable: true, value: files });
    await act(async () => input.dispatchEvent(new Event('change', { bubbles: true })));
  };
  const write = async (text: string) => {
    const field = host.querySelector('textarea')!;
    await act(async () => {
      Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')!.set!.call(
        field,
        text,
      );
      field.dispatchEvent(new Event('input', { bubbles: true }));
    });
  };
  const button = (name: string) =>
    [...host.querySelectorAll<HTMLButtonElement>('button')].find(
      (item) => (item.getAttribute('aria-label') || item.textContent || '').trim() === name,
    )!;
  const flush = () => act(async () => new Promise((resolve) => setTimeout(resolve, 20)));

  it('uploads at send, passes the ids with the message and empties the composer', async () => {
    const upload = vi
      .spyOn(attachments, 'uploadChatAttachment')
      .mockResolvedValue(stored('att_1', 'a.md') as never);
    const start = vi.spyOn(nexus, 'startWorkspaceChatRun').mockResolvedValue(run as never);
    await pick(new File(['oi'], 'a.md', { type: 'text/markdown' }));
    expect(host.textContent).toContain('a.md');
    expect(upload).not.toHaveBeenCalled();
    await write('leia');
    await act(async () => button('Enviar').click());
    await flush();
    expect(start.mock.calls[0]?.[7]).toMatchObject({ attachmentIds: ['att_1'] });
    expect(host.querySelector('[data-state]')).toBeNull();
  });

  it('does not send the message without a file that failed, nor sends a file twice', async () => {
    const upload = vi
      .spyOn(attachments, 'uploadChatAttachment')
      .mockResolvedValueOnce(stored('att_1', 'a.md') as never)
      .mockRejectedValueOnce(new Error('offline'))
      .mockResolvedValueOnce(stored('att_2', 'b.md') as never);
    const start = vi.spyOn(nexus, 'startWorkspaceChatRun').mockResolvedValue(run as never);
    await pick(new File(['1'], 'a.md'), new File(['2'], 'b.md'));
    await write('compare');
    await act(async () => button('Enviar').click());
    await flush();
    expect(start).not.toHaveBeenCalled();
    expect(host.querySelector('[data-state="failed"]')?.textContent).toContain('b.md');
    await act(async () => button('Enviar de novo').click());
    await flush();
    expect(upload).toHaveBeenCalledTimes(3);
    expect(start).toHaveBeenCalledOnce();
    expect(start.mock.calls[0]?.[7]).toMatchObject({ attachmentIds: ['att_1', 'att_2'] });
  });

  it('stops before sending an audio nobody transcribed, and lets the person go on', async () => {
    vi.spyOn(attachments, 'uploadChatAttachment').mockResolvedValue(
      stored('att_a', 'nota.ogg', { kind: 'audio', transcript_error: 'x' }) as never,
    );
    const start = vi.spyOn(nexus, 'startWorkspaceChatRun').mockResolvedValue(run as never);
    await pick(new File(['OggS'], 'nota.ogg', { type: 'audio/ogg' }));
    expect(host.textContent).toContain('Os agentes não ouvem áudio');
    await write('ouça');
    await act(async () => button('Enviar').click());
    await flush();
    expect(start).not.toHaveBeenCalled();
    expect(host.textContent).toContain('não foi transcrito');
    await act(async () => button('Enviar de novo').click());
    await flush();
    expect(start).toHaveBeenCalledOnce();
  });

  it('refuses what the server would refuse, and says which file', async () => {
    await pick(new File(['MZ'], 'app.exe'), new File([], 'vazio.md'));
    expect(host.textContent).toContain('app.exe: este tipo de arquivo não é aceito.');
    expect(host.textContent).toContain('vazio.md: o arquivo está vazio.');
    expect(checkChatFile(new File([new Uint8Array(9 << 20)], 'x.png', { type: 'image/png' }))).toBe(
      'size',
    );
  });
});
