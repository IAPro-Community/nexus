// What was typed and not sent, per conversation. It lives only while the app is
// open: nothing is written to the device, and a session that ends takes it.
const unsent = new Map<string, string>();

export const unsentText = (key: string): string => unsent.get(key) ?? '';

export function keepUnsentText(key: string, text: string): void {
  if (text) unsent.set(key, text);
  else unsent.delete(key);
}

if (typeof window !== 'undefined') {
  window.addEventListener('nexus:session-expired', () => unsent.clear());
}
