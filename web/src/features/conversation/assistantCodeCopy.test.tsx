// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { AssistantMarkdown } from './assistantMarkdown';

(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

describe('copying one block of code', () => {
  let host: HTMLDivElement;
  let root: Root;
  const writeText = vi.fn().mockResolvedValue(undefined);

  beforeEach(() => {
    host = document.createElement('div');
    document.body.append(host);
    root = createRoot(host);
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
    writeText.mockClear();
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
  });

  const buttons = () => [...host.querySelectorAll<HTMLButtonElement>('[data-copy-code]')];

  // A trailing line break would run the command the moment it is pasted.
  it('copies the code alone, once per block, and again after the text grows', async () => {
    const first = 'Rode:\n\n```sh\nmake test\n```';
    await act(async () => root.render(<AssistantMarkdown text={first} />));
    expect(buttons()).toHaveLength(1);
    await act(async () => buttons()[0].click());
    expect(writeText).toHaveBeenLastCalledWith('make test');

    await act(async () =>
      root.render(<AssistantMarkdown text={`${first}\n\ndepois\n\n\`\`\`\ngit push\n\`\`\``} />),
    );
    expect(buttons()).toHaveLength(2);
    await act(async () => buttons()[1].click());
    expect(writeText).toHaveBeenLastCalledWith('git push');
  });

  // Marking the whole answer as copied renders it again.
  it('keeps the code buttons after the whole answer is copied', async () => {
    await act(async () => root.render(<AssistantMarkdown text={'```\nx\n```'} />));
    const whole = host.querySelector<HTMLButtonElement>('button:not([data-copy-code])')!;
    await act(async () => whole.click());
    expect(buttons()).toHaveLength(1);
  });

  it('offers nothing where the browser cannot copy', async () => {
    Object.defineProperty(navigator, 'clipboard', { value: undefined, configurable: true });
    await act(async () => root.render(<AssistantMarkdown text={'```\nx\n```'} />));
    expect(host.querySelector('button')).toBeNull();
  });
});
