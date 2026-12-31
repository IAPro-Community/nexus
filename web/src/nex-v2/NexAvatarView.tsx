import React, { lazy, Suspense, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { GripHorizontal } from 'lucide-react';
import type { NexActId } from './motion/nexActs';
import type { NexIntent, NexOperationalMood } from './motion/nexBrain';
import type { NexClockMetrics } from './motion/nexMotionClock';
import { NexRigCanvas } from './motion/nexRigCanvas';
import { announceNexDrag } from './nexWindowDrag';
import { useNexPointer } from './useNexPointer';
import { useNexVisibility } from './useNexVisibility';
import { resolveMoodTranslationKey } from './nexV2HudHelpers';
import styles from './NexAvatarView.module.scss';

export interface NexV2LabMetricsSnapshot {
  firstPaintMs: number | null;
  rigReady: boolean;
  resizeCount: number;
  viewportWidth: number;
  viewportHeight: number;
  behavior: string;
  expression: string;
  mood: NexOperationalMood;
  clock: NexClockMetrics | null;
}

declare global {
  interface Window {
    __nexV2Metrics?: NexV2LabMetricsSnapshot;
  }
}

/** A gesture asked from outside; a new `tick` plays it again. */
export interface NexActRequest {
  act: NexActId;
  tick: number;
}

export interface NexAvatarViewProps {
  mood?: NexOperationalMood;
  motionEnabled?: boolean;
  thinkingActive?: boolean;
  listening?: boolean;
  strolling?: -1 | 0 | 1;
  request?: NexActRequest | null;
  presetSizePx?: number;
  labMode?: boolean;
  /** Tells whether activating opens or closes something. */
  expanded?: boolean;
  onActivate?: () => void;
  onMenu?: () => void;
}

const LazyNexAvatarLab = lazy(() => import('./NexAvatarLab'));
const reducedMotionQuery = '(prefers-reduced-motion: reduce)';

export const NexAvatarView: React.FC<NexAvatarViewProps> = ({
  mood = 'idle',
  motionEnabled = true,
  thinkingActive = false,
  listening = false,
  strolling = 0,
  request = null,
  presetSizePx = 160,
  labMode = false,
  expanded,
  onActivate,
  onMenu,
}) => {
  const { t } = useTranslation();
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const rootRef = useRef<HTMLDivElement | null>(null);
  const rigRef = useRef<NexRigCanvas | null>(null);
  const bootRef = useRef(performance.now());
  const metricsRef = useRef({ firstPaintMs: null as number | null, resizeCount: 0 });
  const visible = useNexVisibility(rootRef);
  const [ready, setReady] = useState<'loading' | 'ready' | 'failed'>('loading');
  const [intent, setIntent] = useState<Pick<NexIntent, 'activity' | 'act' | 'face'>>({
    activity: 'idle',
    act: null,
    face: 'open',
  });
  const [labMood, setLabMood] = useState<NexOperationalMood>('idle');
  const [labStill, setLabStill] = useState(false);
  const [reducedMotion, setReducedMotion] = useState(
    () =>
      typeof window !== 'undefined' && (window.matchMedia?.(reducedMotionQuery).matches ?? false),
  );

  const shownMood = labMode ? labMood : mood;
  const animated =
    motionEnabled && !labStill && !reducedMotion && visible && shownMood !== 'offline';
  const behavior = intent.act ?? intent.activity;
  const latest = useRef({ mood: shownMood, behavior, face: intent.face });
  latest.current = { mood: shownMood, behavior, face: intent.face };

  useEffect(() => {
    const media = window.matchMedia?.(reducedMotionQuery);
    if (!media) return;
    const onChange = () => setReducedMotion(media.matches);
    media.addEventListener('change', onChange);
    return () => media.removeEventListener('change', onChange);
  }, []);

  useEffect(() => {
    const canvas = canvasRef.current;
    const root = rootRef.current;
    if (!canvas || !root) return;
    const publish = (rigReady: boolean, clock: NexClockMetrics | null) => {
      const box = root.getBoundingClientRect();
      window.__nexV2Metrics = {
        ...metricsRef.current,
        rigReady,
        viewportWidth: Math.round(box.width),
        viewportHeight: Math.round(box.height),
        behavior: latest.current.behavior,
        expression: latest.current.face,
        mood: latest.current.mood,
        clock,
      };
    };
    const rig = new NexRigCanvas(canvas, {
      onReady: () => {
        metricsRef.current.firstPaintMs ??= Number(
          (performance.now() - bootRef.current).toFixed(2),
        );
        setReady('ready');
        publish(true, rig.getMetrics());
      },
      onError: () => {
        setReady('failed');
        publish(false, null);
      },
      onIntent: ({ activity, act, face }) => setIntent({ activity, act, face }),
      onMetrics: labMode ? (clock) => publish(true, clock) : undefined,
    });
    rigRef.current = rig;
    void rig.load();

    const onResize = () => {
      metricsRef.current.resizeCount += 1;
      rig.resize();
    };
    window.addEventListener('resize', onResize);
    const observer =
      typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(() => rig.resize());
    observer?.observe(root);
    return () => {
      window.removeEventListener('resize', onResize);
      observer?.disconnect();
      rig.destroy();
      rigRef.current = null;
    };
  }, [labMode]);

  useEffect(() => {
    rigRef.current?.setSituation(
      { mood: shownMood, thinking: thinkingActive, listening, strolling },
      animated,
    );
  }, [animated, listening, ready, shownMood, strolling, thinkingActive]);

  useEffect(() => {
    const rig = rigRef.current;
    if (rig && request) rig.brain.react(request.act, rig.now);
  }, [request]);

  const pointer = useNexPointer(rigRef, onActivate);

  return (
    <div
      ref={rootRef}
      className={labMode ? `${styles.root} ${styles.rootLab}` : styles.root}
      style={
        labMode
          ? undefined
          : ({ '--nx-nex-avatar-size': `${presetSizePx}px` } as React.CSSProperties)
      }
      data-lab-mode={labMode ? 'true' : 'false'}
      data-mood={shownMood}
      data-nex-behavior={behavior}
      data-nex-expression={intent.face}
      data-nex-motion={animated ? 'on' : 'off'}
      data-nex-ready={ready}
    >
      <div className={styles.stage}>
        <button
          type="button"
          className={styles.dragHandle}
          data-wails-draggable="true"
          onPointerDown={announceNexDrag}
          title={t('nexV2.dragTitle')}
          aria-label={t('nexV2.dragLabel')}
        >
          <GripHorizontal size={12} aria-hidden="true" />
        </button>
        <button
          type="button"
          className={styles.avatarButton}
          data-nex-launcher
          aria-label={`${t('nexV2.avatarLabel')} · ${t(resolveMoodTranslationKey(shownMood))}`}
          aria-expanded={expanded}
          {...pointer}
          onContextMenu={(event) => {
            if (!onMenu) return;
            event.preventDefault();
            onMenu();
          }}
        >
          <canvas ref={canvasRef} className={styles.canvas} hidden={ready === 'failed'} />
          {ready === 'failed' && (
            <img className={styles.fallback} src="/nexus-icon.png" alt={t('nexV2.atlasAlt')} />
          )}
        </button>
      </div>

      {labMode && (
        <Suspense fallback={null}>
          <LazyNexAvatarLab
            mood={labMood}
            act={intent.act}
            still={labStill || reducedMotion}
            onMood={setLabMood}
            onAct={(act) => {
              const rig = rigRef.current;
              if (!rig) return;
              setLabMood((current) => (current === 'offline' ? 'idle' : current));
              rig.brain.react(act, rig.now);
            }}
            onToggleStill={() => setLabStill((current) => !current)}
          />
        </Suspense>
      )}
    </div>
  );
};
