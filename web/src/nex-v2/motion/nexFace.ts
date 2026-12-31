/** Faces Nex can show. They live only in the LED panel behind the visor. */
export const NEX_FACES = [
  'open',
  'happy',
  'focus',
  'reading',
  'curious',
  'surprised',
  'sleepy',
  'asleep',
  'love',
  'dizzy',
  'proud',
  'worried',
  'error',
  'question',
  'wink',
  'code',
] as const;

export type NexFace = (typeof NEX_FACES)[number];
export type NexFaceTone = 'calm' | 'attention' | 'critical';

/** LED cells around the center of an eye; `0,0` is the center. */
export type LedCell = readonly [number, number];
type Shape = (dx: number, dy: number) => boolean;

const HALF_W = 11;
const HALF_H = 11;
const CELL_PX = 4;
const PAD_PX = 12;

const ICONS = {
  heart: ['.##.##.', '#######', '#######', '#######', '.#####.', '..###..', '...#...'],
  cross: ['##...##', '###.###', '.#####.', '..###..', '.#####.', '###.###', '##...##'],
  question: ['.#####.', '##...##', '....##.', '...##..', '...##..', '.......', '...##..'],
  star: ['...#...', '...#...', '.#####.', '#######', '.#####.', '.##.##.', '.#...#.'],
  less: ['....##', '...##.', '..##..', '.##...', '..##..', '...##.', '....##'],
  greater: ['##....', '.##...', '..##..', '...##.', '..##..', '.##...', '##....'],
} as const;

const icon =
  (name: keyof typeof ICONS, scale: number): Shape =>
  (dx, dy) => {
    const rows = ICONS[name];
    const row = rows[Math.floor(dy / scale + rows.length / 2)];
    return row?.[Math.floor(dx / scale + rows[0].length / 2)] === '#';
  };
const oval =
  (a: number, b: number): Shape =>
  (dx, dy) =>
    Math.abs(dx / a) ** 2.6 + Math.abs(dy / b) ** 2.6 < 1;
const arch: Shape = (dx, dy) => {
  const r = Math.hypot(dx, (dy - 3) / 1.12);
  return dy < 3.5 && r > 4.7 && r < 7.1;
};
const closed: Shape = (dx, dy) =>
  Math.abs(dx) < 6 && Math.abs(dy - (1 - (dx / 6) ** 2) * 2.4) < 1.1;
const ring: Shape = (dx, dy) => {
  const r = Math.hypot(dx, dy);
  return (r < 8 && r > 5.2) || r < 2;
};
const spiral: Shape = (dx, dy) => {
  const r = Math.hypot(dx, dy);
  const turn = (Math.atan2(dy, dx) / (Math.PI * 2)) * 4;
  return r < 8 && (((r - turn) % 4) + 4) % 4 < 1.9;
};
const none: Shape = () => false;

/** Left eye, middle of the visor and right eye of each face. */
const SHAPES: Readonly<Record<NexFace, readonly [Shape, Shape, Shape]>> = {
  open: [oval(4.6, 7), none, oval(4.6, 7)],
  happy: [arch, none, arch],
  focus: [
    (dx, dy) => oval(5.4, 6)(dx, dy) && dy > -2.5,
    none,
    (dx, dy) => oval(5.4, 6)(dx, dy) && dy > -2.5,
  ],
  reading: [oval(4.2, 4.6), none, oval(4.2, 4.6)],
  curious: [oval(3.8, 5.2), none, oval(5.6, 8.2)],
  surprised: [ring, none, ring],
  sleepy: [
    (dx, dy) => oval(5, 6)(dx, dy) && dy > 1,
    none,
    (dx, dy) => oval(5, 6)(dx, dy) && dy > 1,
  ],
  asleep: [closed, none, closed],
  love: [icon('heart', 1.9), none, icon('heart', 1.9)],
  dizzy: [spiral, none, spiral],
  proud: [icon('star', 2), none, icon('star', 2)],
  worried: [
    (dx, dy) => oval(4.4, 6)(dx, dy - 1) && dy > -2.4 - dx * 0.7,
    none,
    (dx, dy) => oval(4.4, 6)(dx, dy - 1) && dy > -2.4 + dx * 0.7,
  ],
  error: [icon('cross', 1.8), none, icon('cross', 1.8)],
  question: [icon('question', 2), none, icon('question', 2)],
  wink: [oval(4.6, 7), none, (dx, dy) => Math.abs(dy - 1) < 1.1 && Math.abs(dx) < 6],
  code: [
    icon('less', 2),
    (dx, dy) => Math.abs(dx + dy * 0.42) < 1.4 && Math.abs(dy) < 8,
    icon('greater', 2),
  ],
};

/** Faces drawn as closed lines or signs do not blink. */
const STEADY: ReadonlySet<NexFace> = new Set([
  'asleep',
  'code',
  'question',
  'error',
  'dizzy',
  'love',
  'proud',
]);
export const faceBlinks = (face: NexFace): boolean => !STEADY.has(face);

export function faceCells(face: NexFace, slot: 0 | 1 | 2): LedCell[] {
  const shape = SHAPES[face][slot];
  const cells: LedCell[] = [];
  for (let row = -HALF_H; row < HALF_H; row += 1)
    for (let col = -HALF_W; col < HALF_W; col += 1)
      if (shape(col + 0.5, row + 0.5)) cells.push([col, row]);
  return cells;
}

const TONES: Readonly<Record<NexFaceTone, readonly [string, string]>> = {
  calm: ['#c4fbff', '#1688ff'],
  attention: ['#ffe2b0', '#ff8a45'],
  critical: ['#ffd3dc', '#ff496c'],
};

export interface BakedEye {
  image: HTMLCanvasElement;
  /** Size and offset in LED cells. */
  size: number;
  offset: number;
}

/** Draws each eye once, glow included; frames only copy the picture. */
export class NexFacePainter {
  private readonly baked = new Map<string, BakedEye | null>();

  eye(face: NexFace, slot: 0 | 1 | 2, tone: NexFaceTone): BakedEye | null {
    const key = `${face}:${slot}:${tone}`;
    const known = this.baked.get(key);
    if (known !== undefined) return known;
    const eye = this.bake(face, slot, tone);
    this.baked.set(key, eye);
    return eye;
  }

  clear(): void {
    for (const eye of this.baked.values()) if (eye) eye.image.width = eye.image.height = 0;
    this.baked.clear();
  }

  private bake(face: NexFace, slot: 0 | 1 | 2, tone: NexFaceTone): BakedEye | null {
    const cells = faceCells(face, slot);
    if (cells.length === 0) return null;
    const image = document.createElement('canvas');
    image.width = image.height = HALF_W * 2 * CELL_PX + PAD_PX * 2;
    const ctx = image.getContext('2d');
    if (!ctx) return null;
    const [light, halo] = TONES[tone];
    ctx.fillStyle = light;
    ctx.shadowColor = halo;
    ctx.shadowBlur = 7;
    for (const [col, row] of cells)
      ctx.fillRect(
        (col + HALF_W) * CELL_PX + PAD_PX + 0.2,
        (row + HALF_H) * CELL_PX + PAD_PX + 0.2,
        CELL_PX - 0.4,
        CELL_PX - 0.4,
      );
    return {
      image,
      size: image.width / CELL_PX,
      offset: -HALF_W - PAD_PX / CELL_PX,
    };
  }
}
