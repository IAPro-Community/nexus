// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { expect, it, vi } from 'vitest';
import '../../i18n';
import { ProjectsUnavailable } from './ProjectsUnavailable';

it('says that it failed again and keeps the keyboard on the button', async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  const node = document.createElement('div');
  document.body.append(node);
  const root = createRoot(node);
  let finish = () => {};
  const onRetry = vi.fn(() => new Promise<void>((resolve) => (finish = resolve)));
  await act(async () =>
    root.render(<ProjectsUnavailable problem="database" detail="disk" onRetry={onRetry} />),
  );
  const button = node.querySelector('button')!;
  button.focus();
  await act(async () => button.click());
  await act(async () => button.click());
  expect(onRetry).toHaveBeenCalledTimes(1);
  expect(document.activeElement).toBe(button);
  await act(async () => finish());
  expect(node.querySelector('p[role="status"]')?.textContent).toContain('Ainda não deu certo');
  await act(async () => root.unmount());
  node.remove();
  vi.unstubAllGlobals();
});
