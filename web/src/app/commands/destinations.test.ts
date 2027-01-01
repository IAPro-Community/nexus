import { describe, expect, it, vi } from 'vitest';
import { destinationCommands } from './destinations';

const t = (key: string, params?: Record<string, unknown>) =>
  params?.name ? `${key}:${params.name}` : key;

const build = (over: Partial<Parameters<typeof destinationCommands>[0]> = {}) => {
  const open = vi.fn();
  const newAgent = vi.fn();
  const review = vi.fn();
  const commands = destinationCommands({ t, open, newAgent, review, voice: true, ...over });
  return { commands, open, newAgent, review, ids: commands.map(({ id }) => id) };
};

describe('palette destinations', () => {
  it('reaches a new agent, the chat, the review and every settings section', () => {
    const { commands, open, newAgent, review, ids } = build();
    expect(ids).toEqual(
      expect.arrayContaining(['new-agent', 'chat', 'review', 'settings-appearance']),
    );
    const run = (id: string) => void commands.find((command) => command.id === id)?.run();
    run('new-agent');
    run('review');
    run('chat');
    run('settings-remote');
    expect(newAgent).toHaveBeenCalledOnce();
    expect(review).toHaveBeenCalledOnce();
    expect(open.mock.calls).toEqual([['chat'], ['settings-remote']]);
    expect(commands.find(({ id }) => id === 'settings-remote')?.label).toBe(
      'commands.settingsSection:settings.sections.remote',
    );
  });

  // On a phone a change is reviewed per agent, from the list: no window to open.
  it('leaves the review out where it has no window', () => {
    expect(build({ review: undefined }).ids).not.toContain('review');
  });

  it('offers voice settings only where voice exists', () => {
    expect(build().ids).toContain('settings-voice');
    expect(build({ voice: false }).ids).not.toContain('settings-voice');
  });
});
