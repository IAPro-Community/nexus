/**
 * What a person pastes to connect a Codex opened outside Nexus. Nexus itself has
 * no MCP client: agents it starts receive the browser without any of this.
 */
export function agentConnectionCommand(url: string, token: string): string {
  return `export NEXUS_BROWSER_TOKEN='${token}'\ncodex mcp add nexus-browser --url '${url}' --bearer-token-env-var NEXUS_BROWSER_TOKEN`;
}
