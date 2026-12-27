import { describe, expect, it } from 'vitest';
import { groupSessions, type PhoneTerminalSession } from './PhoneTerminalSwitcher';

const session = (title: string, projectName: string, state: string): PhoneTerminalSession => ({
  runtimeId: title,
  projectId: projectName,
  title,
  projectName,
  state,
  needsYou: false,
});
const all = [
  session('Emissor', 'Loja', 'Precisa de você'),
  session('Migração', 'API', 'Trabalhando'),
  session('Rotas', 'Entregas', 'Trabalhando'),
];

describe('terminal switcher', () => {
  it('groups by state in the order received', () => {
    expect(groupSessions(all, '').map(({ state, items }) => [state, items.length])).toEqual([
      ['Precisa de você', 1],
      ['Trabalhando', 2],
    ]);
  });
  it('ignores accents and matches words of the name, project and state', () => {
    expect(groupSessions(all, 'migracao api')[0].items[0].title).toBe('Migração');
    expect(groupSessions(all, 'nada')).toEqual([]);
  });
});
