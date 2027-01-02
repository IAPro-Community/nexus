import { useEffect, useMemo, useRef, type PointerEvent, type RefObject } from 'react';
import { nexDesktopDragPorts, NexWindowDrag } from './nexWindowDrag';
import type { NexRigCanvas } from './motion/nexRigCanvas';

const STROKE_TRAVEL_PX = 90;
const STROKE_WINDOW_MS = 700;
const HELD_POLL_MS = 60;

/** Turns the mouse over Nex into looking, petting, carrying and poking. */
export function useNexPointer(rig: RefObject<NexRigCanvas | null>, onActivate?: () => void) {
  const drag = useRef(new NexWindowDrag(nexDesktopDragPorts));
  const held = useRef<ReturnType<typeof setInterval> | null>(null);
  const activate = useRef(onActivate);
  activate.current = onActivate;

  const stop = useRef(() => {
    if (held.current === null) return;
    clearInterval(held.current);
    held.current = null;
    const now = rig.current?.now;
    if (now !== undefined) rig.current?.brain.drop(now);
  });
  useEffect(() => {
    const release = stop.current;
    return release;
  }, []);

  return useMemo(() => {
    let travel = 0;
    let travelSince = 0;
    let last: { x: number; y: number } | null = null;

    /** The window manager owns the mouse while it moves the window, so watch the window. */
    const hold = () => {
      if (held.current !== null || !rig.current) return;
      rig.current.brain.grab(rig.current.now);
      let x = window.screenX;
      let y = window.screenY;
      held.current = setInterval(() => {
        rig.current?.sway(window.screenX - x, window.screenY - y);
        x = window.screenX;
        y = window.screenY;
      }, HELD_POLL_MS);
    };

    const rub = (event: PointerEvent, ny: number) => {
      if (event.timeStamp - travelSince > STROKE_WINDOW_MS) {
        travel = 0;
        travelSince = event.timeStamp;
      }
      if (last && ny < 0.2) travel += Math.hypot(event.clientX - last.x, event.clientY - last.y);
      last = { x: event.clientX, y: event.clientY };
      if (travel < STROKE_TRAVEL_PX || !rig.current) return;
      rig.current.brain.stroke(rig.current.now);
      travel = STROKE_TRAVEL_PX / 2;
      travelSince = event.timeStamp;
    };

    return {
      onPointerDown: (event: PointerEvent<HTMLElement>) => drag.current.down(event),
      onPointerUp: () => {
        drag.current.up();
        stop.current();
      },
      onPointerCancel: () => {
        drag.current.up();
        stop.current();
      },
      onPointerMove: (event: PointerEvent<HTMLElement>) => {
        if (drag.current.move(event)) {
          hold();
          return;
        }
        if (event.buttons === 0) stop.current();
        const box = event.currentTarget.getBoundingClientRect();
        const nx = ((event.clientX - box.left) / Math.max(1, box.width) - 0.5) * 2;
        const ny = ((event.clientY - box.top) / Math.max(1, box.height) - 0.5) * 2;
        rig.current?.brain.look({ yaw: nx * 0.55, pitch: (ny + 0.2) * 0.3 }, rig.current.now);
        rub(event, ny);
      },
      onPointerLeave: () => {
        last = null;
        travel = 0;
        rig.current?.brain.leave(rig.current.now);
      },
      onClick: () => {
        if (drag.current.consumeClick()) return;
        rig.current?.brain.poke(rig.current.now);
        activate.current?.();
      },
    };
  }, [rig]);
}
