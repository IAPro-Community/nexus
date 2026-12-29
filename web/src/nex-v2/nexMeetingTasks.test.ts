import { describe, expect, it } from 'vitest';
import { meetingDrafts, meetingTasks, taskLimit } from './nexMeetingTasks';
describe('local meeting decisions', () => {
  it('never infers missing values or opts a user into creating tasks', () => {
    const rows = meetingDrafts('  Testar amanhã\r\n\r\nFechar revisão | Ana | 2031-04-30 13:43');
    expect(rows).toEqual([
      { decision: 'Testar amanhã', owner: '', deadline: '', selected: false },
      { decision: 'Fechar revisão', owner: 'Ana', deadline: '2031-04-30T13:43', selected: false },
    ]);
    expect(meetingTasks(rows, 'source', 'Owner', 'UTC')).toEqual([]);
    rows[1].selected = true;
    rows[1].owner = 'Lia';
    const tasks = meetingTasks(rows, 'a'.repeat(120), 'Responsável', 'America/Cuiaba');
    expect(tasks).toEqual([
      {
        text: 'Fechar revisão\nResponsável · Lia',
        origin: 'a'.repeat(99) + '…',
        zone: 'America/Cuiaba',
        reminder: Date.parse('2031-04-30T13:43'),
        done: false,
      },
    ]);
    rows[1].owner = 'Changed later';
    expect(tasks[0].text).toContain('Lia');
  });
  it.each([
    '',
    '| owner',
    'write | owner | soon',
    'write | owner | 2026-02-29 13:30',
    'write | owner | 2031-04-30T24:01',
    'a|b|c|d',
    'x'.repeat(1201),
    'a | ' + 'z'.repeat(121),
    'a\n'.repeat(taskLimit + 1),
  ])('rejects invalid input %#', (text) => {
    expect(() => meetingDrafts(text)).toThrow();
  });
  it('does not silently omit one invalid selected task from a batch', () => {
    const drafts = meetingDrafts('line1\nline2').map((row) => ({ ...row, selected: true }));
    drafts[1].decision = ' ';
    expect(meetingTasks(drafts, 'Source', 'Owner', 'UTC')).toEqual([]);
  });
});
