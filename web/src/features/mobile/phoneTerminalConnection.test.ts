import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  PhoneTerminalConnection,
  phoneReconnectDelay,
  type PhoneTerminalFate,
  type PhoneTerminalStatus,
} from './phoneTerminalConnection';

class FakeSocket {
  readyState = 1;
  sent: Array<Record<string, unknown>> = [];
  onopen: (() => void) | null = null;
  onmessage: ((event: { data: string }) => void) | null = null;
  onclose: (() => void) | null = null;
  send(data: string) {
    this.sent.push(JSON.parse(data));
  }
  close() {
    this.readyState = 3;
  }
  frame(payload: Record<string, unknown>) {
    this.onmessage?.({ data: JSON.stringify(payload) });
  }
  drop() {
    this.readyState = 3;
    this.onclose?.();
  }
}

function setup(fate: PhoneTerminalFate = 'retry') {
  const sockets: FakeSocket[] = [];
  const statuses: PhoneTerminalStatus[] = [];
  const events = {
    onOutput: vi.fn(),
    onReset: vi.fn(),
    onSize: vi.fn(),
    onRuntimeChanged: vi.fn(),
  };
  const connection = new PhoneTerminalConnection({
    ...events,
    onStatus: (status) => statuses.push(status),
    fate: () => Promise.resolve(fate),
    createSocket: () => {
      const socket = new FakeSocket();
      sockets.push(socket);
      return socket as unknown as WebSocket;
    },
  });
  connection.open();
  return { connection, sockets, statuses, events };
}

describe('phone terminal connection', () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it('only watches until asked, and gives control back', () => {
    const { connection, sockets, statuses } = setup();
    sockets[0].onopen?.();
    sockets[0].frame({ type: 'lease', role: 'VIEW_ONLY' });
    expect(sockets[0].sent).toEqual([]);
    expect(connection.send('ls')).toBe(false);
    connection.resize({ rows: 20, cols: 40 });
    expect(sockets[0].sent).toEqual([]);

    connection.acquire();
    sockets[0].frame({ type: 'lease', role: 'CONTROL' });
    expect(connection.send('ls')).toBe(true);
    connection.release();
    expect(sockets[0].sent.map((message) => message.type)).toEqual([
      'lease_acquire',
      'input',
      'lease_release',
    ]);
    expect(statuses).toEqual(['watching', 'typing', 'watching']);
  });

  it('comes back watching and never repeats what was typed', async () => {
    const { connection, sockets, statuses, events } = setup();
    connection.acquire();
    sockets[0].frame({ type: 'lease', role: 'CONTROL' });
    connection.send('rm -r build\r');
    sockets[0].drop();
    expect(connection.send('again')).toBe(false);
    await vi.advanceTimersByTimeAsync(phoneReconnectDelay(0));
    expect(sockets).toHaveLength(2);
    sockets[1].onopen?.();
    sockets[1].frame({ type: 'lease', role: 'VIEW_ONLY' });
    expect(events.onReset).toHaveBeenCalledTimes(1);
    expect(sockets[1].sent).toEqual([]);
    expect(statuses.at(-1)).toBe('watching');
  });

  it.each(['ended', 'revoked'] as const)('does not insist when it is %s', async (fate) => {
    const { connection, sockets, statuses } = setup(fate);
    sockets[0].drop();
    await vi.advanceTimersByTimeAsync(60000);
    connection.resumeIfLost();
    expect(sockets).toHaveLength(1);
    expect(statuses.at(-1)).toBe(fate);
  });

  it('waits longer each time, up to a limit', () => {
    expect([0, 1, 2].map(phoneReconnectDelay)).toEqual([500, 1000, 2000]);
    expect(phoneReconnectDelay(20)).toBe(15000);
  });

  it('gives control back when the screen closes', () => {
    const { connection, sockets } = setup();
    sockets[0].frame({ type: 'lease', role: 'CONTROL' });
    connection.dispose();
    expect(sockets[0].sent).toEqual([{ type: 'lease_release' }]);
    expect(sockets[0].readyState).toBe(3);
  });

  it('reports the size of the computer and the next generation', () => {
    const { sockets, events } = setup();
    sockets[0].frame({ type: 'size', rows: 50, cols: 190 });
    sockets[0].frame({ type: 'size' });
    expect(events.onSize).toHaveBeenCalledTimes(1);
    expect(events.onSize).toHaveBeenCalledWith({ rows: 50, cols: 190 });
    sockets[0].frame({ type: 'runtime_changed', data: '{"new_runtime_id":"rt-2"}' });
    expect(events.onRuntimeChanged).toHaveBeenCalledWith('rt-2');
  });
});
