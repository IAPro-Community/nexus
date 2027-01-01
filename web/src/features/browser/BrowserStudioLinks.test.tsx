// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { Agent } from '../../types';
import { BrowserStudioLinks } from './BrowserStudioLinks';

describe('BrowserStudioLinks', () => {
  it('opens the chosen agent inspector and the code changes', async () => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    const host = document.body.appendChild(document.createElement('div'));
    const root = createRoot(host);
    const inspect = vi.fn();
    const review = vi.fn();
    const agents = [
      { id: 'a1', name: 'Um' },
      { id: 'a2', name: 'Dois' },
    ] as Agent[];
    await act(async () =>
      root.render(
        <BrowserStudioLinks
          agents={agents}
          selectedId="a2"
          onInspectAgent={inspect}
          onReview={review}
        />,
      ),
    );
    const [inspector, changes] = [...host.querySelectorAll('button')];
    await act(async () => inspector.click());
    await act(async () => changes.click());
    expect(inspect).toHaveBeenCalledWith(agents[1]);
    expect(review).toHaveBeenCalled();
    act(() => root.unmount());
    host.remove();
    vi.unstubAllGlobals();
  });
});
