import { describe, expect, it, vi } from 'vitest';
import { NexusRequestError } from '../api';
import { repeatable } from './repeatable';
import '../i18n';

const lost = () => Promise.reject(new TypeError('Failed to fetch'));

describe('an action whose answer was lost', () => {
  it('repeats with the same ID until the computer answers', async () => {
    const send = vi.fn<(id: string) => Promise<string>>().mockImplementationOnce(lost);
    send.mockImplementationOnce(lost).mockResolvedValue('ok');

    await expect(repeatable('ask a1 deploy', send)).rejects.toThrow('Failed to fetch');
    await expect(repeatable('ask a1 deploy', send)).rejects.toThrow('Failed to fetch');
    await repeatable('ask a1 deploy', send);
    await repeatable('ask a1 deploy', send);

    const ids = send.mock.calls.map(([id]) => id);
    expect(ids[1]).toBe(ids[0]);
    expect(ids[2]).toBe(ids[0]);
    // Answered: the same words are now a new request.
    expect(ids[3]).not.toBe(ids[0]);
  });

  it('starts over after a refusal, and for other words', async () => {
    const refused = new NexusRequestError(409, { error: 'x', code: 'DELIVERY_UNKNOWN' }, 'x');
    const send = vi.fn<(id: string) => Promise<string>>().mockRejectedValue(refused);
    const unknown = { code: 'DELIVERY_UNKNOWN' };
    await expect(repeatable('ask a1 test', send)).rejects.toMatchObject(unknown);
    await expect(repeatable('ask a1 test', send)).rejects.toMatchObject(unknown);
    await expect(repeatable('ask a1 other', send)).rejects.toMatchObject(unknown);
    expect(new Set(send.mock.calls.map(([id]) => id)).size).toBe(3);
  });

  it('treats a tunnel that gave up as no answer, and forgets after ten minutes', async () => {
    vi.useFakeTimers();
    const gateway = new NexusRequestError(502, { error: 'bad gateway' }, 'bad gateway');
    const send = vi.fn<(id: string) => Promise<string>>().mockRejectedValue(gateway);
    await expect(repeatable('new agent', send)).rejects.toBe(gateway);
    await expect(repeatable('new agent', send)).rejects.toBe(gateway);
    vi.advanceTimersByTime(11 * 60 * 1000);
    await expect(repeatable('new agent', send)).rejects.toBe(gateway);
    const ids = send.mock.calls.map(([id]) => id);
    expect(ids[1]).toBe(ids[0]);
    expect(ids[2]).not.toBe(ids[0]);
    vi.useRealTimers();
  });

  it('keeps the ID while the computer is still handling the first one', async () => {
    const busy = new NexusRequestError(409, { error: 'x', code: 'REQUEST_IN_PROGRESS' }, 'x');
    const send = vi.fn<(id: string) => Promise<string>>().mockRejectedValue(busy);
    await expect(repeatable('ask a1 slow', send)).rejects.toThrow();
    await expect(repeatable('ask a1 slow', send)).rejects.toThrow();
    const ids = send.mock.calls.map(([id]) => id);
    expect(ids[1]).toBe(ids[0]);
  });

  it('says so when the words were already delivered, and sends them the next time', async () => {
    const send = vi.fn<(id: string) => Promise<{ replayed?: boolean }>>();
    send.mockImplementationOnce(() => Promise.reject(new TypeError('Failed to fetch')));
    send.mockResolvedValueOnce({ replayed: true }).mockResolvedValue({});
    const ask = () => repeatable('ask a1 continue', send, { refuseReplay: true });
    await expect(ask()).rejects.toThrow('Failed to fetch');
    await expect(ask()).rejects.toMatchObject({ code: 'ALREADY_DELIVERED' });
    await ask();
    const ids = send.mock.calls.map(([id]) => id);
    expect(ids[1]).toBe(ids[0]);
    expect(ids[2]).not.toBe(ids[0]);
  });
});
