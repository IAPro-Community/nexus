// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ConnectReturn } from './ConnectReturn';
import { inConnectFrame, rememberConnectFrame, tellConnect } from './connectFrame';
import { CONNECT_ORIGIN } from './nexusConnect';

const postMessage = vi.fn();
const framed = () =>
  Object.defineProperty(window, 'parent', { configurable: true, value: { postMessage } });

beforeEach(() => vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true));
afterEach(() => {
  Object.defineProperty(window, 'parent', { configurable: true, value: window });
  window.sessionStorage.clear();
  postMessage.mockClear();
  vi.unstubAllGlobals();
});

describe('the Connect frame', () => {
  it('needs both a frame around the page and a Connect link', () => {
    rememberConnectFrame(new URLSearchParams('embed=1'));
    expect(inConnectFrame()).toBe(false);
    framed();
    expect(inConnectFrame()).toBe(false);
    rememberConnectFrame(new URLSearchParams('embed=1'));
    expect(inConnectFrame()).toBe(true);
  });

  it('only ever talks to the Connect origin', () => {
    tellConnect({ type: 'remoteconnect:ready' });
    expect(postMessage).not.toHaveBeenCalled();
    framed();
    rememberConnectFrame(new URLSearchParams('embed=1'));
    tellConnect({ type: 'remoteconnect:reconnect' });
    expect(postMessage).toHaveBeenCalledWith({ type: 'remoteconnect:reconnect' }, CONNECT_ORIGIN);
  });

  const mount = async () => {
    const host = document.createElement('div');
    const root = createRoot(host);
    await act(async () =>
      root.render(
        <ConnectReturn message={{ type: 'remoteconnect:reconnect' }}>Voltar</ConnectReturn>,
      ),
    );
    return host;
  };

  it('links back to Connect on a full page', async () => {
    const host = await mount();
    expect(host.querySelector('a')?.getAttribute('href')).toBe(CONNECT_ORIGIN);
  });

  it('asks Connect instead of loading it inside itself when framed', async () => {
    framed();
    rememberConnectFrame(new URLSearchParams('embed=1'));
    const host = await mount();
    expect(host.querySelector('a')).toBeNull();
    await act(async () => host.querySelector('button')!.click());
    expect(postMessage).toHaveBeenCalledWith({ type: 'remoteconnect:reconnect' }, CONNECT_ORIGIN);
  });
});
