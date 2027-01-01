// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../../i18n';
import { nexus } from '../../../nexus/api';
import { ChallengeComparison } from './ChallengeComparison';
import { startChallenge } from './startChallenge';

vi.mock('../../../nexus/api', () => ({
  nexus: {
    listAgentModes: vi.fn(),
    createAgent: vi.fn(),
    applyAgentConfig: vi.fn(),
    createAgentGroup: vi.fn(),
    updateAgentGroup: vi.fn(),
    askAgent: vi.fn(),
    getChallengeComparison: vi.fn(),
  },
}));

const accounts = [
  { provider: 'codex', profile: 'a' },
  { provider: 'claude', profile: 'b' },
];
const request = {
  projectId: 'p',
  name: 'Desafio',
  specification: 'some os números',
  accounts,
};

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  vi.clearAllMocks();
  let count = 0;
  vi.mocked(nexus.listAgentModes).mockResolvedValue([
    { id: 'dev', role: 'developer', agent_spec: 'spec' },
  ] as unknown as Awaited<ReturnType<typeof nexus.listAgentModes>>);
  vi.mocked(nexus.createAgent).mockImplementation(
    async (_p, name) => ({ id: `a${++count}`, name }) as never,
  );
  vi.mocked(nexus.createAgentGroup).mockResolvedValue({ id: 'g1', agent_ids: [] } as never);
  vi.mocked(nexus.updateAgentGroup).mockImplementation(async (_p, group) => group);
});

describe('startChallenge', () => {
  it('gives the same specification to one isolated agent per account', async () => {
    const result = await startChallenge(request);
    expect(nexus.applyAgentConfig).toHaveBeenCalledTimes(2);
    for (const [index, call] of vi.mocked(nexus.applyAgentConfig).mock.calls.entries()) {
      expect(call[1]).toMatchObject({
        isolation: 'worktree',
        provider: accounts[index].provider,
        profile: accounts[index].profile,
        options: { mode: 'Safe' },
      });
    }
    expect(vi.mocked(nexus.updateAgentGroup).mock.lastCall?.[1].agent_ids).toEqual(['a1', 'a2']);
    expect(vi.mocked(nexus.askAgent).mock.calls.map((call) => [call[0], call[1]])).toEqual([
      ['a1', request.specification],
      ['a2', request.specification],
    ]);
    // Agent names reach people a project is shared with: no account in them.
    expect(vi.mocked(nexus.createAgent).mock.calls.map((call) => call[1])).toEqual([
      `${request.name} · 1`,
      `${request.name} · 2`,
    ]);
    expect(result).toEqual({ groupId: 'g1', failed: [] });
  });

  it('keeps the others working when one of them cannot receive it', async () => {
    vi.mocked(nexus.askAgent).mockRejectedValueOnce(new Error('sem conta'));
    const result = await startChallenge(request);
    expect(nexus.askAgent).toHaveBeenCalledTimes(2);
    expect(result.failed).toEqual(['codex · a: sem conta']);
  });
});

describe('ChallengeComparison', () => {
  let root: Root;
  let host: HTMLDivElement;
  beforeEach(async () => {
    await i18n.changeLanguage('pt-BR');
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
  });

  it('shows each work and never turns an unknown cost into zero', async () => {
    vi.mocked(nexus.getChallengeComparison).mockResolvedValue({
      specification: 'some os números',
      participants: [
        {
          agent_id: 'a1',
          name: 'Um',
          account: 'codex · pessoal',
          state: 'done',
          isolated: true,
          files: 2,
          additions: 10,
          deletions: 1,
          cost_known: false,
        },
        { agent_id: 'a2', name: 'Dois', state: 'working', isolated: false, cost_known: false },
      ],
    });
    await act(async () => root.render(<ChallengeComparison projectId="p" groupId="g1" />));
    const rows = [...host.querySelectorAll('tbody tr')].map((row) => row.textContent);
    expect(rows[0]).toContain('+10');
    expect(rows[0]).toContain('codex · pessoal');
    expect(rows[0]).toContain('desconhecido');
    expect(rows[1]).toContain('sem pasta isolada');
    expect(host.textContent).not.toContain('US$');
    expect(host.textContent).toContain('Nada é juntado automaticamente');
  });
});
