import { useEffect, useState } from 'react';
import { getWebSocketEndpoint } from '../../api';
import { parseTerminalFrame, ProtocolScrubber } from '../../nexus/terminalProtocol';
import { stripAnsiEscapeSequences } from '../conversation';

const MAX_CHARS = 16_384;

/**
 * What the agent prints while it works. Observation only: input stays with the
 * terminal, and the saved turn remains the source of the answer.
 */
export function useLiveOutput(runtimeId: string): string {
  const [output, setOutput] = useState('');
  useEffect(() => {
    setOutput('');
    if (!runtimeId) return undefined;
    const socket = new WebSocket(
      getWebSocketEndpoint(`/api/v1/runtimes/${encodeURIComponent(runtimeId)}/terminal`),
    );
    let raw = '';
    const scrubber = new ProtocolScrubber();
    socket.onmessage = (event) => {
      const frame = parseTerminalFrame(event.data);
      // Lease, state and other control frames are not output.
      if (frame.type !== 'output') return;
      raw = (raw + scrubber.scrub(frame.data)).slice(-MAX_CHARS);
      setOutput(stripAnsiEscapeSequences(raw).trim());
    };
    return () => {
      socket.onmessage = null;
      socket.close();
    };
  }, [runtimeId]);
  return output;
}
