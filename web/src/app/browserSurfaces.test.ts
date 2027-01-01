import { describe, expect, it } from 'vitest';
import {
  browserSurface,
  isPtySurface,
  isWorkspaceWindowSurface,
  projectShellSurface,
  reviewSurface,
  inspectorSurface,
} from './surfaces';
import {
  isDesktopFloatingSurface,
  createPresentationState,
  syncDesktopWindows,
} from '../workspace/presentation';

describe('Browser inside terminal workspace', () => {
  it('creates unique browser windows without classifying them as PTYs', () => {
    const first = browserSurface('p1');
    const second = browserSurface('p1');
    expect(first.id).not.toBe(second.id);
    expect(first.type).toBe('browser');
    expect(isPtySurface(first)).toBe(false);
    expect(isWorkspaceWindowSurface(first)).toBe(true);
  });
  it('coexists with a terminal in the desktop window registry', () => {
    const browser = browserSurface('p1');
    const shell = projectShellSurface('p1', 'runtime-one');
    const state = syncDesktopWindows(createPresentationState('DESKTOP'), [browser, shell]);
    expect(Object.keys(state.windows)).toHaveLength(2);
    expect(state.windows[browser.viewId!]).toBeDefined();
    expect(state.windows[shell.viewId!]).toBeDefined();
  });
  it('keeps one review window per project beside the terminal', () => {
    const review = reviewSurface('p1', 'Revisão');
    const shell = projectShellSurface('p1', 'runtime-one');
    expect(reviewSurface('p1', 'Review').id).toBe(review.id);
    expect(reviewSurface('p2', 'Revisão').id).not.toBe(review.id);
    expect(isPtySurface(review)).toBe(false);
    expect(isWorkspaceWindowSurface(review)).toBe(true);
    const state = syncDesktopWindows(createPresentationState('DESKTOP'), [review, shell]);
    expect(state.windows[review.viewId!]).toBeDefined();
    expect(state.windows[shell.viewId!]).toBeDefined();
  });
  it('keeps one inspector window per agent beside the terminal', () => {
    const inspector = inspectorSurface('p1', 'a1', 'Inspetor · Backend');
    const shell = projectShellSurface('p1', 'runtime-one');
    expect(inspectorSurface('p1', 'a1', 'Outro título').id).toBe(inspector.id);
    expect(inspectorSurface('p1', 'a2', 'x').id).not.toBe(inspector.id);
    expect(inspector.data?.agentId).toBe('a1');
    expect(isPtySurface(inspector)).toBe(false);
    expect(isWorkspaceWindowSurface(inspector)).toBe(true);
    expect(isDesktopFloatingSurface(inspector)).toBe(true);
    const state = syncDesktopWindows(createPresentationState('DESKTOP'), [inspector, shell]);
    expect(state.windows[inspector.viewId!]).toBeDefined();
  });
});
