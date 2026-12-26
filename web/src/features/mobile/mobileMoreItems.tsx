import React from 'react';
import {
  Command,
  FileOutput,
  FolderKanban,
  Gauge,
  History,
  MessageSquare,
  PenLine,
  Settings,
  Workflow,
} from 'lucide-react';
import type { TFunction } from 'i18next';
import type { MobileMoreItem } from './MobileNav';

/** Everything that is not part of the daily phone flow. */
export function mobileMoreItems({
  t,
  optionalFeatures,
  onOpen,
  onCommands,
}: {
  t: TFunction;
  optionalFeatures: boolean;
  onOpen: (kind: string) => void;
  onCommands: () => void;
}): MobileMoreItem[] {
  const surface = (id: string, label: string, Icon: React.ElementType): MobileMoreItem => ({
    id,
    label,
    icon: <Icon size={18} strokeWidth={1.75} aria-hidden="true" />,
    onSelect: () => onOpen(id),
  });
  return [
    surface('resources', t('nav.resources'), Gauge),
    surface('sessions', t('nav.sessions'), History),
    surface('outputs', t('nav.outputs'), FileOutput),
    surface('projects', t('mobile.projects'), FolderKanban),
    ...(optionalFeatures
      ? [
          surface('work', t('nav.work'), PenLine),
          surface('missions', t('nav.missions'), Workflow),
          surface('chat', t('nav.chat'), MessageSquare),
        ]
      : []),
    {
      id: 'commands',
      label: t('mobile.commands'),
      icon: <Command size={18} strokeWidth={1.75} aria-hidden="true" />,
      onSelect: onCommands,
    },
    surface('settings', t('nav.settings'), Settings),
  ];
}
