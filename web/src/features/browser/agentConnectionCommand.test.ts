import { describe, expect, it } from 'vitest';
import { agentConnectionCommand } from './agentConnectionCommand';

describe('agentConnectionCommand', () => {
  it('uses the command of an agent that exists, with the token outside the command line', () => {
    const command = agentConnectionCommand('http://127.0.0.1:13000/api/v1/browser/mcp', 'tok-1');
    expect(command.split('\n')).toEqual([
      "export NEXUS_BROWSER_TOKEN='tok-1'",
      "codex mcp add nexus-browser --url 'http://127.0.0.1:13000/api/v1/browser/mcp' --bearer-token-env-var NEXUS_BROWSER_TOKEN",
    ]);
  });
});
