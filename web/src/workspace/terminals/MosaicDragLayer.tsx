import React from 'react';
import type { MosaicDrag } from './useTerminalWindowGestures';

type Box = { x: number; y: number; width: number; height: number };

const place = ({ x, y, width, height }: Box): React.CSSProperties => ({
  left: x,
  top: y,
  width,
  height,
});

/** Shows where a tile came from, where it is and where it would land. */
export const MosaicDragLayer: React.FC<{ drag: MosaicDrag; drop?: Box }> = ({ drag, drop }) => (
  <>
    <div
      className="nx-desktop-mosaic-slot"
      data-kind="origin"
      aria-hidden="true"
      style={place(drag.origin)}
    />
    {drop ? (
      <div
        className="nx-desktop-mosaic-slot"
        data-kind="drop"
        aria-hidden="true"
        style={place(drop)}
      />
    ) : null}
    <div
      className="nx-desktop-mosaic-ghost"
      aria-hidden="true"
      style={place({ ...drag.origin, ...drag.ghost })}
    />
  </>
);
