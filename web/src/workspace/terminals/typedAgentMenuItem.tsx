import { UserRound } from 'lucide-react';
import type { TFunction } from 'i18next';
import type { ContextMenuItem } from '../../design-system';
import { offerNexusAccount } from '../../shared/useNexusAccount';
import type { WorkspaceSurface } from '../model';

/** The same offer as the header button, which a narrow terminal has no room for. */
export function typedAgentMenuItems(surface: WorkspaceSurface, t: TFunction): ContextMenuItem[] {
  const { typedAgent, typedOffer, runtimeId } = surface.data ?? {};
  if (!typedAgent || typedOffer !== 'true' || !runtimeId) return [];
  return [
    {
      type: 'item',
      id: 'use-nexus-account',
      label: t('typedAgent.use'),
      icon: <UserRound size={15} aria-hidden="true" />,
      onSelect: () => offerNexusAccount({ runtimeId, provider: typedAgent }),
    },
  ];
}
