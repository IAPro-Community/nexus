import { describe, expect, it } from 'vitest';
import { readWorkspaceStyles } from './workspaceStylesTestUtils';

const styles = readWorkspaceStyles();

describe('workspace surface layering and responsive resource layout', () => {
  it('keeps attention surfaces above desktop windows and below modal layers', () => {
    expect(styles).toMatch(/--nx-z-attention:\s*11000;/);
    expect(styles).toMatch(/--nx-z-drawer:\s*12000;/);
    expect(styles).toMatch(
      /\.nx-attention-radar__panel\s*\{[\s\S]*?z-index:\s*var\(--nx-z-attention\);/,
    );
    expect(styles).toMatch(
      /\.nx-context-drawer\s*\{[\s\S]*?z-index:\s*calc\(1 \+ var\(--nx-z-drawer\)\);/,
    );
    expect(styles).toMatch(/--nx-z-modal-backdrop:\s*13000;/);
    expect(styles).toMatch(/--nx-z-toast:\s*12500;/);
    expect(styles).toMatch(
      /\.nx-attention-toaster-root \[data-sonner-toaster\]\s*\{[\s\S]*?z-index:\s*var\(--nx-z-toast\) !important;/,
    );
    expect(styles).not.toMatch(/z-index:\s*20000/);
  });

  it('gives the browser an independent scroll path without changing Wails layout', () => {
    expect(styles).toMatch(
      /:root\[data-nexus-platform="web"\] \.nx-workspace-host\s*\{[\s\S]*?overflow:\s*auto;/,
    );
    expect(styles).toMatch(
      /:root\[data-nexus-platform="web"\] \.nx-workspace-panel\[data-active="true"\]\s*\{[\s\S]*?overflow-y:\s*auto;/,
    );
  });

  it('keeps the mobile rail overlay immediately below its drawer layer', () => {
    expect(styles).toMatch(/--nx-z-drawer-overlay:\s*11999;/);
    expect(styles).toMatch(
      /\.nx-project-rail-overlay\s*\{[^}]*?z-index:\s*var\(--nx-z-drawer-overlay\);/,
    );
    expect(styles).toMatch(
      /\.nx-os-shell--zen \.nx-project-rail-overlay\s*\{[^}]*?z-index:\s*var\(--nx-z-drawer-overlay\);/,
    );
  });

  it('renders provider resources in two desktop columns and one mobile column', () => {
    expect(styles).toMatch(
      /\.nx-resource-account-list\s*\{[\s\S]*?grid-template-columns:\s*repeat\(2,\s*minmax\(0,\s*1fr\)\);/,
    );
    expect(styles).toMatch(
      /@media \(max-width:\s*680px\)\s*\{[\s\S]*?\.nx-resource-account-list\s*\{[\s\S]*?grid-template-columns:\s*1fr;/,
    );
  });
  it('keeps notices at the top, away from Send and the phone tabs', () => {
    const rules = [...styles.matchAll(/\.nx-notification-center\s*\{([^}]*)\}/g)];
    expect(rules).toHaveLength(1);
    expect(rules[0][1]).toMatch(/\btop:/);
    expect(rules[0][1]).not.toMatch(/\bbottom:/);
  });
  it('never writes calc() with var() as the first operand', () => {
    // The production minifier drops the space before "+"/"-" after var(),
    // which makes the declaration invalid (e.g. the drawer lost its z-index
    // and rendered under its own blurred backdrop).
    expect(styles).not.toMatch(/calc\(\s*var\([^)]*\)\s*[+-]/);
  });
});
