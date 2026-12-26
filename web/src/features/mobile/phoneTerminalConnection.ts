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

export interface PhoneTerminalPromotion {
  role: string;
  code: string;
  id?: string;
  admissionId?: string;
  data?: string;
  prompt?: string;
}

export interface PhoneTerminalEvents {
  onStatus: (status: PhoneTerminalStatus) => void;
  onOutput: (data: string) => void;
  /** A new connection replays the screen from the start. */
  onReset: () => void;
  onSize: (size: TerminalSize) => void;
  onRuntimeChanged: (runtimeId: string) => void;
  onPromotion: (promotion: PhoneTerminalPromotion) => void;
  onError: (code: string) => void;
}

export interface PhoneTerminalOptions extends PhoneTerminalEvents {
  createSocket: () => WebSocket;
  fate: () => Promise<PhoneTerminalFate>;
}

/** `delivered` means the computer received it, not that the agent acted. */
export type PhoneDelivery = 'delivered' | 'unsent' | 'unconfirmed';

/** HTTP refusal alone cannot prove that the phone's session has ended. */
export function phoneTerminalFateFromStatus(status: number): PhoneTerminalFate {
  if (status === 404) return 'ended';
  return 'retry';
}

const ACK_WAIT_MS = 10_000;
const FIRST_RETRY_MS = 500;
const MAX_RETRY_MS = 15000;
const OPEN = 1;

function createInputSessionId(): string {
  const bytes = globalThis.crypto.getRandomValues(new Uint8Array(16));
  return Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('');
}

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
  private acks = false;
  private readonly inputSessionId = createInputSessionId();
  private nextInput = 0;
  private latestPromotion: PhoneTerminalPromotion | null = null;
  private readonly pending = new Map<
    string,
    { resolve: (outcome: PhoneDelivery) => void; timer?: ReturnType<typeof setTimeout> }
  >();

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
      this.abandonPending();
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

  acquire(): boolean {
    return this.transmit({ type: 'lease_acquire' });
  }

  release(): void {
    if (this.status !== 'typing') return;
    this.transmit({ type: 'lease_release' });
    this.setStatus('watching');
  }

  /** Requests cancellation of an admission that may belong to an older socket. */
  cancelMissionAdmission(): boolean {
    return this.transmit({ type: 'mission_cancel' });
  }

  /** False when the text did not leave the phone, so the caller keeps it. */
  send(data: string): boolean {
    return this.status === 'typing' && data !== '' && this.transmit({ type: 'input', data });
  }

  answerPromotion(answer: 'y' | 'n'): boolean {
    return this.status === 'typing' && this.transmit({ type: 'promotion_answer', data: answer });
  }

  /** Sends once and reports what became of it. Nothing is ever resent. */
  deliver(data: string): Promise<PhoneDelivery> {
    // Older computers accept terminal input but cannot confirm it. Keep the
    // draft in that case: socket.send only proves that the phone queued bytes.
    if (!this.acks) return Promise.resolve(this.send(data) ? 'unconfirmed' : 'unsent');
    const id = `phone-${this.inputSessionId}-${++this.nextInput}`;
    if (this.status !== 'typing' || data === '' || !this.transmit({ type: 'input', data, id })) {
      return Promise.resolve('unsent');
    }
    return new Promise((resolve) => {
      const pending = { resolve } as {
        resolve: (outcome: PhoneDelivery) => void;
        timer?: ReturnType<typeof setTimeout>;
      };
      pending.timer = setTimeout(() => this.settle(id, 'unconfirmed'), ACK_WAIT_MS);
      this.pending.set(id, pending);
    });
  }

  resize(size: TerminalSize): void {
    if (this.status === 'typing') this.transmit({ type: 'resize', ...size });
  }

  takePromotion(): PhoneTerminalPromotion | null {
    const promotion = this.latestPromotion;
    this.latestPromotion = null;
    return promotion;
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
      case 'input_ack':
        this.settle(frameString(payload, 'id') ?? '', 'delivered');
        break;
      case 'input_rejected':
        this.settle(frameString(payload, 'id') ?? '', 'unsent');
        break;
      case 'lease':
        if (payload.acks === true) this.acks = true;
        this.attempt = 0;
        this.options.onError(
          payload.role === 'CONTROL' ? '' : (frameString(payload, 'code') ?? ''),
        );
        this.setStatus(payload.role === 'CONTROL' ? 'typing' : 'watching');
        break;
      case 'runtime_changed': {
        const next = parseRuntimeChangedId(payload.data);
        if (next) this.options.onRuntimeChanged(next);
        break;
      }
      case 'promotion': {
        const id = frameString(payload, 'id') ?? '';
        const admissionId = frameString(payload, 'admission_id') ?? '';
        const data = frameString(payload, 'data') ?? '';
        const prompt = frameString(payload, 'prompt') ?? '';
        const promotion = {
          role: frameString(payload, 'role') ?? '',
          code: frameString(payload, 'code') ?? '',
          ...(data ? { data } : {}),
          ...(prompt ? { prompt } : {}),
          ...(id ? { id } : {}),
          ...(admissionId ? { admissionId } : {}),
        };
        if (promotion.role === 'STARTING') {
          this.extendPending(promotion.id);
        } else if (promotion.id) {
          const outcome: PhoneDelivery =
            promotion.role === 'BLOCKED'
              ? promotion.code === 'MISSION_ADMISSION_UNKNOWN'
                ? 'unconfirmed'
                : 'unsent'
              : promotion.role === 'CANCELLED'
                ? 'unsent'
                : 'delivered';
          this.settle(promotion.id, outcome);
        }
        this.latestPromotion = promotion;
        this.options.onPromotion(promotion);
        break;
      }
      case 'error':
        this.options.onError(frameString(payload, 'code') ?? '');
        if (payload.code === 'RUNTIME_ATTACH_INCOMPATIBLE') this.finish('unavailable');
        break;
    }
  }

  private extendPending(id: string | undefined): void {
    if (!id) return;
    const pending = this.pending.get(id);
    if (!pending) return;
    if (pending.timer !== undefined) clearTimeout(pending.timer);
    pending.timer = setTimeout(() => this.settle(id, 'unconfirmed'), ACK_WAIT_MS);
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
    const socket = this.socket;
    if (socket?.readyState !== OPEN) return false;
    try {
      socket.send(JSON.stringify(message));
      return true;
    } catch {
      return false;
    }
  }

  private settle(id: string, outcome: PhoneDelivery): void {
    const pending = this.pending.get(id);
    if (!pending) return;
    this.pending.delete(id);
    if (pending.timer !== undefined) clearTimeout(pending.timer);
    pending.resolve(outcome);
  }

  private abandonPending(): void {
    // The next connection may reach a computer that does not acknowledge.
    this.acks = false;
    [...this.pending.keys()].forEach((id) => this.settle(id, 'unconfirmed'));
  }

  private dropSocket(): void {
    const socket = this.socket;
    this.socket = null;
    this.abandonPending();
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
