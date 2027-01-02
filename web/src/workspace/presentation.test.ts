import { describe, expect, it } from 'vitest';
import {
  commitMosaicMove,
  createPresentationState,
  normalizeTerminalSplitRatio,
  resolveTerminalSplitViews,
  setTerminalSplitOrientation,
  setTerminalSplitRatio,
  setTerminalSplitSecondary,
  setTerminalSplitPrimary,
  setActivePtyView,
  migratePresentationState,
  focusDesktopWindow,
  mosaicDropTargetViewId,
  moveDesktopWindow,
  patchDesktopWindowChrome,
  rearrangeSmart,
  resizeAdjacentDesktopWindows,
  resizeDesktopWindow,
  restoreDesktopWindow,
  setPresentationMode,
  syncDesktopWindows,
  toggleDesktopMaximize,
  toggleDesktopMinimize,
  toggleZenMode,
  setZenMode,
} from './presentation';
import type { WorkspaceSurface } from './model';

const surface = (id: string, type: string = 'terminal', logicalKey = id): WorkspaceSurface => ({
  id,
  viewId: `view:${id}`,
  logicalKey,
  type,
  title: id,
});

describe('workspace presentation', () => {
  it('keys Desktop windows by stable view identity', () => {
    let state = createPresentationState('DESKTOP');
    state = syncDesktopWindows(state, [surface('a'), surface('b')]);
    expect(Object.keys(state.windows).sort()).toEqual(['view:a', 'view:b']);
    const again = syncDesktopWindows(state, [surface('a'), surface('b')]);
    expect(Object.keys(again.windows)).toHaveLength(2);
  });

  it('only syncs terminal and project-shell surfaces', () => {
    let state = createPresentationState('DESKTOP');
    state = syncDesktopWindows(state, [
      surface('a', 'terminal'),
      surface('overview', 'overview'),
      surface('shell', 'project-shell'),
      surface('work', 'work'),
    ]);
    expect(Object.keys(state.windows).sort()).toEqual(['view:a', 'view:shell']);
  });

  it('cascades new windows instead of Smart tiling', () => {
    let state = createPresentationState('DESKTOP');
    state = { ...state, canvas: { x: 8, y: 8, width: 1000, height: 600 } };
    state = syncDesktopWindows(state, [surface('a'), surface('b')]);
    expect(state.windows['view:a'].x).toBe(8);
    expect(state.windows['view:a'].y).toBe(8);
    expect(state.windows['view:b'].x).toBeGreaterThan(state.windows['view:a'].x);
    expect(state.windows['view:b'].y).toBeGreaterThan(state.windows['view:a'].y);
    expect(state.tiled).toBe(false);
  });

  it('opens the review large enough to read a diff, inside the canvas', () => {
    const open = (width: number, height: number) =>
      syncDesktopWindows(
        { ...createPresentationState('DESKTOP'), canvas: { x: 8, y: 8, width, height } },
        [surface('a', 'review')],
      ).windows['view:a'];
    expect(open(1400, 900)).toMatchObject({ width: 960, height: 680 });
    expect(open(700, 500)).toMatchObject({ width: 700, height: 500 });
  });

  it('preserves existing geometry when syncing additional PTYs', () => {
    let state = syncDesktopWindows(
      { ...createPresentationState('DESKTOP'), canvas: { x: 8, y: 8, width: 1000, height: 600 } },
      [surface('a')],
    );
    state = moveDesktopWindow(state, 'view:a', 200, 140);
    const before = { ...state.windows['view:a'] };
    state = syncDesktopWindows(state, [surface('a'), surface('b')]);
    expect(state.windows['view:a'].x).toBe(before.x);
    expect(state.windows['view:a'].y).toBe(before.y);
    expect(state.windows['view:a'].width).toBe(before.width);
    expect(state.windows['view:b']).toBeDefined();
    expect(state.windows['view:b'].x).not.toBe(before.x);
  });

  it('focuses without changing logical view identity', () => {
    let state = syncDesktopWindows(createPresentationState('DESKTOP'), [surface('a')]);
    const before = state.windows['view:a'].viewId;
    state = focusDesktopWindow(state, 'view:a');
    expect(state.windows['view:a'].viewId).toBe(before);
    expect(state.windows['view:a'].zIndex).toBeGreaterThan(0);
    expect(state.activePtyViewId).toBe('view:a');
  });

  it('does not bump z-index when the window is already active and on top', () => {
    let state = syncDesktopWindows(createPresentationState('DESKTOP'), [
      surface('a'),
      surface('b'),
    ]);
    state = focusDesktopWindow(state, 'view:a');
    const again = focusDesktopWindow(state, 'view:a');
    expect(again).toBe(state);
  });

  it('promotes newly synced PTYs to activePtyViewId', () => {
    let state = syncDesktopWindows(createPresentationState('DESKTOP'), [surface('a')]);
    expect(state.activePtyViewId).toBe('view:a');
    state = syncDesktopWindows(state, [surface('a'), surface('b')]);
    expect(state.activePtyViewId).toBe('view:b');
  });

  it('persists free-float moves', () => {
    let state = syncDesktopWindows(createPresentationState('DESKTOP'), [surface('a')]);
    state = moveDesktopWindow(state, 'view:a', 120, 80);
    expect(state.windows['view:a'].x).toBe(120);
    expect(state.windows['view:a'].y).toBe(80);
    expect(state.tiled).toBe(false);
  });

  it('records custom resize as free-float geometry', () => {
    let state = syncDesktopWindows(createPresentationState('DESKTOP'), [surface('a')]);
    state = resizeDesktopWindow(state, 'view:a', 900, 640);
    expect(state.windows['view:a']).toMatchObject({ width: 900, height: 640 });
    expect(state.tiled).toBe(false);
  });

  it('minimizes without rearranging siblings', () => {
    let state = syncDesktopWindows(
      { ...createPresentationState('DESKTOP'), canvas: { x: 8, y: 8, width: 1000, height: 600 } },
      [surface('a'), surface('b')],
    );
    state = moveDesktopWindow(state, 'view:b', 300, 200);
    const beforeB = { ...state.windows['view:b'] };
    state = toggleDesktopMinimize(state, 'view:a');
    expect(state.windows['view:a'].minimized).toBe(true);
    expect(state.windows['view:b'].x).toBe(beforeB.x);
    expect(state.windows['view:b'].y).toBe(beforeB.y);
    state = toggleDesktopMaximize(state, 'view:b');
    expect(state.windows['view:b'].maximized).toBe(true);
  });

  it('rearranges visible windows with cascade helper', () => {
    let state = syncDesktopWindows(
      { ...createPresentationState('DESKTOP'), canvas: { x: 0, y: 0, width: 800, height: 600 } },
      [surface('a'), surface('b'), surface('c')],
    );
    state = rearrangeSmart(state);
    expect(Object.keys(state.windows)).toHaveLength(3);
    expect(state.tiled).toBe(false);
  });

  it('preserves DESKTOP mode on migrate and disables tiled mosaic', () => {
    const migrated = migratePresentationState({
      version: 1,
      mode: 'DESKTOP',
      windows: {
        'view:a': {
          viewId: 'view:a',
          x: 32,
          y: 28,
          width: 720,
          height: 500,
          zIndex: 1,
          minimized: false,
          maximized: false,
        },
      },
      nextZ: 2,
    });
    expect(migrated.version).toBe(2);
    expect(migrated.mode).toBe('DESKTOP');
    expect(migrated.tiled).toBe(false);
    expect(migrated.canvas.width).toBeGreaterThan(0);
  });

  it('drops window chrome only after the logical surface is removed', () => {
    let state = syncDesktopWindows(createPresentationState('DESKTOP'), [
      surface('a'),
      surface('b'),
    ]);
    state = syncDesktopWindows(state, [surface('a')]);
    expect(state.windows['view:a']).toBeDefined();
    expect(state.windows['view:b']).toBeUndefined();
  });

  it('tiles visible windows in MOSAIC and retile on minimize', () => {
    let state = syncDesktopWindows(
      { ...createPresentationState('MOSAIC'), canvas: { x: 8, y: 8, width: 1000, height: 600 } },
      [surface('a'), surface('b')],
    );
    state = setPresentationMode(state, 'MOSAIC');
    expect(state.mode).toBe('MOSAIC');
    expect(state.tiled).toBe(true);
    expect(state.windows['view:a'].width + state.windows['view:b'].width).toBeGreaterThan(500);
    const beforeA = { ...state.windows['view:a'] };
    state = toggleDesktopMinimize(state, 'view:b');
    expect(state.windows['view:b'].minimized).toBe(true);
    expect(state.windows['view:a'].width).toBeGreaterThan(beforeA.width);
    expect(state.windows['view:a'].height).toBe(state.canvas.height);
    state = toggleDesktopMinimize(state, 'view:b');
    expect(state.windows['view:b'].minimized).toBe(false);
    expect(state.windows['view:a'].y + state.windows['view:a'].height).toBeLessThanOrEqual(
      state.canvas.y + state.canvas.height,
    );
  });

  it('restores a minimized window in one dispatch (desktop)', () => {
    let state = syncDesktopWindows(
      { ...createPresentationState('DESKTOP'), canvas: { x: 8, y: 8, width: 1000, height: 600 } },
      [surface('a'), surface('b')],
    );
    state = toggleDesktopMinimize(state, 'view:a');
    expect(state.windows['view:a'].minimized).toBe(true);
    state = restoreDesktopWindow(state, 'view:a');
    expect(state.windows['view:a'].minimized).toBe(false);
    expect(state.activePtyViewId).toBe('view:a');
  });

  it('restores a minimized tile and retiles mosaic', () => {
    let state = syncDesktopWindows(
      { ...createPresentationState('MOSAIC'), canvas: { x: 8, y: 8, width: 1000, height: 600 } },
      [surface('a'), surface('b')],
    );
    state = setPresentationMode(state, 'MOSAIC');
    state = toggleDesktopMinimize(state, 'view:b');
    expect(state.windows['view:b'].minimized).toBe(true);
    state = restoreDesktopWindow(state, 'view:b');
    expect(state.windows['view:b'].minimized).toBe(false);
    expect(state.tiled).toBe(true);
    expect(state.windows['view:a'].y + state.windows['view:a'].height).toBeLessThanOrEqual(
      state.canvas.y + state.canvas.height,
    );
  });

  it('restore on a visible window only focuses', () => {
    let state = syncDesktopWindows(createPresentationState('DESKTOP'), [
      surface('a'),
      surface('b'),
    ]);
    const before = state.windows['view:a'];
    state = restoreDesktopWindow(state, 'view:a');
    expect(state.windows['view:a'].minimized).toBe(false);
    expect(state.windows['view:a'].x).toBe(before.x);
    expect(state.activePtyViewId).toBe('view:a');
  });

  it('restore on unknown view is a no-op (never dangles activePtyViewId)', () => {
    let state = syncDesktopWindows(createPresentationState('DESKTOP'), [surface('a')]);
    const before = state;
    state = restoreDesktopWindow(state, 'view:missing');
    expect(state).toBe(before);
    expect(state.activePtyViewId).not.toBe('view:missing');
  });

  it('resizes adjacent mosaic tiles and supports free mosaic move/swap', () => {
    let state = setPresentationMode(
      syncDesktopWindows(
        { ...createPresentationState('DESKTOP'), canvas: { x: 0, y: 0, width: 800, height: 400 } },
        [surface('a'), surface('b')],
      ),
      'MOSAIC',
    );
    const left = state.windows['view:a'];
    const right = state.windows['view:b'];
    state = resizeAdjacentDesktopWindows(state, 'view:a', 'view:b', 'vertical', 40);
    expect(state.windows['view:a'].width).toBe(left.width + 40);
    expect(state.windows['view:b'].width).toBe(right.width - 40);
    const reversed = resizeAdjacentDesktopWindows(state, 'view:b', 'view:a', 'vertical', 20);
    expect(reversed.windows['view:a'].width).toBe(left.width + 60);
    expect(reversed.windows['view:b'].width).toBe(right.width - 60);
    expect(reversed.windows['view:a'].x).toBeLessThan(reversed.windows['view:b'].x);

    const origin = {
      x: state.windows['view:a'].x,
      y: state.windows['view:a'].y,
      width: state.windows['view:a'].width,
      height: state.windows['view:a'].height,
    };
    const targetGeom = {
      x: state.windows['view:b'].x,
      y: state.windows['view:b'].y,
      width: state.windows['view:b'].width,
      height: state.windows['view:b'].height,
    };
    const pointer = { x: targetGeom.x + 10, y: targetGeom.y + 10 };
    const parked = moveDesktopWindow(state, 'view:a', targetGeom.x + 10, targetGeom.y + 10);
    expect(parked.windows['view:a'].x).toBe(origin.x);
    expect(mosaicDropTargetViewId(state, 'view:a', pointer)).toBe('view:b');
    state = commitMosaicMove(state, 'view:a', origin, pointer);
    expect(state.windows['view:a'].x).toBe(targetGeom.x);
    expect(state.windows['view:b'].x).toBe(origin.x);
  });

  it('names the mosaic drop target from the pointer, not by stacking tiles', () => {
    const state = setPresentationMode(
      syncDesktopWindows(
        { ...createPresentationState('DESKTOP'), canvas: { x: 0, y: 0, width: 800, height: 400 } },
        [surface('a'), surface('b')],
      ),
      'MOSAIC',
    );
    const target = state.windows['view:b'];
    const before = { ...state.windows['view:a'] };
    expect(mosaicDropTargetViewId(state, 'view:a', { x: target.x + 10, y: target.y + 10 })).toBe(
      'view:b',
    );
    expect(state.windows['view:a'].x).toBe(before.x);
    expect(state.windows['view:a'].y).toBe(before.y);
  });

  it('selects a mosaic tile without raising it over neighbors', () => {
    let state = setPresentationMode(
      syncDesktopWindows(
        { ...createPresentationState('DESKTOP'), canvas: { x: 0, y: 0, width: 800, height: 400 } },
        [surface('a'), surface('b')],
      ),
      'MOSAIC',
    );
    const zA = state.windows['view:a'].zIndex;
    const zB = state.windows['view:b'].zIndex;
    state = focusDesktopWindow(state, 'view:b');
    expect(state.activePtyViewId).toBe('view:b');
    expect(state.windows['view:a'].zIndex).toBe(zA);
    expect(state.windows['view:b'].zIndex).toBe(zB);
    expect(state.windows['view:a'].x).not.toBe(state.windows['view:b'].x);
  });

  it('persists mosaic chrome across migrate and pack', () => {
    const migrated = migratePresentationState({
      version: 2,
      mode: 'MOSAIC',
      windows: {
        'view:a': {
          viewId: 'view:a',
          x: 0,
          y: 0,
          width: 400,
          height: 400,
          zIndex: 1,
          minimized: false,
          maximized: false,
          customTitle: 'Ops',
          allowAiTitle: false,
          accent: '#38bdf8',
          icon: '⚡',
        },
      },
      nextZ: 2,
      canvas: { x: 0, y: 0, width: 800, height: 400 },
      tiled: true,
    });
    expect(migrated.windows['view:a'].customTitle).toBe('Ops');
    expect(migrated.windows['view:a'].allowAiTitle).toBe(false);
    expect(migrated.windows['view:a'].accent).toBe('#38bdf8');
    expect(migrated.windows['view:a'].icon).toBe('⚡');
  });

  it('migrates MOSAIC mode', () => {
    const migrated = migratePresentationState({
      version: 2,
      mode: 'MOSAIC',
      windows: {},
      nextZ: 1,
    });
    expect(migrated.mode).toBe('MOSAIC');
    expect(migrated.desktopLayout.windows).toEqual({});
    expect(migrated.mosaicLayout.windows).toEqual({});
  });

  it('cascades when leaving mosaic for windows and restores both layouts on toggle', () => {
    let state = setPresentationMode(
      syncDesktopWindows(
        { ...createPresentationState('DESKTOP'), canvas: { x: 0, y: 0, width: 800, height: 400 } },
        [surface('a'), surface('b')],
      ),
      'MOSAIC',
    );
    state = resizeAdjacentDesktopWindows(state, 'view:a', 'view:b', 'vertical', 60);
    const mosaicA = { ...state.windows['view:a'] };
    const mosaicB = { ...state.windows['view:b'] };

    state = setPresentationMode(state, 'DESKTOP');
    expect(state.tiled).toBe(false);
    expect(state.windows['view:a'].width).toBe(640);
    expect(state.windows['view:b'].x).toBeGreaterThan(state.windows['view:a'].x);
    expect(state.windows['view:a'].width).not.toBe(mosaicA.width);
    expect(state.windows['view:b'].width).not.toBe(mosaicB.width);
    const floated = moveDesktopWindow(state, 'view:a', 120, 64);
    const desktopA = { ...floated.windows['view:a'] };

    state = setPresentationMode(floated, 'MOSAIC');
    expect(state.windows['view:a'].width).toBe(mosaicA.width);
    expect(state.windows['view:a'].x).toBe(mosaicA.x);
    expect(state.windows['view:b'].width).toBe(mosaicB.width);

    state = setPresentationMode(state, 'DESKTOP');
    expect(state.windows['view:a'].x).toBe(desktopA.x);
    expect(state.windows['view:a'].y).toBe(desktopA.y);
    expect(state.windows['view:a'].width).toBe(desktopA.width);
  });

  it('keeps window chrome in TABS and after switching presentation', () => {
    let state = syncDesktopWindows(createPresentationState('TABS'), [surface('a')]);
    state = patchDesktopWindowChrome(state, 'view:a', {
      customTitle: 'Ops',
      allowAiTitle: false,
      accent: '#38bdf8',
      icon: '⚡',
    });
    expect(state.windows['view:a'].customTitle).toBe('Ops');
    expect(state.windows['view:a'].allowAiTitle).toBe(false);
    state = setPresentationMode(state, 'DESKTOP');
    expect(state.windows['view:a'].customTitle).toBe('Ops');
    expect(state.windows['view:a'].icon).toBe('⚡');
    expect(state.windows['view:a'].allowAiTitle).toBe(false);
    state = setPresentationMode(state, 'MOSAIC');
    expect(state.windows['view:a'].customTitle).toBe('Ops');
    expect(state.windows['view:a'].allowAiTitle).toBe(false);
    state = patchDesktopWindowChrome(state, 'view:a', { allowAiTitle: true });
    expect(state.windows['view:a'].customTitle).toBe('Ops');
    expect(state.windows['view:a'].allowAiTitle).toBe(true);
  });

  it('supports toggling and persisting zenMode (Focus Mode)', () => {
    let state = createPresentationState('TABS');
    expect(state.zenMode).toBe(false);

    state = toggleZenMode(state);
    expect(state.zenMode).toBe(true);

    state = toggleZenMode(state);
    expect(state.zenMode).toBe(false);

    state = setZenMode(state, true);
    expect(state.zenMode).toBe(true);

    const migrated = migratePresentationState({ ...state, zenMode: true });
    expect(migrated.zenMode).toBe(true);
  });
});

describe('persistent PTY split mode', () => {
  it('migrates older layouts without losing terminal modes', () => {
    const old = createPresentationState('TABS');
    const migrated = migratePresentationState({
      ...old,
      splitRatio: undefined,
      splitOrientation: undefined,
    });
    expect(migrated.mode).toBe('TABS');
    expect(migrated.splitRatio).toBe(0.5);
    expect(migrated.splitOrientation).toBe('vertical');
  });
  it('persists orientation, secondary identity and bounded ratio', () => {
    let state = syncDesktopWindows(createPresentationState('SPLIT'), [surface('a'), surface('b')]);
    state = setTerminalSplitOrientation(state, 'horizontal');
    state = setTerminalSplitRatio(state, 0.72);
    state = setTerminalSplitPrimary(state, 'view:b');
    state = setTerminalSplitSecondary(state, 'view:a');
    state = setActivePtyView(state, 'view:a');
    const restored = migratePresentationState(JSON.parse(JSON.stringify(state)));
    expect(restored.splitOrientation).toBe('horizontal');
    expect(restored.splitRatio).toBe(0.72);
    expect(restored.splitPrimaryViewId).toBe('view:b');
    expect(resolveTerminalSplitViews(restored, ['view:a', 'view:b'])).toEqual({
      primary: 'view:b',
      secondary: 'view:a',
    });
    expect(normalizeTerminalSplitRatio(9)).toBe(0.8);
    expect(normalizeTerminalSplitRatio(Number.NaN)).toBe(0.5);
  });
  it('never displays missing or duplicate PTY view IDs', () => {
    const state = {
      ...createPresentationState('SPLIT'),
      activePtyViewId: 'b',
      splitSecondaryViewId: 'b',
    };
    expect(resolveTerminalSplitViews(state, ['a', 'b'])).toEqual({ primary: 'b', secondary: 'a' });
    expect(resolveTerminalSplitViews(state, ['a'])).toEqual({ primary: 'a', secondary: '' });
    const stable = { ...state, splitPrimaryViewId: 'a', splitSecondaryViewId: 'b' };
    expect(resolveTerminalSplitViews({ ...stable, activePtyViewId: 'b' }, ['a', 'b'])).toEqual({
      primary: 'a',
      secondary: 'b',
    });
  });
});
