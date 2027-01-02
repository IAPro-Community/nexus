/** "22:00" in UTC as this computer's clock shows it today; '' when unreadable. */
export function localTimeOfUTC(value: string, now = new Date()): string {
  const match = /^(\d{1,2}):(\d{2})$/.exec(value.trim());
  if (!match || Number(match[1]) > 23 || Number(match[2]) > 59) return '';
  const date = new Date(now);
  date.setUTCHours(Number(match[1]), Number(match[2]), 0, 0);
  return `${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}`;
}
