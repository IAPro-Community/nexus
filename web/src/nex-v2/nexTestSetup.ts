import { vi } from 'vitest';

// The microphone is lazy and asks the computer whether voice is on. Whether it
// arrives during a test depends on the machine, so tests that count requests
// would pass or fail by chance. NexChatDictation.test.tsx opts back in.
vi.mock('./NexDictation', () => ({ default: () => null }));
