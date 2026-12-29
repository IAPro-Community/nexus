import { isDesktopApp } from './wailsHost';
import { PlatformBridge, setPlatformBridge } from './platformBridge';
import { WebBridge } from './webBridge';
import { DesktopBridge } from './desktopBridge';

export * from './capabilities';
export * from './platformBridge';
export * from './webBridge';
export * from './desktopBridge';
export * from './wailsV3';

export { isDesktopApp };

export function initPlatformBridge(): PlatformBridge {
  const bridge = isDesktopApp() ? new DesktopBridge() : new WebBridge();
  setPlatformBridge(bridge);
  return bridge;
}
