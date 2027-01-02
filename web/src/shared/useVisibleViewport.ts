import { useEffect, useState } from 'react';

export interface VisibleViewport {
  top: number;
  height: number;
  keyboardOpen: boolean;
}

/** Smaller changes are the browser's own bars sliding in and out. */
const KEYBOARD_MIN_HEIGHT = 140;

export function isKeyboardOpen(tallest: number, height: number, editing: boolean): boolean {
  return editing && tallest - height >= KEYBOARD_MIN_HEIGHT;
}

export function isEditing(): boolean {
  const element = document.activeElement;
  return (
    element instanceof HTMLElement &&
    (element.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(element.tagName))
  );
}

/**
 * The part of the page the on-screen keyboard leaves visible. Browsers do not
 * shrink the layout for the keyboard, so anything pinned to the bottom would
 * be covered by it.
 */
export function useVisibleViewport(enabled: boolean): VisibleViewport | null {
  const [visible, setVisible] = useState<VisibleViewport | null>(null);
  useEffect(() => {
    const viewport = window.visualViewport;
    if (!enabled || !viewport) {
      setVisible(null);
      return;
    }
    let width = viewport.width;
    let tallest = viewport.height;
    const update = () => {
      // Pinch zoom also shrinks the visual viewport; it is not a keyboard.
      if (viewport.scale > 1.01) return;
      if (Math.abs(viewport.width - width) > 1) {
        width = viewport.width;
        tallest = viewport.height;
      }
      tallest = Math.max(tallest, viewport.height);
      const next = {
        top: Math.round(viewport.offsetTop),
        height: Math.round(viewport.height),
        keyboardOpen: isKeyboardOpen(tallest, viewport.height, isEditing()),
      };
      setVisible((current) =>
        current &&
        current.top === next.top &&
        current.height === next.height &&
        current.keyboardOpen === next.keyboardOpen
          ? current
          : next,
      );
    };
    update();
    viewport.addEventListener('resize', update);
    viewport.addEventListener('scroll', update);
    document.addEventListener('focusin', update);
    document.addEventListener('focusout', update);
    return () => {
      viewport.removeEventListener('resize', update);
      viewport.removeEventListener('scroll', update);
      document.removeEventListener('focusin', update);
      document.removeEventListener('focusout', update);
    };
  }, [enabled]);
  return visible;
}
