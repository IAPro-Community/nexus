import { localReminderValue, originLimit, type LocalNote } from './nexNoteStorage';

export const taskLimit = 12;
export const notesLimit = 8000;
export const decisionLimit = 1200;
export const ownerLimit = 120;
export interface MeetingDraft {
  decision: string;
  owner: string;
  deadline: string;
  selected: boolean;
}

export function deadlineValid(value: string) {
  if (!value) return true;
  const ms = Date.parse(value);
  return Number.isFinite(ms) && ms >= 0 && localReminderValue(ms) === value;
}

// No inference. A line can be plain text or three explicit fields.
// Reject malformed dates rather than assigning an unintended reminder.
export function meetingDrafts(text: string): MeetingDraft[] {
  const lines = text
    .split(/\r\n?|\n/)
    .map((line) => line.trim())
    .filter(Boolean);
  if (!lines.length || lines.length > taskLimit || text.length > notesLimit)
    throw new Error('format');
  return lines.map((line) => {
    const fields = line.split('|').map((part) => part.trim());
    const [decision, owner = '', date = ''] = fields;
    const deadline = date.replace(' ', 'T');
    if (
      !decision ||
      decision.length > decisionLimit ||
      owner.length > ownerLimit ||
      fields.length > 3 ||
      !deadlineValid(deadline)
    )
      throw new Error('format');
    return { decision, owner, deadline, selected: false };
  });
}

export type MeetingTask = Omit<LocalNote, 'id'>;

export function meetingTasks(
  drafts: MeetingDraft[],
  source: string,
  ownerLabel: string,
  zone: string,
): MeetingTask[] {
  const origin = source.length <= originLimit ? source : source.slice(0, originLimit - 1) + '…';
  const selected = drafts.filter((row) => row.selected);
  if (
    selected.length > taskLimit ||
    selected.some(
      (row) =>
        !row.decision.trim() ||
        row.decision.length > decisionLimit ||
        row.owner.length > ownerLimit ||
        !deadlineValid(row.deadline),
    )
  )
    return [];
  return selected.map((row) => ({
    text:
      row.decision.trim() + (row.owner.trim() ? '\n' + ownerLabel + ' · ' + row.owner.trim() : ''),
    origin,
    zone,
    reminder: row.deadline ? Date.parse(row.deadline) : null,
    done: false,
  }));
}
