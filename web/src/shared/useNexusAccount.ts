export const USE_NEXUS_ACCOUNT = 'nexus:use-nexus-account';

export type UseNexusAccountRequest = { runtimeId: string; provider: string };

/** Asks for the dialog that continues a typed agent with a Nexus account. */
export function offerNexusAccount(request: UseNexusAccountRequest): void {
  window.dispatchEvent(new CustomEvent(USE_NEXUS_ACCOUNT, { detail: request }));
}
