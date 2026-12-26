// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { ProductTour } from './ProductTour';

let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;
let target: HTMLButtonElement;
let top = 10;

const frame = () =>
  act(async () => {
    await new Promise((resolve) => window.requestAnimationFrame(resolve));
    await new Promise((resolve) => window.requestAnimationFrame(resolve));
  });
const render = (open: boolean, onClose: () => void = () => undefined) =>
  act(async () =>
    root.render(
      <ProductTour open={open} onClose={onClose} steps={steps} targetScope={container} />,
    ),
  );
const steps = [{ id: 'one', target: '[data-tour="one"]', title: 'tour.next', body: 'tour.back' }];

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.stubGlobal('matchMedia', () => ({ matches: true }));
  container = document.createElement('div');
  target = document.createElement('button');
  target.dataset.tour = 'one';
  target.scrollIntoView = () => undefined;
  top = 10;
  const box = () => ({ top, left: 20, width: 100, height: 30, bottom: top + 30, right: 120 });
  target.getBoundingClientRect = () => box() as DOMRect;
  target.getClientRects = () => [box()] as unknown as DOMRectList;
  const host = document.createElement('div');
  container.append(target, host);
  document.body.append(container);
  root = createRoot(host);
});

afterEach(async () => {
  await act(async () => root.unmount());
  container.remove();
  vi.unstubAllGlobals();
});

describe('ProductTour', () => {
  it('follows a target moved by content that finished loading above it', async () => {
    await render(true);
    const highlight = () => container.querySelector<HTMLElement>('.nx-tour-highlight')?.style.top;
    expect(highlight()).toBe('6px');
    top = 60;
    await frame();
    expect(highlight()).toBe('56px');
  });

  it('reclaims the focus lost when the menu that opened it unmounts', async () => {
    await render(true);
    await frame();
    const menuItem = document.createElement('button');
    document.body.append(menuItem);
    menuItem.focus();
    await frame();
    expect(document.activeElement).toBe(menuItem);
    menuItem.remove();
    await frame();
    expect(document.activeElement).toBe(container.querySelector('[role="dialog"]'));
  });

  it('takes focus, closes on Escape and returns to the presented control', async () => {
    const onClose = vi.fn();
    await render(true, onClose);
    await frame();
    const dialog = container.querySelector('[role="dialog"]');
    expect(document.activeElement).toBe(dialog);
    dialog?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    expect(onClose).toHaveBeenCalledOnce();
    await render(false, onClose);
    expect(document.activeElement).toBe(target);
  });
});
