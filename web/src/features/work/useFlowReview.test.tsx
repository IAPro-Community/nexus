// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { NexusRequestError } from '../../api';
import '../../i18n';
import { nexusApi } from '../../nexus/api';
import type { PlanExecutionPreview, WorkPlan } from '../../types';
import { useFlowReview } from './useFlowReview';

const plan = { id: 'plan', current_revision: 3 } as WorkPlan;
const preview = (extra: Partial<PlanExecutionPreview> = {}) =>
  ({
    plan_id: 'plan',
    revision: 3,
    ready: true,
    steps: [],
    approval_token: 'token',
    cost_confirmation_required: false,
    ...extra,
  }) as PlanExecutionPreview;

let review: ReturnType<typeof useFlowReview>;
let root: Root;
const onRunCreated = vi.fn();
const Probe: React.FC = () => {
  review = useFlowReview({ plan, enabled: true, approve: async () => plan, onRunCreated });
  return null;
};
const show = async () => {
  root = createRoot(document.createElement('div'));
  await act(async () => root.render(<Probe />));
};

beforeEach(() => vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true));
afterEach(async () => {
  await act(async () => root.unmount());
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  onRunCreated.mockReset();
});

it('starts nothing until the shown review is confirmed', async () => {
  vi.spyOn(nexusApi, 'previewPlanExecution').mockResolvedValue(preview());
  const run = vi.spyOn(nexusApi, 'runPlan').mockResolvedValue({ id: 'run' } as never);
  await show();
  await act(async () => review.start());
  expect(review.open).toBe(true);
  expect(run).not.toHaveBeenCalled();
  await act(async () => review.confirm());
  expect(run).toHaveBeenCalledExactlyOnceWith('plan', 3, undefined, undefined, undefined, 'token');
  expect(onRunCreated).toHaveBeenCalledOnce();
  expect(review.open).toBe(false);
});

it('asks for a new look when agents or accounts changed meanwhile', async () => {
  const read = vi.spyOn(nexusApi, 'previewPlanExecution').mockResolvedValue(preview());
  const run = vi.spyOn(nexusApi, 'runPlan').mockResolvedValue({ id: 'run' } as never);
  await show();
  await act(async () => review.start());
  read.mockResolvedValue(preview({ approval_token: 'other' }));
  await act(async () => review.confirm());
  expect(review.changed).toBe(true);
  expect(run).not.toHaveBeenCalled();
  await act(async () => review.confirm());
  expect(run).toHaveBeenCalledOnce();
});

it('needs the cost to be accepted when the server requires it', async () => {
  vi.spyOn(nexusApi, 'previewPlanExecution').mockResolvedValue(
    preview({ cost_confirmation_required: true, cost_confirmation_token: 'cost' }),
  );
  const run = vi.spyOn(nexusApi, 'runPlan').mockResolvedValue({ id: 'run' } as never);
  await show();
  await act(async () => review.start());
  await act(async () => review.confirm());
  expect(run).not.toHaveBeenCalled();
  expect(review.error).not.toBe('');
  await act(async () => review.setCostAccepted(true));
  await act(async () => review.confirm());
  expect(run.mock.calls[0][4]).toBe('cost');
});

it('never runs a blocked plan and reports a failed read', async () => {
  const read = vi
    .spyOn(nexusApi, 'previewPlanExecution')
    .mockResolvedValue(preview({ ready: false }));
  const run = vi.spyOn(nexusApi, 'runPlan').mockResolvedValue({ id: 'run' } as never);
  await show();
  await act(async () => review.start());
  await act(async () => review.confirm());
  expect(run).not.toHaveBeenCalled();
  read.mockRejectedValue(new Error('offline'));
  await act(async () => review.start());
  expect(review.failed).toBe(true);
  expect(review.error).toBe('offline');
});

it('opens the run that another screen already started', async () => {
  vi.spyOn(nexusApi, 'previewPlanExecution').mockResolvedValue(preview());
  const payload = { error: 'x', code: 'MISSION_ALREADY_RUNNING', run_id: 'other' };
  vi.spyOn(nexusApi, 'runPlan').mockRejectedValue(new NexusRequestError(409, payload, 'x'));
  const get = vi.spyOn(nexusApi, 'getRun').mockRejectedValueOnce(new Error('offline'));
  await show();
  await act(async () => review.start());
  await act(async () => review.confirm());
  expect(review.open).toBe(true);
  expect(review.error).not.toBe('');
  expect(onRunCreated).not.toHaveBeenCalled();
  get.mockResolvedValue({ id: 'other' } as never);
  await act(async () => review.confirm());
  expect(get).toHaveBeenLastCalledWith('other');
  expect(onRunCreated).toHaveBeenCalledExactlyOnceWith({ id: 'other' });
  expect(review.open).toBe(false);
});
