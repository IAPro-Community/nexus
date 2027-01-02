// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import { ResetPanel } from './ResetPanel';
import { ResetSettings } from '../settings/ResetSettings';
import type { ResetView } from '../../typeDefs/resets';
import { notificationFromQuotaEvent } from '../../notifications/inAppNotificationModel';

const resets = vi.hoisted(() => vi.fn());
vi.mock('../../nexus/api', () => ({ nexus: { resets } }));
const view: ResetView = {
  policy: { automatic: false, claude: false, excluded: null, revision: 0 },
  monitoring: false,
  rows: null,
  events: null,
  month: { received: 0, used: 0, expired: 0, recovered: 0, restored: 0 },
};
describe('Quota resets', () => {
  it('requires review and never redeems on mount or refresh', async () => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    await i18n.changeLanguage('pt-BR');
    const host = document.createElement('div');
    const root = createRoot(host);
    const row = {
      account: 'codex:work',
      readOnly: false,
      blocked: false,
      status: 'ready',
      grants: null,
      windows: null,
      observed: 0,
      count: 1,
      next: { windows: null },
    };
    const surface = {
      ...row,
      account: 'claude:other',
      browser: true,
      browserState: 'mismatch',
      status: 'surface',
      next: undefined,
      count: 0,
    };
    const result = { ...view, rows: [row, surface] };
    resets
      .mockReset()
      .mockResolvedValueOnce(view)
      .mockResolvedValueOnce(result)
      .mockResolvedValueOnce({ ...result, token: 'approved', preview: ['codex:work'] })
      .mockResolvedValueOnce(view);
    const click = async (label: string) => {
      const button = Array.from(host.querySelectorAll('button')).find(
        (el) => el.textContent === label,
      );
      expect(button).toBeDefined();
      await act(async () => button?.click());
    };
    try {
      await act(async () => root.render(<ResetPanel />));
      expect(resets).toHaveBeenCalledExactlyOnceWith(undefined);
      await click('Consultar todas');
      expect(host.textContent).toContain('Verificar no site do Claude');
      expect(host.textContent).toContain('Abrir janela privada');
      expect(host.textContent).toContain('Conta ou organização diferente');
      expect(host.textContent).toContain('Uso recuperado (p.p.)');
      await click('Simular todas as elegíveis');
      expect(resets).toHaveBeenLastCalledWith({ operation: 'preview', accounts: ['codex:work'] });
      await click('Confirmar resgate');
      expect(resets).toHaveBeenLastCalledWith({ operation: 'apply', token: 'approved' });
    } finally {
      await act(async () => root.unmount());
      vi.unstubAllGlobals();
    }
  });
  it('keeps automatic activation separate from Claude consent', async () => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    const host = document.createElement('div');
    const root = createRoot(host);
    resets.mockReset().mockResolvedValue(view);
    try {
      await act(async () => root.render(<ResetSettings />));
      const switches = host.querySelectorAll<HTMLButtonElement>('[role=switch]');
      expect(switches.length).toBe(3);
      expect(switches[0].getAttribute('aria-checked')).toBe('false');
      await act(async () => switches[0].click());
      expect(resets).toHaveBeenLastCalledWith({
        operation: 'policy',
        policy: { ...view.policy, automatic: true },
      });
      await act(async () => switches[2].click());
      expect(resets).toHaveBeenLastCalledWith({
        operation: 'policy',
        policy: { ...view.policy, web: true },
      });
    } finally {
      await act(async () => root.unmount());
      vi.unstubAllGlobals();
    }
  });
  it('uses the existing notification center for cancellation notices', () => {
    expect(
      notificationFromQuotaEvent({
        id: 'abc',
        runtime_id: '',
        provider: 'codex',
        profile: 'work',
        type: 'QUOTA_RESET',
        summary: 'scheduled',
        timestamp: '',
        data: { title: 'Codex · work', kind: 'planned', account: 'codex:work' },
      }),
    ).toMatchObject({ projectName: 'Nexus', title: 'Codex · work', message: 'scheduled' });
  });
});
