import { describe, expect, it } from 'vitest';
import {
  calendarBytes,
  calendarLimit,
  parseMeetingCalendar,
  readMeetingFile,
} from './nexMeetingCalendar';
const calendar = (content: string) =>
  'BEGIN:VCALENDAR\r\nVERSION:2.0\r\n' + content + '\r\nEND:VCALENDAR\r\n';
const event = (content: string) => 'BEGIN:VEVENT\r\n' + content + '\r\nEND:VEVENT';
const valid = event('DTSTART:20310204T103000Z\r\nSUMMARY:Work');
describe('local iCalendar', () => {
  it('preserves event wall times, all-day dates, zones and folded escaped titles', () => {
    expect(
      parseMeetingCalendar(
        calendar(
          [
            valid,
            event('DTSTART;VALUE=DATE:20310131\r\nSUMMARY:Festa\\, Lu\r\n iz'),
            event('DTSTART;TZID=America/Cuiaba:20310211T150000\r\nSUMMARY:Planning'),
            event('DTSTART:20310206T130000\r\nSUMMARY:Coffee'),
          ].join('\r\n'),
        ),
      ),
    ).toEqual({
      events: [
        { title: 'Festa, Luiz', start: '2031-01-31', zone: '' },
        { title: 'Work', start: '2031-02-04T10:30:00', zone: 'UTC' },
        { title: 'Coffee', start: '2031-02-06T13:00:00', zone: '' },
        { title: 'Planning', start: '2031-02-11T15:00:00', zone: 'America/Cuiaba' },
      ],
      ignored: 0,
    });
  });
  it('ignores embedded alarm fields, URLs and attachments without interpreting markup', () => {
    const result = parseMeetingCalendar(
      calendar(
        event(
          [
            'SUMMARY:<b>Read only</b>',
            'DTSTART:20310204T103000Z',
            'DESCRIPTION:Do not send this',
            'ATTACH:https://example.invalid/demo',
            'URL:https://example.invalid/other',
            'BEGIN:VALARM',
            'SUMMARY:Malicious title',
            'ACTION:EMAIL',
            'END:VALARM',
          ].join('\r\n'),
        ),
      ),
    );
    expect(result.events).toEqual([
      { title: '<b>Read only</b>', start: '2031-02-04T10:30:00', zone: 'UTC' },
    ]);
  });
  it.each([
    'DTSTART:20310230T100000Z',
    'DTSTART:20310228T106000Z',
    'DTSTART;TZID=Moon/Base:20310228T103000',
    'DTSTART;TZID=Europe/London:20310228T103000Z',
    'DTSTART:20310228T103000Z\nRRULE:FREQ=DAILY',
    'DTSTART:20310228T103000Z\nSTATUS:CANCELLED',
    'DTSTART:20310228T103000Z\nSUMMARY:Ambiguous',
    'DTSTART:20310228T103000Z\nDTSTART:20310227T103000Z',
  ])('omits unsupported, ambiguous, recurring and cancelled events %#', (fields) => {
    expect(parseMeetingCalendar(calendar(event('SUMMARY:Test\n' + fields)))).toEqual({
      events: [],
      ignored: 1,
    });
  });
  it.each([
    '',
    'BEGIN:VEVENT',
    calendar('METHOD:CANCEL\n' + valid),
    calendar('BEGIN:VEVENT\nSUMMARY:Unclosed'),
    calendar('BEGIN:VEVENT\nEND:VTODO'),
    calendar(valid).replace('VERSION:2.0', 'VERSION:1.0'),
    'x'.repeat(calendarBytes + 1),
    calendar(
      Array(calendarLimit + 1)
        .fill(valid)
        .join('\n'),
    ),
  ])('fails closed on invalid or oversized input %#', (body) => {
    expect(() => parseMeetingCalendar(body)).toThrow();
  });
  it('checks extension, byte length and UTF-8 before parsing', async () => {
    await expect(readMeetingFile(new File([calendar(valid)], 'test.csv'))).rejects.toThrow();
    await expect(
      readMeetingFile(new File(['x'.repeat(calendarBytes + 1)], 'test.ics')),
    ).rejects.toThrow();
    await expect(readMeetingFile(new File([new Uint8Array([255])], 'test.ics'))).rejects.toThrow();
    expect((await readMeetingFile(new File([calendar(valid)], 'agenda.ICS'))).events.length).toBe(
      1,
    );
  });
});
