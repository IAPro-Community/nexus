import hudI18n from './i18n';
import { describe, expect, it } from 'vitest';
import { normalizeHudState } from './nexV2Client';
import { resolveTopNexBubbleAlert } from './nexV2HudHelpers';

const item = (reason: string, fingerprint: string) => ({
  runtime_id: 'r',
  provider: 'claude',
  project_name: 'loja',
  reason,
  prompt_kind: 'none',
  fingerprint,
  updated_at: '',
});

describe('finished agents in the HUD', () => {
  it('announces an end in words, after questions, until dismissed', () => {
    const ended = normalizeHudState({ runtime_finished: [item('TASK_COMPLETED', 'a')] });
    const first = resolveTopNexBubbleAlert(ended, {});
    expect(first.alert?.reason_key).toBe('nexV2.runtimeFinished');
    expect(first.alert?.profile).toBe('loja');
    expect(resolveTopNexBubbleAlert(ended, { 'finished:a': true }).alert).toBeNull();

    const both = normalizeHudState({
      runtime_finished: [item('TASK_COMPLETED', 'a')],
      runtime_attention: [item('QUESTION', 'b')],
    });
    expect(resolveTopNexBubbleAlert(both, {}).alert?.reason_key).toBe('nexV2.runtimeQuestion');
    expect(resolveTopNexBubbleAlert(both, {}).totalPending).toBe(2);
  });

  it('accepts a host that does not know about ends', () => {
    expect(resolveTopNexBubbleAlert(normalizeHudState({}), {}).alert).toBeNull();
  });
});

describe('HUD window texts', () => {
  it.each(['pt-BR', 'en', 'es'])('has every notice in %s', (locale) => {
    for (const key of [
      'sectionFinished',
      'runtimeQuestion',
      'runtimeApproval',
      'runtimeAuth',
      'runtimeFinished',
      'runtimeFailed',
    ]) {
      expect(hudI18n.getResource(locale, 'translation', `nexV2.${key}`), key).toBeTruthy();
    }
  });
});
