// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';

const mocks = vi.hoisted(() => ({
  listManagerHistory: vi.fn(),
  listManualSubscriptionHistory: vi.fn(),
}));

vi.mock('../../nexus/api', () => ({
  nexus: {
    listManagerHistory: mocks.listManagerHistory,
    listManualSubscriptionHistory: mocks.listManualSubscriptionHistory,
  },
}));

import { ManagerHistoryPanel } from './ManagerHistoryPanel';

let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;

beforeEach(() => {
  container = document.createElement('div');
  document.body.appendChild(container);
  mocks.listManagerHistory.mockResolvedValue([
    {
      scope_key: 'codex/account/1',
      ownership: 'company',
      assigned_to: 'Equipe atual',
      team: 'Platform',
      plan_label: 'Pro',
      revision: 1,
      updated_at: '2026-12-22T12:00:00Z',
      assigned_at: '2026-12-22T12:00:00Z',
      target_percent: null,
      audit_actor: 'session:opaque role=manager',
      audit_action: 'manager.assignment.created',
      audit_sequence: 1,
      audit_entry_hash: 'abcdef1234567890abcdef1234567890',
    },
  ]);
  mocks.listManualSubscriptionHistory.mockResolvedValue([]);
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
  vi.clearAllMocks();
});

describe('Manager history provenance', () => {
  it('shows the recorded session and audit proof without claiming a human identity', async () => {
    root = createRoot(container);
    await act(async () => {
      root.render(<ManagerHistoryPanel accounts={[]} onBack={() => undefined} />);
    });

    expect(container.textContent).toContain('Sessão registrada; não identifica uma pessoa');
    expect(container.textContent).toContain('session:opaque role=manager');
    expect(container.textContent).toContain('manager.assignment.created');
    expect(container.textContent).toContain('#1');
    expect(container.textContent).toContain('abcdef123456');
  });
});
