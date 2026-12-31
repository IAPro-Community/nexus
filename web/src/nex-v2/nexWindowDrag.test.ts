import { describe, expect, it, vi } from 'vitest';
import { NexWindowDrag } from './nexWindowDrag';

const at = (clientX: number, clientY: number, button = 0) => ({
  pointerId: 1,
  button,
  buttons: 1,
  clientX,
  clientY,
});

function setup() {
  const ports = { start: vi.fn() };
  return { ports, drag: new NexWindowDrag(ports) };
}

describe('NexWindowDrag', () => {
  it('keeps a press that barely moves as a click', () => {
    const { ports, drag } = setup();
    drag.down(at(10, 10));
    expect(drag.move(at(12, 13))).toBe(false);
    drag.up();
    expect(drag.consumeClick()).toBe(false);
    expect(ports.start).not.toHaveBeenCalled();
  });

  it('starts the drag once and swallows its click', () => {
    const { ports, drag } = setup();
    drag.down(at(10, 10));
    expect(drag.move(at(20, 10))).toBe(true);
    expect(drag.move(at(40, 10))).toBe(false);
    expect(ports.start).toHaveBeenCalledTimes(1);
    expect(drag.consumeClick()).toBe(true);
    expect(drag.consumeClick()).toBe(false);
  });

  it('forgets a press whose release went to the window manager', () => {
    const { ports, drag } = setup();
    drag.down(at(10, 10));
    drag.move({ ...at(80, 10), buttons: 0 });
    drag.move(at(120, 10));
    expect(ports.start).not.toHaveBeenCalled();
  });

  it('ignores the other buttons and a pointer that was not pressed', () => {
    const { ports, drag } = setup();
    drag.down(at(10, 10, 2));
    drag.move(at(60, 10));
    drag.up();
    drag.move(at(90, 10));
    expect(ports.start).not.toHaveBeenCalled();
  });
});
