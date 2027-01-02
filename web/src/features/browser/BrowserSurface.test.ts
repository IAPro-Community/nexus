import { describe, expect, it } from 'vitest';
import {
  applyBrowserActionViewport,
  BROWSER_VIEWPORT_PRESETS,
  formatTabTitle,
  isLikelyBrowserErrorTitle,
  isLoopbackPreviewUrl,
  nextBrowserViewport,
  normalizeBrowserURL,
  shouldUserControlTab,
  type NexusBrowserInfo,
} from './BrowserSurface';

describe('normalizeBrowserURL', () => {
  it('keeps existing http and https schemes intact', () => {
    expect(normalizeBrowserURL('http://localhost:3000')).toBe('http://localhost:3000');
    expect(normalizeBrowserURL('https://example.com/page')).toBe('https://example.com/page');
  });

  it('normalizes local addresses without scheme to http://', () => {
    expect(normalizeBrowserURL('localhost:3000')).toBe('http://localhost:3000');
    expect(normalizeBrowserURL('localhost:3000/api')).toBe('http://localhost:3000/api');
    expect(normalizeBrowserURL('127.0.0.1:8080')).toBe('http://127.0.0.1:8080');
    expect(normalizeBrowserURL('0.0.0.0:4000')).toBe('http://0.0.0.0:4000');
    expect(normalizeBrowserURL('[::1]:3000')).toBe('http://[::1]:3000');
  });

  it('normalizes external domains without scheme to https://', () => {
    expect(normalizeBrowserURL('google.com')).toBe('https://google.com');
    expect(normalizeBrowserURL('github.com/org/repo')).toBe('https://github.com/org/repo');
    expect(normalizeBrowserURL('//example.org')).toBe('https://example.org');
  });

  it('converts search terms and multi-word inputs to search engine URL', () => {
    expect(normalizeBrowserURL('nexus workspace os')).toBe(
      'https://www.google.com/search?q=nexus%20workspace%20os',
    );
    expect(normalizeBrowserURL('react documentation')).toBe(
      'https://www.google.com/search?q=react%20documentation',
    );
    expect(normalizeBrowserURL('notion')).toBe('https://www.google.com/search?q=notion');
  });

  it('handles empty or whitespace strings', () => {
    expect(normalizeBrowserURL('')).toBe('');
    expect(normalizeBrowserURL('   ')).toBe('');
  });
});

describe('loopback preview retry helpers', () => {
  it('identifies loopback URLs only', () => {
    expect(isLoopbackPreviewUrl('http://localhost:3000')).toBe(true);
    expect(isLoopbackPreviewUrl('http://127.0.0.1:8080/app')).toBe(true);
    expect(isLoopbackPreviewUrl('http://[::1]:5173')).toBe(true);
    expect(isLoopbackPreviewUrl('https://example.org')).toBe(false);
    expect(isLoopbackPreviewUrl('not a url')).toBe(false);
  });

  it('detects empty and browser error titles', () => {
    expect(isLikelyBrowserErrorTitle('')).toBe(true);
    expect(isLikelyBrowserErrorTitle('localhost')).toBe(true);
    expect(isLikelyBrowserErrorTitle('ERR_CONNECTION_REFUSED')).toBe(true);
    expect(isLikelyBrowserErrorTitle('Não é possível acessar esse site')).toBe(true);
    expect(isLikelyBrowserErrorTitle('Nexus App')).toBe(false);
  });
});

describe('formatTabTitle', () => {
  it('prefers explicit page title when present', () => {
    const candidate: NexusBrowserInfo = {
      id: 'session-1',
      project_id: 'p1',
      url: 'https://example.com/docs',
      title: 'Documentation · IAPro Nexus',
      width: 1280,
      height: 800,
    };
    expect(formatTabTitle(candidate)).toBe('Documentation · IAPro Nexus');
  });

  it('formats clean domain and path when title is absent', () => {
    const candidate: NexusBrowserInfo = {
      id: 'session-2',
      project_id: 'p1',
      url: 'https://github.com/IAPro-Community/nexus',
      width: 1280,
      height: 800,
    };
    expect(formatTabTitle(candidate)).toBe('github.com/IAPro-Communi');
  });

  it('formats agent label for agent-owned sessions without URL or title', () => {
    const candidate: NexusBrowserInfo = {
      id: 'session-3',
      project_id: 'p1',
      url: '',
      owner_runtime_id: 'agy-06GQFCC3DFS0TGZHM3QC',
      width: 1280,
      height: 800,
    };
    expect(formatTabTitle(candidate)).toBe('Agente · agy-06GQ');
  });

  it('falls back to session ID slice when no other identifiers exist', () => {
    const candidate: NexusBrowserInfo = {
      id: 'abcdef1234567890',
      project_id: 'p1',
      url: '',
      width: 1280,
      height: 800,
    };
    expect(formatTabTitle(candidate)).toBe('Aba · abcdef');
  });
});

describe('nextBrowserViewport', () => {
  it('cycles phone, tablet and desktop inside the same browser session', () => {
    expect(nextBrowserViewport(1280, 800)).toMatchObject({
      id: 'phone',
      width: 390,
      height: 844,
    });
    expect(nextBrowserViewport(390, 844)).toMatchObject({
      id: 'tablet',
      width: 820,
      height: 1180,
    });
    expect(nextBrowserViewport(820, 1180)).toMatchObject({
      id: 'desktop',
      width: 1280,
      height: 800,
    });
  });

  it('starts the cycle from phone when the session has no known viewport', () => {
    expect(nextBrowserViewport(undefined, undefined)).toMatchObject({ id: 'phone' });
  });

  it('keeps every device preview with an explicit label and size', () => {
    expect(BROWSER_VIEWPORT_PRESETS.map((preset) => preset.id)).toEqual([
      'phone',
      'tablet',
      'desktop',
    ]);
    for (const preset of BROWSER_VIEWPORT_PRESETS) {
      expect(preset.width).toBeGreaterThan(0);
      expect(preset.height).toBeGreaterThan(0);
      expect(preset.label).toContain(`${preset.width}x${preset.height}`);
    }
  });
});

describe('shouldUserControlTab', () => {
  it('defaults to controlling human-owned tabs without owner_runtime_id', () => {
    const humanTab: NexusBrowserInfo = {
      id: 'tab-human-1',
      project_id: 'p1',
      url: 'https://example.org',
      width: 1280,
      height: 800,
    };
    const userControlledSet = new Set<string>();
    expect(shouldUserControlTab(humanTab, userControlledSet)).toBe(true);
  });

  it('defaults to observer mode (no control) for agent-owned tabs', () => {
    const agentTab: NexusBrowserInfo = {
      id: 'tab-agent-1',
      project_id: 'p1',
      url: 'https://example.org',
      owner_runtime_id: 'agent-runtime-123',
      width: 1280,
      height: 800,
    };
    const userControlledSet = new Set<string>();
    expect(shouldUserControlTab(agentTab, userControlledSet)).toBe(false);
  });

  it('preserves control when switching to an agent tab the user previously took over', () => {
    const agentTab: NexusBrowserInfo = {
      id: 'tab-agent-1',
      project_id: 'p1',
      url: 'https://example.org',
      owner_runtime_id: 'agent-runtime-123',
      width: 1280,
      height: 800,
    };
    const userControlledSet = new Set<string>(['tab-agent-1']);
    expect(shouldUserControlTab(agentTab, userControlledSet)).toBe(true);
  });

  it('keeps multi-tab permissions consistent when switching back and forth', () => {
    const humanTab: NexusBrowserInfo = {
      id: 'tab-human',
      project_id: 'p1',
      url: 'https://google.com',
      width: 1280,
      height: 800,
    };
    const agentTab: NexusBrowserInfo = {
      id: 'tab-agent',
      project_id: 'p1',
      url: 'https://cloudflare.com',
      owner_runtime_id: 'runtime-xyz',
      width: 1280,
      height: 800,
    };
    const userControlledSet = new Set<string>(['tab-human']);

    // Human tab is always controlled
    expect(shouldUserControlTab(humanTab, userControlledSet)).toBe(true);

    // Agent tab starts in observer mode
    expect(shouldUserControlTab(agentTab, userControlledSet)).toBe(false);

    // User takes over agent tab ("Assumir")
    userControlledSet.add(agentTab.id);
    expect(shouldUserControlTab(agentTab, userControlledSet)).toBe(true);

    // Switching back to human tab retains control
    expect(shouldUserControlTab(humanTab, userControlledSet)).toBe(true);

    // Switching back to agent tab retains takeover control
    expect(shouldUserControlTab(agentTab, userControlledSet)).toBe(true);

    // User releases agent tab ("Você" clicked -> release)
    userControlledSet.delete(agentTab.id);
    expect(shouldUserControlTab(agentTab, userControlledSet)).toBe(false);
    expect(shouldUserControlTab(humanTab, userControlledSet)).toBe(true);
  });
});

describe('applyBrowserActionViewport', () => {
  const baseSession: NexusBrowserInfo = {
    id: 'sess-1',
    url: 'http://localhost:3000',
    title: 'Fixture',
    width: 390,
    height: 844,
  } as NexusBrowserInfo;

  it('advances the session viewport after a viewport action is applied', () => {
    const tablet = BROWSER_VIEWPORT_PRESETS[1];
    const applied = applyBrowserActionViewport(
      baseSession,
      { type: 'viewport', width: tablet.width, height: tablet.height },
      { ...baseSession, width: tablet.width, height: tablet.height },
    );
    expect(applied.width).toBe(820);
    expect(applied.height).toBe(1180);
    expect(nextBrowserViewport(applied.width, applied.height).id).toBe('desktop');
  });

  it('keeps the session untouched for non-viewport actions', () => {
    const applied = applyBrowserActionViewport(baseSession, { type: 'reload' }, baseSession);
    expect(applied).toBe(baseSession);
  });
});
