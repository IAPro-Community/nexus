import { describe, expect, it, vi } from 'vitest';
import { managerReadOnce } from './managerReadRequests';

describe('Manager read request coordination', () => {
  it('shares one in-flight read and allows a fresh read after settlement', async () => {
    let finish: ((value: string) => void) | undefined;
    const read = vi.fn(
      () =>
        new Promise<string>((resolve) => {
          finish = resolve;
        }),
    );

    const first = managerReadOnce('manager.assignments', read);
    const second = managerReadOnce('manager.assignments', read);
    expect(read).toHaveBeenCalledTimes(0);
    await Promise.resolve();
    expect(read).toHaveBeenCalledTimes(1);
    finish?.('current');
    await expect(Promise.all([first, second])).resolves.toEqual(['current', 'current']);

    read.mockResolvedValueOnce('next');
    await expect(managerReadOnce('manager.assignments', read)).resolves.toBe('next');
    expect(read).toHaveBeenCalledTimes(2);
  });
});
