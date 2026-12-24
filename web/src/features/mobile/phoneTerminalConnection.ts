import {
  ProtocolScrubber,
  decodeTerminalSocketEnvelope,
  frameString,
} from '../../nexus/terminalProtocol';
import { parseRuntimeChangedId } from '../../nexus/agentTerminalModel';

export type PhoneTerminalStatus =
  | 'connecting'
  | 'watching'
  | 'typing'
  | 'reconnecting'
  /** The process finished: trying again would never work. */
  | 'ended'
  /** This phone lost its access. */
  | 'revoked'
  /** The terminal belongs to an incompatible host. */
  | 'unavailable';

/** What a lost connection means; asked before every new attempt. */
export type PhoneTerminalFate = 'retry' | 'ended' | 'revoked';

export interface TerminalSize {
  rows: number;
  cols: number;
}

export interface PhoneTerminalEvents {
  onStatus: (status: PhoneTerminalStatus) => void;
  onOutput: (data: string) => void;
  /** A new connection replays the screen from the start. */
  onReset: () => void;
  onSize: (size: TerminalSize) => void;
  onRuntimeChanged: (runtimeId: string) => void;
}

export interface PhoneTerminalOptions extends PhoneTerminalEvents {
  createSocket: () => WebSocket;
  fate: () => Promise<PhoneTerminalFate>;
}

const FIRST_RETRY_MS = 500;
const MAX_RETRY_MS = 15000;
const OPEN = 1;

export function phoneReconnectDelay(attempt: number): number {
  return Math.min(MAX_RETRY_MS, FIRST_RETRY_MS * 2 ** Math.max(0, attempt));
}

/**
 * One phone, one terminal. Always connects as a spectator; writing exists only
 * between acquire() and release(). A lost connection comes back as a spectator
 * and nothing that was typed is ever sent again.
 */
export class PhoneTerminalConnection {
  private socket: WebSocket | null = null;
  private status: PhoneTerminalStatus = 'connecting';
  private scrubber = new ProtocolScrubber();
  private timer: ReturnType<typeof setTimeout> | undefined;
  private attempt = 0;
  private disposed = false;

  constructor(private readonly options: PhoneTerminalOptions) {}

  open(): void {
    if (this.disposed) return;
    this.clearTimer();
    this.dropSocket();
    this.scrubber = new ProtocolScrubber();
    const socket = this.options.createSocket();
    this.socket = socket;
    socket.onopen = () => {
      if (this.socket === socket) this.options.onReset();
    };
    socket.onmessage = (event) => {
      if (this.socket === socket) this.receive(event.data);
    };
    socket.onclose = () => {
      if (this.socket !== socket) return;
      this.socket = null;
      void this.retryLater();
    };
  }

  /** The app is visible again: do not make the person wait for the backoff. */
  resume(): void {
    if (this.disposed || this.isFinal()) return;
    this.attempt = 0;
    this.open();
  }

  /** Tries only when there is no working connection. */
  resumeIfLost(): void {
    if (this.socket?.readyState !== OPEN) this.resume();
  }

  acquire(): void {
    this.transmit({ type: 'lease_acquire' });
  }

  release(): void {
    if (this.status !== 'typing') return;
    this.transmit({ type: 'lease_release' });
    this.setStatus('watching');
  }

  /** False when the text did not leave the phone, so the caller keeps it. */
  send(data: string): boolean {
    return this.status === 'typing' && data !== '' && this.transmit({ type: 'input', data });
  }

  resize(size: TerminalSize): void {
    if (this.status === 'typing') this.transmit({ type: 'resize', ...size });
  }

  dispose(): void {
    this.release();
    this.disposed = true;
    this.clearTimer();
    this.dropSocket();
  }

  private receive(raw: unknown): void {
    const envelope = decodeTerminalSocketEnvelope(raw);
    if (envelope.kind !== 'frame') return;
    const { payload } = envelope;
    switch (payload.type) {
      case 'output': {
        const clean = this.scrubber.scrub(frameString(payload, 'data') ?? '');
        if (clean) this.options.onOutput(clean);
        break;
      }
      case 'size':
        if (Number(payload.rows) > 0 && Number(payload.cols) > 0)
          this.options.onSize({ rows: Number(payload.rows), cols: Number(payload.cols) });
        break;
      case 'lease':
        this.attempt = 0;
        this.setStatus(payload.role === 'CONTROL' ? 'typing' : 'watching');
        break;
      case 'runtime_changed': {
        const next = parseRuntimeChangedId(payload.data);
        if (next) this.options.onRuntimeChanged(next);
        break;
      }
      case 'error':
        if (payload.code === 'RUNTIME_ATTACH_INCOMPATIBLE') this.finish('unavailable');
        break;
    }
  }

  private async retryLater(): Promise<void> {
    this.setStatus('reconnecting');
    const delay = phoneReconnectDelay(this.attempt++);
    const fate = await this.options.fate();
    if (this.disposed || this.socket) return;
    if (fate !== 'retry') {
      this.finish(fate);
      return;
    }
    this.clearTimer();
    this.timer = setTimeout(() => this.open(), delay);
  }

  private finish(status: PhoneTerminalStatus): void {
    this.clearTimer();
    this.dropSocket();
    this.setStatus(status);
  }

  private isFinal(): boolean {
    return ['ended', 'revoked', 'unavailable'].includes(this.status);
  }

  private setStatus(next: PhoneTerminalStatus): void {
    if (this.disposed || this.status === next) return;
    this.status = next;
    this.options.onStatus(next);
  }

  private transmit(message: Record<string, unknown>): boolean {
    if (this.socket?.readyState !== OPEN) return false;
    this.socket.send(JSON.stringify(message));
    return true;
  }

  private dropSocket(): void {
    const socket = this.socket;
    this.socket = null;
    if (!socket) return;
    socket.onopen = null;
    socket.onmessage = null;
    socket.onclose = null;
    socket.close();
  }

  private clearTimer(): void {
    if (this.timer !== undefined) clearTimeout(this.timer);
    this.timer = undefined;
  }
}
