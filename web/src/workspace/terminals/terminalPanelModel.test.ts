import { describe, expect, it } from 'vitest';
import type { WorkspaceSurface } from '../model';
import { terminalPanelInfo } from './terminalPanelModel';

const surface = (type: string, data: Record<string, string>) =>
  ({ id: 's', type, title: 'Shell · Loja', data }) as unknown as WorkspaceSurface;
const guess = { title: '', questionnaire: true };

describe('terminalPanelInfo', () => {
  it('believes what an agent typed into a shell reported, not words on the screen', () => {
    const typed = { typedAgent: 'claude', attentionKind: 'idle' };
    expect(terminalPanelInfo(surface('project-shell', typed), undefined, guess).state).toBe('idle');
    const waiting = { typedAgent: 'claude', attentionKind: 'needs_user' };
    expect(
      terminalPanelInfo(surface('project-shell', waiting), undefined, {
        ...guess,
        questionnaire: false,
      }).state,
    ).toBe('needs_user');
  });

  it('shows no state for a plain shell, whatever was printed in it', () => {
    expect(terminalPanelInfo(surface('project-shell', {}), undefined, guess).state).toBe('');
  });

  it('keeps the questionnaire hint for the terminal of an agent', () => {
    expect(terminalPanelInfo(surface('agent-terminal', {}), undefined, guess).state).toBe(
      'needs_user',
    );
  });
});
