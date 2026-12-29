import { describe, expect, it } from 'vitest';
import {
  QUICK_TUNNEL_ESCALATION_ATTEMPTS,
  isLoopbackHostname,
  isQuickTunnelHostname,
  shouldEscalateQuickTunnel,
} from './remoteRecovery';

describe('remoteRecovery helpers', () => {
  it('recognizes loopback hostnames case-insensitively', () => {
    expect(isLoopbackHostname('localhost')).toBe(true);
    expect(isLoopbackHostname('127.0.0.1')).toBe(true);
    expect(isLoopbackHostname('[::1]')).toBe(true);
    expect(isLoopbackHostname('NEXUS.LOCALHOST')).toBe(true);
    expect(isLoopbackHostname('nexus.example.com')).toBe(false);
    expect(isLoopbackHostname('abc.trycloudflare.com')).toBe(false);
  });

  it('detects quick tunnel hostnames', () => {
    expect(isQuickTunnelHostname('abc-123.trycloudflare.com')).toBe(true);
    expect(isQuickTunnelHostname('ABC.TRYCLOUDFLARE.COM')).toBe(true);
    expect(isQuickTunnelHostname('nexus.example.com')).toBe(false);
  });

  it('escalates quick tunnels only after threshold attempts', () => {
    expect(shouldEscalateQuickTunnel('abc.trycloudflare.com', 0)).toBe(false);
    expect(
      shouldEscalateQuickTunnel('abc.trycloudflare.com', QUICK_TUNNEL_ESCALATION_ATTEMPTS - 1),
    ).toBe(false);
    expect(
      shouldEscalateQuickTunnel('abc.trycloudflare.com', QUICK_TUNNEL_ESCALATION_ATTEMPTS),
    ).toBe(true);
    expect(shouldEscalateQuickTunnel('nexus.example.com', 10)).toBe(false);
  });
});
