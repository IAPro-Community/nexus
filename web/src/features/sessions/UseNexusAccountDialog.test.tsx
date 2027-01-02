// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import type { TypedAgentOffer } from '../../types';

const api = vi.hoisted(() => ({ typedAgent: vi.fn(), switchTypedAgent: vi.fn() }));
vi.mock('../../api', () => ({ api }));

import { UseNexusAccountDialog } from './UseNexusAccountDialog';

const offer = (over: Partial<TypedAgentOffer> = {}): TypedAgentOffer => ({
  provider_id: 'claude',
  provider_session_id: 'conv',
  started_at: '2027-01-01T00:00:00.05Z',
  login: 'computer',
  options: [],
  dropped: [],
  accounts: [
    { profile_id: 'ia1', suggested: false, same_as_computer: false, command: 'nexus claude:ia1' },
    { profile_id: 'ia7', suggested: true, same_as_computer: true, command: 'nexus claude:ia7' },
  ],
  ...over,
});

let host: HTMLDivElement;
let root: Root;
const onDone = vi.fn();
const text = () => document.body.textContent ?? '';
const button = (key: string) =>
  [...document.querySelectorAll('button')].find((item) => item.textContent === i18n.t(key));
const show = () =>
  act(async () =>
    root.render(
      <UseNexusAccountDialog runtimeId="r" provider="claude" onClose={vi.fn()} onDone={onDone} />,
    ),
  );

beforeEach(async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  await i18n.changeLanguage('pt-BR');
  vi.clearAllMocks();
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.unstubAllGlobals();
});

describe('continuing a typed agent with a Nexus account', () => {
  it('shows the exact command, changes only on confirmation and gives the way back', async () => {
    api.typedAgent.mockResolvedValue(offer({ dropped: ['--add-dir'] }));
    api.switchTypedAgent.mockResolvedValue({ return_command: 'claude --resume conv' });
    await show();
    expect(text()).toContain('nexus claude:ia7');
    expect(text()).toContain('--add-dir');
    expect(api.switchTypedAgent).not.toHaveBeenCalled();
    await act(async () => button('typedAgent.confirm')!.click());
    expect(api.switchTypedAgent).toHaveBeenCalledWith('r', {
      profile_id: 'ia7',
      provider_session_id: 'conv',
      started_at: '2027-01-01T00:00:00.05Z',
    });
    expect(text()).toContain('claude --resume conv');
    expect(button('typedAgent.confirm')).toBeUndefined();
    expect(onDone).toHaveBeenCalled();
  });

  it('announces no command when there is none to type', async () => {
    const accounts = [{ profile_id: 'ia1', suggested: true, same_as_computer: false, command: '' }];
    api.typedAgent.mockResolvedValue(offer({ blocked: 'CONVERSATION_IN_SERVICE', accounts }));
    await show();
    expect(text()).toContain(i18n.t('apiErrors.CONVERSATION_IN_SERVICE'));
    expect(text()).not.toContain(i18n.t('typedAgent.hint', { agent: 'Claude' }));
    expect(document.querySelector('code')).toBeNull();
  });

  it('explains why it cannot happen now and offers to check again', async () => {
    api.typedAgent.mockResolvedValueOnce(offer({ blocked: 'AGENT_BUSY' }));
    await show();
    expect(text()).toContain(i18n.t('apiErrors.AGENT_BUSY'));
    expect(button('typedAgent.confirm')).toBeUndefined();
    api.typedAgent.mockResolvedValueOnce(offer());
    await act(async () => button('typedAgent.checkAgain')!.click());
    expect(button('typedAgent.confirm')).toBeDefined();
  });

  it('keeps the dialog with the reason when the change is refused', async () => {
    api.typedAgent.mockResolvedValue(offer());
    api.switchTypedAgent.mockRejectedValue(new Error('não encerrou'));
    await show();
    await act(async () => button('typedAgent.confirm')!.click());
    expect(text()).toContain('não encerrou');
    expect(onDone).not.toHaveBeenCalled();
  });

  it('says when there is no connected account', async () => {
    api.typedAgent.mockResolvedValueOnce(offer({ accounts: null }));
    await show();
    expect(text()).toContain('Nenhuma conta de Claude conectada');
    expect(button('typedAgent.confirm')).toBeUndefined();
  });
});
