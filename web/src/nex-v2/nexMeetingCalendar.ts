// Read a bounded subset of iCalendar as plain data. Never resolve a URL, an
// attachment, a calendar subscription, or a custom VTIMEZONE definition.
export const calendarBytes = 256 * 1024;
export const calendarLimit = 200;
export interface MeetingEvent {
  title: string;
  start: string;
  zone: string;
}

function readStart(property: string, raw: string) {
  const parts = property.split(';').slice(1);
  let zone = '';
  let date = false;
  for (const part of parts) {
    if (/^VALUE=DATE$/i.test(part)) date = true;
    else if (/^TZID=/i.test(part) && !zone) {
      zone = part.slice(5).replace(/^"([^"]+)"$/, '$1');
      if (!zone || zone.length > 80) return;
      try {
        new Intl.DateTimeFormat('en', { timeZone: zone });
      } catch {
        return;
      }
    } else if (!/^VALUE=DATE-TIME$/i.test(part)) return;
  }
  const match = /^(\d{4})(\d{2})(\d{2})(?:T(\d{2})(\d{2})(\d{2})(Z)?)?$/.exec(raw);
  if (!match || date !== !match[4] || (zone && (date || match[7]))) return;
  const [, year, month, day, hour, minute, second, utc] = match;
  const start =
    year + '-' + month + '-' + day + (date ? '' : 'T' + hour + ':' + minute + ':' + second);
  // UTC is used only for checking calendar fields. Keep the wall clock and
  // source zone together. The meeting time never becomes a task deadline.
  const iso = (date ? start + 'T00:00:00' : start) + '.000Z';
  const ms = Date.parse(iso);
  if (!Number.isFinite(ms) || new Date(ms).toISOString() !== iso) return;
  return { start, zone: utc ? 'UTC' : zone };
}

export function parseMeetingCalendar(input: string) {
  if (input.length > calendarBytes || input.includes('\0')) throw new Error('invalid');
  const lines = input
    .replace(/^\uFEFF/, '')
    .replace(/\r\n?/g, '\n')
    .replace(/\n[ \t]/g, '')
    .trimEnd()
    .split('\n');
  if (
    lines.shift()?.toUpperCase() !== 'BEGIN:VCALENDAR' ||
    lines.pop()?.toUpperCase() !== 'END:VCALENDAR'
  )
    throw new Error('invalid');
  const events: MeetingEvent[] = [];
  const stack: string[] = [];
  let title = '';
  let when: ReturnType<typeof readStart>;
  let ignored = 0;
  let skip = false;
  let version = false;
  for (const line of lines) {
    if (!line) continue;
    const colon = line.indexOf(':');
    if (colon <= 0) throw new Error('invalid');
    const property = line.slice(0, colon);
    const key = property.split(';', 1)[0].toUpperCase();
    const value = line.slice(colon + 1);
    if (key === 'BEGIN') {
      if (stack.length > 8 || !/^[A-Za-z0-9-]+$/.test(value)) throw new Error('invalid');
      stack.push(value.toUpperCase());
      if (stack.length === 1 && stack[0] === 'VEVENT') {
        title = '';
        when = undefined;
        skip = false;
      }
    } else if (key === 'END') {
      if (stack.pop() !== value.toUpperCase()) throw new Error('invalid');
      if (!stack.length && value.toUpperCase() === 'VEVENT') {
        if (skip || !title || !when) ignored++;
        else events.push({ title, ...when });
        if (events.length + ignored > calendarLimit) throw new Error('limit');
      }
    } else if (!stack.length) {
      if (key === 'VERSION') version = value === '2.0';
      if (key === 'METHOD' && !/^(PUBLISH|REQUEST)$/i.test(value)) throw new Error('invalid');
    } else if (stack.length === 1 && stack[0] === 'VEVENT') {
      if (key === 'DTSTART') {
        if (when) skip = true;
        when = readStart(property, value);
        if (!when) skip = true;
      } else if (key === 'SUMMARY') {
        if (title || /;(?:ENCODING|VALUE)=/i.test(property)) skip = true;
        title = value.replace(/\\([nN,;\\])/g, (_, c: string) => (/[nN]/.test(c) ? ' ' : c)).trim();
        if (!title || title.length > 300 || /[\u202a-\u202e\u2066-\u2069]/u.test(title))
          skip = true;
      } else if (
        ['RRULE', 'RDATE', 'EXDATE', 'RECURRENCE-ID'].includes(key) ||
        (key === 'STATUS' && value.toUpperCase() === 'CANCELLED')
      )
        skip = true;
    }
  }
  if (stack.length || !version || (!events.length && !ignored)) throw new Error('invalid');
  events.sort((a, b) => a.start.localeCompare(b.start));
  return { events, ignored };
}

export async function readMeetingFile(file: File) {
  if (!/\.ics$/i.test(file.name) || !file.size || file.size > calendarBytes)
    throw new Error('invalid');
  const bytes = await file.arrayBuffer();
  if (bytes.byteLength > calendarBytes) throw new Error('invalid');
  return parseMeetingCalendar(new TextDecoder('utf-8', { fatal: true }).decode(bytes));
}
