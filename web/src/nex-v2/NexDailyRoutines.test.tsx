// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import i18n from './i18n';
import { NexDailyRoutines } from './NexDailyRoutines';
import { defaults, routineIds, saveRoutineReview } from './nexRoutines';
import type { NexV2HudState } from './nexV2Types';

const key = 'nexus:nex:routines:v1:"p"';
const reviews = key + ':reviews';
let root: Root;

function snapshot(): NexV2HudState {
  return {
    generated_at: new Date().toISOString(),
    project_id: 'p',
    providers: [],
    agents: [],
    runtime_attention: [],
    alerts: [],
    missions: [
      {
        run_id: 'private-id',
        current_task_title: 'private-title',
        project_id: 'p',
        state: 'PENDING',
        needs_user: true,
        current_stage: 'private',
        completed_packages: 0,
        total_packages: 3,
      },
    ],
    primary: { kind: 'empty' },
    system: {
      capacity: 'AVAILABLE',
      resources: 'AVAILABLE',
      agents: 'AVAILABLE',
      missions: 'AVAILABLE',
      cost: 'AVAILABLE',
      cache_ttl_millis: 15000,
    },
  };
}

async function show(hud = snapshot(), privacy = false, offline = false) {
  await act(async () =>
    root.render(
      <NexDailyRoutines key={hud.project_id} hud={hud} privacy={privacy} offline={offline} />,
    ),
  );
}
const control = (name: string) =>
  document.querySelector<HTMLElement>('[data-routine-' + name + ']');
async function click(name: string) {
  const el = control(name);
  if (!el) throw new Error('Missing control ' + name);
  await act(async () => el.click());
}

beforeEach(async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  vi.stubGlobal('fetch', vi.fn());
  await i18n.changeLanguage('pt-BR');
  localStorage.clear();
  root = createRoot(document.body.appendChild(document.createElement('div')));
});
afterEach(async () => {
  await act(async () => root.unmount());
  document.body.replaceChildren();
  vi.useRealTimers();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

it.each([
  ['pt-BR', 'Etapa 1 de 5', 'Concluir revisão'],
  ['en', 'Step 1 of 5', 'Finish review'],
  ['es', 'Paso 1 de 5', 'Finalizar revisión'],
])(
  'reviews all five local steps without enabling scheduling or storage in %s',
  async (lang, first, finish) => {
    await i18n.changeLanguage(lang);
    await show();
    await click('run');
    expect(control('step')?.textContent).toBe(first);
    for (const id of routineIds) {
      expect(control('review')?.querySelector('output')?.getAttribute('aria-label')).toBe(
        i18n.t(id, { ns: 'nexRoutines' }),
      );
      await click('next');
    }
    expect(control('next')?.textContent).toBe(finish);
    expect(control('review')?.querySelectorAll('output')).toHaveLength(5);
    await click('next');
    expect(control('review')).toBeNull();
    expect(localStorage.length).toBe(0);
    expect(fetch).not.toHaveBeenCalled();
  },
);

it('pins one local snapshot through review and saves only explicit completion metadata', async () => {
  localStorage.setItem(key, JSON.stringify({ ...defaults, enabled: ['morning'] }));
  await show();
  await click('consent');
  await click('run');
  await show({ ...snapshot(), missions: [] });
  expect(control('review')?.querySelector('output')?.textContent).toContain('1 miss');
  await click('next');
  expect(localStorage.getItem(reviews)).toBe('[]');
  await click('next');
  expect(JSON.parse(localStorage.getItem(reviews) ?? 'null')).toEqual([
    { at: expect.any(Number), steps: ['morning'] },
  ]);
  expect(control('history')?.textContent).not.toContain('private');
  await show({ ...snapshot(), project_id: 'other' });
  expect(control('history')).toBeNull();
  await show();
  expect(control('history')).not.toBeNull();
  await click('consent');
  expect(localStorage.getItem(reviews)).toBeNull();
  expect(localStorage.getItem(key)).not.toBeNull();
});

it('stops on privacy, disconnection, pause and expiration without adding history', async () => {
  vi.useFakeTimers();
  localStorage.setItem(reviews, '[]');
  await show();
  await click('run');
  await show(snapshot(), true);
  expect(control('review')).toBeNull();
  expect(control('run')).toBeNull();
  await show(snapshot(), false, true);
  expect(control('run')).toBeNull();
  await show();
  await click('run');
  await act(async () => vi.advanceTimersByTime(300000));
  expect(control('review')).toBeNull();
  expect(control('run')).toBeNull();
  await show();
  await click('run');
  localStorage.setItem(key, JSON.stringify({ ...defaults, paused: true, enabled: ['agents'] }));
  await act(async () => {
    window.dispatchEvent(new StorageEvent('storage', { key }));
  });
  expect(control('review')).toBeNull();
  expect(control('run')).toBeNull();
  expect(localStorage.getItem(reviews)).toBe('[]');
});

it('bounds history and rechecks consent before writing across windows', async () => {
  localStorage.setItem(reviews, '[]');
  for (let i = 0; i < 15; i++) saveRoutineReview(reviews, ['agents']);
  expect(JSON.parse(localStorage.getItem(reviews) ?? 'null')).toHaveLength(10);
  localStorage.setItem(key, JSON.stringify({ ...defaults, enabled: ['agents'] }));
  await show();
  await click('run');
  await click('next');
  localStorage.removeItem(reviews);
  await click('next');
  expect(localStorage.getItem(reviews)).toBeNull();
  expect(control('history')).toBeNull();
});

it('keeps a failed write open for retry and does not append after failed revocation', async () => {
  localStorage.setItem(reviews, '[]');
  localStorage.setItem(key, JSON.stringify({ ...defaults, enabled: ['morning'] }));
  await show();
  await click('run');
  await click('next');
  vi.spyOn(Storage.prototype, 'setItem').mockImplementationOnce(() => {
    throw new Error('blocked');
  });
  await click('next');
  expect(document.querySelector('[role=alert]')).not.toBeNull();
  expect(control('review')).not.toBeNull();
  await click('next');
  expect(control('history')).not.toBeNull();
  const original = localStorage.getItem(reviews);
  vi.spyOn(Storage.prototype, 'removeItem').mockImplementationOnce(() => {
    throw new Error('blocked');
  });
  await click('consent');
  expect(document.querySelector('[role=alert]')).not.toBeNull();
  await click('run');
  await click('next');
  await click('next');
  expect(localStorage.getItem(reviews)).toBe(original);
  await click('consent');
  expect(localStorage.getItem(reviews)).toBeNull();
});
it('distinguishes unavailable projections from zero observations', async () => {
  const state = snapshot();
  state.system.missions = 'UNAVAILABLE';
  state.system.resources = 'SNAPSHOT_UNAVAILABLE';
  await show(state);
  await click('run');
  expect(control('review')?.querySelector('output')?.textContent).toBe(
    i18n.t('unavailable', { ns: 'nexRoutines' }),
  );
  await click('next');
  expect(control('review')?.querySelector('output')?.textContent).toBe(
    i18n.t('unavailable', { ns: 'nexRoutines' }),
  );
});
