// Which conversation was on screen in each project, to come back to it. Only
// the identifier is kept on the device.
const key = (projectId: string) => `iapro:nexus:chat-last:v1:${projectId}`;

export function lastViewedChat(projectId: string): string {
  try {
    return window.localStorage.getItem(key(projectId)) ?? '';
  } catch {
    return '';
  }
}

export function rememberViewedChat(projectId: string, sessionId: string): void {
  try {
    window.localStorage.setItem(key(projectId), sessionId);
  } catch {
    // Private mode: the chat opens on the most recent conversation.
  }
}
