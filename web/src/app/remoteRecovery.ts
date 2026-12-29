const LOOPBACK_HOSTS = new Set([
  'localhost',
  '127.0.0.1',
  '[::1]',
  'nexus.localhost',
  'nexus.dev',
  'wails.localhost',
]);

export const QUICK_TUNNEL_ESCALATION_ATTEMPTS = 2;

export function isLoopbackHostname(hostname: string): boolean {
  return LOOPBACK_HOSTS.has(hostname.trim().toLowerCase());
}

export function isQuickTunnelHostname(hostname: string): boolean {
  return hostname.trim().toLowerCase().endsWith('.trycloudflare.com');
}

export function shouldEscalateQuickTunnel(hostname: string, failedAttempts: number): boolean {
  return isQuickTunnelHostname(hostname) && failedAttempts >= QUICK_TUNNEL_ESCALATION_ATTEMPTS;
}
