import { clamp01, lerp, smoothstep } from './nexMath';

export interface NexModulePlace {
  x: number;
  y: number;
  scale: number;
  /** Behind the body when true. */
  behind: boolean;
}

const CENTER = { x: 198, y: 264 };
const RADIUS = { x: 138, y: 50 };
/** Even places on the lap, in the order left, right, lower left, lower right. */
const LAP_ANGLES = [Math.PI * 1.25, -Math.PI * 0.25, Math.PI * 0.75, Math.PI * 0.25];
const LAP = Math.PI * 2;

/** Where a module floats: at home when at rest, on an ellipse around the body otherwise. */
export function modulePlace(
  index: number,
  home: { x: number; y: number; k: number },
  orbit: number,
  spread: number,
  lift: number,
): NexModulePlace {
  const hx = (home.x - CENTER.x) / RADIUS.x;
  const hy = (home.y - CENTER.y) / RADIUS.y;
  const near = Math.abs(orbit - Math.round(orbit / LAP) * LAP);
  const away = smoothstep(near / 0.9);
  const homeAngle = Math.atan2(hy, hx);
  const lapAngle = LAP_ANGLES[index] ?? 0;
  const turn = Math.atan2(Math.sin(lapAngle - homeAngle), Math.cos(lapAngle - homeAngle));
  const angle = homeAngle + turn * away + orbit;
  const reach = lerp(Math.hypot(hx, hy), 1, away) * (1 + spread / RADIUS.x);
  const depth = Math.sin(angle);
  return {
    x: CENTER.x + Math.cos(angle) * reach * RADIUS.x,
    y: CENTER.y + depth * reach * RADIUS.y + lift,
    scale: lerp(home.k, 0.86, away) * (1 + 0.14 * depth * away),
    behind: depth < -0.2 && clamp01(away) > 0.05,
  };
}
