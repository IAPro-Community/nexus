import type React from 'react';
import { useState, type RefObject } from 'react';
import type { TileSplitter } from '../arrange';
import { useWorkspacePresentation } from '../WorkspacePresentationProvider';

export type MosaicDrag = {
  viewId: string;
  origin: { x: number; y: number; width: number; height: number };
  ghost: { x: number; y: number };
  pointer: { x: number; y: number };
};

/** Follows the pointer until it is released, even outside the window. */
function track(onMove: (event: PointerEvent) => void, onEnd?: (event: PointerEvent) => void) {
  const finish = (event: PointerEvent) => {
    window.removeEventListener('pointermove', onMove);
    window.removeEventListener('pointerup', finish);
    onEnd?.(event);
  };
  window.addEventListener('pointermove', onMove);
  window.addEventListener('pointerup', finish);
}

/** Moving, resizing and swapping terminals with the pointer. */
export function useTerminalWindowGestures(hostRef: RefObject<HTMLDivElement | null>) {
  const presentation = useWorkspacePresentation();
  const mosaic = presentation.state.mode === 'MOSAIC';
  const [drag, setDrag] = useState<MosaicDrag | null>(null);

  const begin = (viewId: string, event: React.PointerEvent) => {
    const win = presentation.state.windows[viewId];
    if (event.button !== 0 || !win || win.maximized || win.minimized) return null;
    event.preventDefault();
    event.stopPropagation();
    presentation.focus(viewId);
    return win;
  };

  const startMove = (viewId: string, event: React.PointerEvent) => {
    const win = begin(viewId, event);
    if (!win) return;
    const startX = event.clientX;
    const startY = event.clientY;
    const origin = { x: win.x, y: win.y, width: win.width, height: win.height };
    let dragged = false;
    const inWorkspace = (move: PointerEvent) => {
      const rect = hostRef.current?.getBoundingClientRect();
      return { x: move.clientX - (rect?.left ?? 0), y: move.clientY - (rect?.top ?? 0) };
    };
    track(
      (move) => {
        const dx = move.clientX - startX;
        const dy = move.clientY - startY;
        if (!dragged && Math.abs(dx) + Math.abs(dy) < 4) return;
        dragged = true;
        const next = { x: origin.x + dx, y: origin.y + dy };
        if (mosaic) setDrag({ viewId, origin, ghost: next, pointer: inWorkspace(move) });
        else presentation.move(viewId, next.x, next.y);
      },
      (up) => {
        setDrag(null);
        if (mosaic && dragged) presentation.commitMove(viewId, origin, inWorkspace(up));
      },
    );
  };

  const startResize = (viewId: string, event: React.PointerEvent) => {
    if (mosaic) return;
    const win = begin(viewId, event);
    if (!win) return;
    const startX = event.clientX;
    const startY = event.clientY;
    const { width, height } = win;
    track((move) =>
      presentation.resize(
        viewId,
        width + (move.clientX - startX),
        height + (move.clientY - startY),
      ),
    );
  };

  const startSplitter = (splitter: TileSplitter, event: React.PointerEvent) => {
    if (event.button !== 0) return;
    event.preventDefault();
    event.stopPropagation();
    const at = (move: { clientX: number; clientY: number }) =>
      splitter.orientation === 'vertical' ? move.clientX : move.clientY;
    let last = at(event);
    track((move) => {
      const delta = at(move) - last;
      last = at(move);
      if (delta === 0) return;
      presentation.resizeAdjacent(splitter.firstId, splitter.secondId, splitter.orientation, delta);
    });
  };

  return { drag, startMove, startResize, startSplitter };
}
