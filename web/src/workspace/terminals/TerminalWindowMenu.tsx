import React from 'react';
import { MoreHorizontal } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { DropdownMenu, IconButton, type ContextMenuItem } from '../../design-system';
import menu from '../../shared/rowMenu.module.scss';

export const terminalMenuId = (viewId: string) => `nx-terminal-menu-${viewId}`;

/** The right-click actions of a terminal, reachable by keyboard and touch. */
export const TerminalWindowMenu: React.FC<{
  viewId: string;
  name: string;
  items: ContextMenuItem[];
}> = ({ viewId, name, items }) => {
  const { t } = useTranslation();
  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <IconButton id={terminalMenuId(viewId)} label={t('terminalsView.more', { name })}>
          <MoreHorizontal size={15} />
        </IconButton>
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content className={menu.menu} align="end" sideOffset={4} collisionPadding={8}>
          {items.map((item) =>
            item.type === 'separator' ? (
              <DropdownMenu.Separator key={item.id} className={menu.separator} />
            ) : (
              <DropdownMenu.Item
                key={item.id}
                className={menu.item}
                data-tone={item.danger ? 'danger' : undefined}
                disabled={item.disabled}
                onSelect={item.onSelect}
              >
                {item.icon} {item.label}
              </DropdownMenu.Item>
            ),
          )}
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  );
};
