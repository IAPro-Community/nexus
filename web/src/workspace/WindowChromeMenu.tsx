import React, { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { useTranslation } from 'react-i18next';
import { clampMenuPosition, type ContextMenuPoint } from '../design-system';

export const WINDOW_ACCENTS = [
  'var(--nx-info)',
  'var(--nx-success)',
  'var(--nx-warning)',
  'var(--nx-accent)',
  'var(--nx-accent-text)',
  'var(--nx-danger)',
];
export const WINDOW_ICONS = ['⌘', '⚡', '◆', '●', '★', '◎'];

export const WindowChromeMenu: React.FC<{
  position: ContextMenuPoint;
  onClose: () => void;
  customTitle: string;
  allowAiTitle: boolean;
  accent: string;
  icon: string;
  onPatch: (chrome: {
    customTitle?: string;
    allowAiTitle?: boolean;
    accent?: string;
    icon?: string;
  }) => void;
}> = ({ position, onClose, customTitle, allowAiTitle, accent, icon, onPatch }) => {
  const { t } = useTranslation();
  const menuRef = useRef<HTMLDivElement>(null);
  const nameRef = useRef<HTMLInputElement>(null);
  const [draft, setDraft] = useState(customTitle);

  useLayoutEffect(() => {
    const menu = menuRef.current;
    if (!menu) return;
    const { width, height } = menu.getBoundingClientRect();
    const next = clampMenuPosition(
      position.x,
      position.y,
      width,
      height,
      window.innerWidth,
      window.innerHeight,
    );
    menu.style.left = `${next.x}px`;
    menu.style.top = `${next.y}px`;
  }, [position]);

  useEffect(() => {
    const onPointerDown = (event: PointerEvent) => {
      if (event.target instanceof Node && menuRef.current?.contains(event.target)) return;
      // Leaving the field is what saves the name.
      if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
      onClose();
    };
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') onClose();
    };
    window.addEventListener('pointerdown', onPointerDown, true);
    window.addEventListener('keydown', onKey);
    return () => {
      window.removeEventListener('pointerdown', onPointerDown, true);
      window.removeEventListener('keydown', onKey);
    };
  }, [onClose]);

  // The menu that opened this panel gives the focus back to its button first.
  useEffect(() => {
    const timer = window.setTimeout(() => nameRef.current?.focus(), 60);
    return () => window.clearTimeout(timer);
  }, []);

  const skipBlurCommit = useRef(false);
  const commitTitle = () => {
    if (skipBlurCommit.current) return;
    const trimmed = draft.trim();
    if (trimmed !== customTitle) {
      onPatch({ customTitle: trimmed });
    }
  };

  return createPortal(
    <div
      className="nx-desktop-window__chrome-menu"
      role="dialog"
      aria-label={t('workspace.customizeWindow', 'Personalizar janela')}
      ref={menuRef}
      style={{ left: position.x, top: position.y }}
      onPointerDown={(event) => event.stopPropagation()}
    >
      <label>
        {t('workspace.customTitle', 'Nome personalizado')}
        <input
          ref={nameRef}
          value={draft}
          onChange={(event) => setDraft(event.target.value)}
          onBlur={commitTitle}
          onKeyDown={(event) => {
            if (event.key === 'Enter') {
              commitTitle();
              onClose();
            } else if (event.key === 'Escape') {
              event.stopPropagation();
              skipBlurCommit.current = true;
              setDraft(customTitle);
              onClose();
            }
          }}
          placeholder={t('workspace.windowTitlePlaceholder', 'Identidade da janela')}
        />
      </label>
      <label className="nx-desktop-window__ai-title-toggle">
        <input
          type="checkbox"
          checked={allowAiTitle}
          onChange={(event) => onPatch({ allowAiTitle: event.target.checked })}
        />
        <span>{t('workspace.allowAiTitle', 'Permitir que a IA atualize o título')}</span>
      </label>
      <p className="nx-desktop-window__ai-title-help">
        {t(
          'workspace.allowAiTitleHelp',
          'O nome personalizado permanece salvo. A IA pode atualizar o título principal quando esta opção estiver ativa.',
        )}
      </p>
      <div
        className="nx-desktop-window__chrome-row"
        role="group"
        aria-label={t('workspace.titleColor', 'Cor do título')}
      >
        <button
          type="button"
          className="nx-desktop-window__swatch nx-desktop-window__swatch--clear"
          data-active={!accent ? 'true' : 'false'}
          aria-pressed={!accent}
          title={t('workspace.noColor', 'Sem cor')}
          onClick={() => {
            onPatch({ accent: '' });
            onClose();
          }}
        />
        {WINDOW_ACCENTS.map((color, index) => (
          <button
            key={color}
            type="button"
            className="nx-desktop-window__swatch"
            data-active={accent === color ? 'true' : 'false'}
            aria-pressed={accent === color}
            style={{ background: color }}
            aria-label={t('terminalsView.color', { n: index + 1 })}
            onClick={() => {
              onPatch({ accent: color });
              onClose();
            }}
          />
        ))}
      </div>
      <div
        className="nx-desktop-window__chrome-row"
        role="group"
        aria-label={t('workspace.icon', 'Ícone')}
      >
        <button
          type="button"
          className="nx-desktop-window__icon-pick"
          data-active={!icon ? 'true' : 'false'}
          aria-pressed={!icon}
          title={t('workspace.noIcon', 'Sem ícone')}
          onClick={() => {
            onPatch({ icon: '' });
            onClose();
          }}
        >
          —
        </button>
        {WINDOW_ICONS.map((glyph) => (
          <button
            key={glyph}
            type="button"
            className="nx-desktop-window__icon-pick"
            data-active={icon === glyph ? 'true' : 'false'}
            aria-pressed={icon === glyph}
            onClick={() => {
              onPatch({ icon: glyph });
              onClose();
            }}
          >
            {glyph}
          </button>
        ))}
      </div>
    </div>,
    document.body,
  );
};
