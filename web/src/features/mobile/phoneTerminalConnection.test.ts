import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  PhoneTerminalConnection,
  phoneTerminalFateFromStatus,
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
    onPromotion: vi.fn(),
    onError: vi.fn(),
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

  it('keeps the session and draft recoverable after ambiguous HTTP refusals', () => {
    expect(phoneTerminalFateFromStatus(401)).toBe('retry');
    expect(phoneTerminalFateFromStatus(403)).toBe('retry');
    expect(phoneTerminalFateFromStatus(429)).toBe('retry');
    expect(phoneTerminalFateFromStatus(530)).toBe('retry');
    expect(phoneTerminalFateFromStatus(404)).toBe('ended');
  });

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

  it('reports when a Mission admission temporarily blocks taking terminal control', () => {
    const { connection, sockets, events, statuses } = setup();
    connection.acquire();
    sockets[0].frame({
      type: 'lease',
      role: 'VIEW_ONLY',
      code: 'MISSION_ADMISSION_IN_PROGRESS',
    });

    expect(statuses.at(-1)).toBe('watching');
    expect(events.onError).toHaveBeenLastCalledWith('MISSION_ADMISSION_IN_PROGRESS');

    sockets[0].frame({
      type: 'lease',
      role: 'VIEW_ONLY',
      code: 'MISSION_ADMISSION_RELEASED',
    });
    expect(events.onError).toHaveBeenLastCalledWith('MISSION_ADMISSION_RELEASED');

    sockets[0].frame({ type: 'lease', role: 'CONTROL' });
    expect(events.onError).toHaveBeenLastCalledWith('');
    expect(statuses.at(-1)).toBe('typing');
  });

  it('answers a pending promotion only through the explicit confirmation message', () => {
    const { connection, sockets } = setup();
    connection.acquire();
    sockets[0].frame({ type: 'lease', role: 'CONTROL' });

    expect(connection.answerPromotion('y')).toBe(true);
    expect(sockets[0].sent.at(-1)).toEqual({ type: 'promotion_answer', data: 'y' });
  });

  it('can cancel an admission restored on a watching connection', () => {
    const { connection, sockets } = setup();
    sockets[0].frame({ type: 'promotion', role: 'STARTING', id: 'mission-1' });

    expect(connection.cancelMissionAdmission()).toBe(true);
    expect(sockets[0].sent.at(-1)).toEqual({ type: 'mission_cancel' });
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

  describe('confirmed delivery', () => {
    const typing = (acks: boolean) => {
      const context = setup();
      context.connection.acquire();
      context.sockets[0].frame({ type: 'lease', role: 'CONTROL', acks });
      return context;
    };
    const lastId = (socket: FakeSocket) => socket.sent.at(-1)?.id;

    it('is delivered only when the computer says so', async () => {
      const { connection, sockets } = typing(true);
      const outcome = vi.fn();
      void connection.deliver('hello').then(outcome);
      await vi.advanceTimersByTimeAsync(0);
      expect(outcome).not.toHaveBeenCalled();
      sockets[0].frame({ type: 'input_ack', id: lastId(sockets[0]) });
      await vi.advanceTimersByTimeAsync(0);
      expect(outcome).toHaveBeenCalledWith('delivered');
    });

    it('uses a new durable receipt namespace after a connection is recreated', async () => {
      const first = typing(true);
      const firstDelivery = first.connection.deliver('first command');
      const firstId = lastId(first.sockets[0]);
      first.sockets[0].frame({ type: 'input_ack', id: firstId });
      await expect(firstDelivery).resolves.toBe('delivered');

      const afterReload = typing(true);
      const nextDelivery = afterReload.connection.deliver('next command');
      const nextId = lastId(afterReload.sockets[0]);
      expect(nextId).not.toBe(firstId);
      expect(nextId).toMatch(/^phone-[0-9a-f]{32}-1$/i);
      afterReload.sockets[0].frame({ type: 'input_ack', id: nextId });
      await expect(nextDelivery).resolves.toBe('delivered');
    });

    it('is unsent when the computer refuses it', async () => {
      const { connection, sockets } = typing(true);
      const outcome = connection.deliver('hello');
      sockets[0].frame({ type: 'input_rejected', id: lastId(sockets[0]) });
      await expect(outcome).resolves.toBe('unsent');
    });

    it('keeps waiting through a slow Mission admission and settles from its result', async () => {
      const { connection, sockets } = typing(true);
      const outcome = connection.deliver('\r');
      const id = lastId(sockets[0]) as string;
      sockets[0].frame({ type: 'promotion', role: 'STARTING', id });
      for (let elapsed = 0; elapsed < 27_000; elapsed += 9_000) {
        await vi.advanceTimersByTimeAsync(9_000);
        sockets[0].frame({ type: 'promotion', role: 'STARTING', id });
      }
      sockets[0].frame({ type: 'promotion', role: 'PROMOTED', id });
      await expect(outcome).resolves.toBe('delivered');
    });

    it('keeps the distinction between blocked and ambiguous Mission admission', async () => {
      const known = typing(true);
      const rejected = known.connection.deliver('\r');
      const knownId = lastId(known.sockets[0]) as string;
      known.sockets[0].frame({
        type: 'promotion',
        role: 'BLOCKED',
        code: 'MISSION_ADMISSION_BLOCKED',
        id: knownId,
      });
      await expect(rejected).resolves.toBe('unsent');

      const unknown = typing(true);
      const uncertain = unknown.connection.deliver('\r');
      const unknownId = lastId(unknown.sockets[0]) as string;
      unknown.sockets[0].frame({
        type: 'promotion',
        role: 'BLOCKED',
        code: 'MISSION_ADMISSION_UNKNOWN',
        id: unknownId,
      });
      await expect(uncertain).resolves.toBe('unconfirmed');
    });

    it('keeps a canceled Mission prompt unsent before the rejection acknowledgement', async () => {
      const { connection, sockets } = typing(true);
      const outcome = connection.deliver('\r');
      const id = lastId(sockets[0]) as string;

      sockets[0].frame({
        type: 'promotion',
        role: 'CANCELLED',
        code: 'MISSION_ADMISSION_CANCELLED',
        id,
      });
      sockets[0].frame({ type: 'input_rejected', id });

      await expect(outcome).resolves.toBe('unsent');
    });

    it.each(['the connection drops', 'no answer arrives'])(
      'is unconfirmed, and never resent, when %s',
      async (failure) => {
        const { connection, sockets } = typing(true);
        const outcome = connection.deliver('hello');
        if (failure === 'the connection drops') sockets[0].drop();
        await vi.advanceTimersByTimeAsync(10_000);
        await expect(outcome).resolves.toBe('unconfirmed');
        sockets.slice(1).forEach((socket) => expect(socket.sent).toEqual([]));
      },
    );

    it('keeps the draft when a computer cannot confirm delivery', async () => {
      const { connection, sockets } = typing(false);
      await expect(connection.deliver('hello')).resolves.toBe('unconfirmed');
      expect(sockets[0].sent.at(-1)).toEqual({ type: 'input', data: 'hello' });
    });

    it('is unsent without control of the terminal', async () => {
      const { connection } = setup();
      await expect(connection.deliver('hello')).resolves.toBe('unsent');
    });

    it('reports a synchronous socket write failure as unsent', async () => {
      const { connection, sockets } = typing(true);
      sockets[0].send = () => {
        throw new Error('socket is closing');
      };
      await expect(connection.deliver('hello')).resolves.toBe('unsent');
    });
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

  it('surfaces promotion and terminal-control errors to the phone UI', () => {
    const { connection, sockets, events } = setup();
    sockets[0].frame({
      type: 'promotion',
      role: 'BLOCKED',
      code: 'MISSION_ADMISSION_BLOCKED',
      prompt: 'restore this submitted request',
    });
    sockets[0].frame({ type: 'error', code: 'HOST_LEASE_WRITE_FAILED' });

    expect(events.onPromotion).toHaveBeenCalledWith({
      role: 'BLOCKED',
      code: 'MISSION_ADMISSION_BLOCKED',
      prompt: 'restore this submitted request',
    });
    expect(connection.takePromotion()).toEqual({
      role: 'BLOCKED',
      code: 'MISSION_ADMISSION_BLOCKED',
      prompt: 'restore this submitted request',
    });
    expect(events.onError).toHaveBeenCalledWith('HOST_LEASE_WRITE_FAILED');
  });
});
