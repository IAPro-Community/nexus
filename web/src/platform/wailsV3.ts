import type {
  DesktopBootstrapInfo,
  FilePickerOptions,
  NativeVoiceRecording,
  NotificationOptions,
  PlatformCapabilities,
} from './capabilities';

type WailsV3Invoker = (methodName: string, ...args: unknown[]) => Promise<unknown>;

const runtimeInvoker: WailsV3Invoker = async (methodName, ...args) => {
  const { Call } = await import('@wailsio/runtime');
  return await Call.ByName(methodName, ...args);
};

let activeInvoker: WailsV3Invoker = runtimeInvoker;

export function setWailsV3InvokerForTests(invoker?: WailsV3Invoker): void {
  activeInvoker = invoker ?? runtimeInvoker;
}

const desktopServicePackage = 'github.com/IAPro-Community/nexus/internal/desktop';

function call<T>(service: 'App', method: string, ...args: unknown[]): Promise<T> {
  return activeInvoker(`${desktopServicePackage}.${service}.${method}`, ...args) as Promise<T>;
}

export const appV3 = {
  getBootstrapInfo: () => call<DesktopBootstrapInfo>('App', 'GetBootstrapInfo'),
  refreshBootstrapFromCore: () => call<DesktopBootstrapInfo>('App', 'RefreshBootstrapFromCore'),
  getCapabilities: () => call<PlatformCapabilities>('App', 'GetCapabilities'),
  getDesktopAutoStartEnabled: () => call<boolean>('App', 'GetDesktopAutoStartEnabled'),
  setDesktopAutoStartEnabled: (enabled: boolean) =>
    call<void>('App', 'SetDesktopAutoStartEnabled', enabled),
  selectDirectory: (title = '') => call<string>('App', 'SelectDirectory', title),
  selectFile: (options: FilePickerOptions = { title: '', defaultPath: '', filters: [] }) =>
    call<string>('App', 'SelectFile', options),
  showNotification: (options: NotificationOptions) =>
    call<void>('App', 'ShowNotification', options),
  openExternal: (url: string) => call<void>('App', 'OpenExternal', url),
  getSystemTheme: () => call<'light' | 'dark' | 'unknown'>('App', 'GetSystemTheme'),
  startVoiceCapture: () => call<void>('App', 'StartVoiceCapture'),
  stopVoiceCapture: () => call<NativeVoiceRecording>('App', 'StopVoiceCapture'),
  cancelVoiceCapture: () => call<void>('App', 'CancelVoiceCapture'),
  isMaximized: () => call<boolean>('App', 'IsMaximized'),
  minimizeWindow: () => call<void>('App', 'MinimizeWindow'),
  maximizeWindow: () => call<void>('App', 'MaximizeWindow'),
  unmaximizeWindow: () => call<void>('App', 'UnmaximizeWindow'),
  closeWindow: () => call<void>('App', 'CloseWindow'),
  quitApp: () => call<void>('App', 'QuitApp'),
};
