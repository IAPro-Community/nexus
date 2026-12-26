// @vitest-environment jsdom
import hudI18n from './i18n';
import { describe, expect, it } from 'vitest';
import { normalizeHudState } from './nexV2Client';
import {
  countAttentionItems,
  hasCriticalAttention,
  loadDismissedNexV2Alerts,
  persistDismissedNexV2Alert,
  pruneDismissedNexV2Alerts,
  resolveDefaultNexV2Tab,
  resolveTopNexBubbleAlert,
} from './nexV2HudHelpers';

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
  it('keeps dismissed episodes hidden after the WebView is recreated', () => {
    window.localStorage.clear();
    persistDismissedNexV2Alert('finished:episode-1');
    expect(loadDismissedNexV2Alerts()).toEqual({ 'finished:episode-1': true });
    window.localStorage.clear();
  });

  it('forgets a dismissal after its episode leaves the current HUD state', () => {
    const current = normalizeHudState({ runtime_finished: [item('TASK_COMPLETED', 'new')] });
    if (!current) throw new Error('expected a normalized HUD state');
    expect(
      pruneDismissedNexV2Alerts({ 'finished:old': true, 'finished:new': true }, current),
    ).toEqual({ 'finished:new': true });
  });

  it('announces an end in words, after questions, until dismissed', () => {
    const ended = normalizeHudState({ runtime_finished: [item('TASK_COMPLETED', 'a')] });
    const first = resolveTopNexBubbleAlert(ended, {});
    expect(countAttentionItems(ended)).toBe(1);
    expect(resolveDefaultNexV2Tab(ended)).toBe('attention');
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

  it('keeps agent errors visible in critical-only mode', () => {
    const failed = normalizeHudState({ runtime_finished: [item('ERROR', 'failed')] });
    const result = resolveTopNexBubbleAlert(failed, {}, undefined, 'critical');
    expect(hasCriticalAttention(failed)).toBe(true);
    expect(result.alert?.severity).toBe('CRITICAL');
    expect(result.alert?.reason_key).toBe('nexV2.runtimeFailed');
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
