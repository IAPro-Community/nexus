export const providerLoginCommand = (provider: string, profile: string): string =>
  profile === provider ? `nexus login ${provider}` : `nexus login ${provider} ${profile}`;

export const providerCommandForAction = (
  provider: string,
  profile: string,
  login: boolean,
): string => (login ? providerLoginCommand(provider, profile) : `nexus ${provider}:${profile}`);
