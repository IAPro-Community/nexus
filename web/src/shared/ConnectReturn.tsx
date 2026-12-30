import React from 'react';
import { inConnectFrame, tellConnect, type FrameMessage } from './connectFrame';
import { CONNECT_ORIGIN } from './nexusConnect';

/**
 * The way back to Nexus Connect. Inside its frame a link would load Connect
 * within itself, which it refuses, so the frame is asked to act instead.
 */
export const ConnectReturn: React.FC<{
  message: FrameMessage;
  hash?: string;
  className?: string;
  tone?: 'brand';
  children: React.ReactNode;
}> = ({ message, hash = '', className, tone, children }) =>
  inConnectFrame() ? (
    <button
      type="button"
      className={className ?? 'nx-button'}
      data-tone={tone}
      onClick={() => tellConnect(message)}
    >
      {children}
    </button>
  ) : (
    <a href={`${CONNECT_ORIGIN}${hash}`} className={className} data-tone={tone}>
      {children}
    </a>
  );
