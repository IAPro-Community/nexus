// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, expect, it, vi } from 'vitest';
import '../../i18n';
import { ProjectHub } from './ProjectHub';

const mocks = vi.hoisted(() => ({ role: 'controller' }));
vi.mock('../../shared/useSessionRole', () => ({ useSessionRole: () => mocks.role }));
vi.mock('../../nexus/api', () => ({
  nexus: {
    getSystemDoctor: vi.fn(async () => null),
    toolImport: vi.fn(async () => ({ tools: null, conversations: false })),
  },
}));
vi.mock('../../shared/useProviderReadiness', async () => {
  const { createContext } = await import('react');
  return {
    HubReadiness: createContext(null),
    useProviderReadiness: () => ({
      readiness: { status: 'ready', titleKey: 'x', descriptionKey: 'y' },
      refresh: vi.fn(),
    }),
  };
});

const open = async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  const node = document.createElement('div');
  document.body.append(node);
  const root = createRoot(node);
  await act(async () =>
    root.render(
      <ProjectHub onCreated={vi.fn()}>
        <p data-guide>guide</p>
      </ProjectHub>,
    ),
  );
  return {
    node,
    close: async () => {
      await act(async () => root.unmount());
      node.remove();
    },
  };
};

afterEach(() => vi.unstubAllGlobals());

it('gives a read-only device the reason instead of forms the computer would refuse', async () => {
  mocks.role = 'viewer';
  const { node, close } = await open();
  expect(node.querySelector('input')).toBeNull();
  expect(node.querySelector('button')).toBeNull();
  expect(node.querySelector('[data-guide]')).toBeNull();
  expect(node.textContent).toContain('Este aparelho é somente leitura');
  await close();
});

it('keeps the forms for whoever may add a project', async () => {
  mocks.role = 'controller';
  const { node, close } = await open();
  expect(node.querySelector('#nexus-hub-project-path')).not.toBeNull();
  expect(node.querySelector('[data-guide]')).not.toBeNull();
  await close();
});
