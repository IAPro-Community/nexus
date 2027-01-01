import { SETTINGS_SECTIONS } from '../../features/settings/settingsSections';
import type { NexusCommand } from './registry';

/** Places the palette could not reach: creating, the chat, the review, each settings section. */
export function destinationCommands({
  t,
  open,
  newAgent,
  review,
  voice,
}: {
  t: (key: string, params?: Record<string, unknown>) => string;
  open: (kind: string) => void;
  newAgent: () => void;
  /** Missing where the review has no window, as on a phone. */
  review?: () => void;
  voice: boolean;
}): NexusCommand[] {
  return [
    {
      id: 'new-agent',
      label: t('workspace.newAgent'),
      group: t('commands.project'),
      keywords: ['agent', 'create', 'criar'],
      run: newAgent,
    },
    {
      id: 'chat',
      label: t('commands.open', { name: t('nav.chat') }),
      group: t('commands.project'),
      keywords: ['conversation', 'conversa', 'ask', 'perguntar'],
      run: () => open('chat'),
    },
    ...(review
      ? [
          {
            id: 'review',
            label: t('commands.open', { name: t('review.title') }),
            group: t('commands.project'),
            keywords: ['diff', 'changes', 'git', 'alterações'],
            run: review,
          },
        ]
      : []),
    ...SETTINGS_SECTIONS.filter((id) => voice || id !== 'voice').map((id) => ({
      id: `settings-${id}`,
      label: t('commands.settingsSection', { name: t(`settings.sections.${id}`) }),
      group: 'Nexus',
      keywords: ['settings', 'configurações', id],
      run: () => open(`settings-${id}`),
    })),
  ];
}
