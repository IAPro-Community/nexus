// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, expect, it, vi } from 'vitest';
import '../../i18n';
import type { FlowStepModel } from './flowModel';
import { FlowStepEditor } from './FlowStepEditor';

vi.mock('../../nexus/api', () => ({
  nexus: { listResources: vi.fn().mockResolvedValue({ accounts: [] }) },
}));

afterEach(() => vi.restoreAllMocks());

it('treats a null API dependency list as empty while editing step dependencies', async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  const step: FlowStepModel = {
    id: 'step-1',
    phaseId: 'phase-1',
    order: 0,
    title: 'Main step',
    goal: 'Complete the work',
    priority: 'NORMAL',
    status: 'PENDING',
    dependencies: null as unknown as string[],
    role: 'builder',
    assignmentStrategy: 'AUTO',
    skillIds: [],
    maestroGates: [],
    maestroSkills: [],
    relevantPaths: [],
    acceptanceCriteria: [],
    verificationRequirements: [],
    sharedArtifacts: [],
  };
  const dependency = { ...step, id: 'step-2', title: 'Prerequisite', dependencies: [] };
  const onChange = vi.fn();
  const container = document.createElement('div');
  const root = createRoot(container);
  await act(async () => {
    root.render(
      <FlowStepEditor
        current={{ step, number: 1, after: [] }}
        steps={[
          { step, number: 1, after: [] },
          { step: dependency, number: 2, after: [] },
        ]}
        agents={[]}
        previous={null}
        onChange={onChange}
        onSplit={vi.fn()}
        onRemove={vi.fn()}
        onClose={vi.fn()}
      />,
    );
  });

  try {
    const checkbox = container.querySelector<HTMLInputElement>('input[type="checkbox"]');
    expect(checkbox?.checked).toBe(false);
    await act(async () => {
      checkbox!.click();
    });
    expect(onChange).toHaveBeenCalledWith({ dependencies: ['step-2'] });
  } finally {
    await act(async () => root.unmount());
    vi.unstubAllGlobals();
  }
});
