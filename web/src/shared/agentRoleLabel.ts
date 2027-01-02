import type { TFunction } from 'i18next';

/** The name of an agent's role as the person reads it; unknown ones as stored. */
export function agentRoleLabel(t: TFunction, role: string): string {
  return t(`agents.agentModes.${role}.name`, { defaultValue: role });
}
