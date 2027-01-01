import React from 'react';
import { createPortal } from 'react-dom';
import styles from './VoiceCaptureButton.module.scss';

/** Room the notice needs above the button before it opens below instead. */
const HEADROOM = 96;

/**
 * The reason a dictation failed, drawn over the page: a toolbar that clips its
 * content, or a button near an edge, would otherwise hide it.
 */
export const VoiceNotice: React.FC<{ anchor: HTMLElement; text: string }> = ({ anchor, text }) => {
  const box = anchor.getBoundingClientRect();
  const below = box.top < HEADROOM;
  const fromLeft = box.right < window.innerWidth / 2;
  return createPortal(
    <span
      className={styles.failure}
      data-side={below ? 'below' : 'above'}
      aria-hidden="true"
      style={{
        top: below ? box.bottom : undefined,
        bottom: below ? undefined : window.innerHeight - box.top,
        left: fromLeft ? Math.max(0, box.left) : undefined,
        right: fromLeft ? undefined : Math.max(0, window.innerWidth - box.right),
      }}
    >
      {text}
    </span>,
    document.body,
  );
};
