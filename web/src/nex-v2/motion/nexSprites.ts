type Frame = readonly [x: number, y: number, w: number, h: number, ox: number, oy: number];
type Point = readonly [number, number];
type Matrix = readonly [number, number, number, number, number, number];
/** Position of a fin base, its angle and its length on screen. */
type FinLine = readonly [x: number, y: number, angle: number, length: number];

export interface NexAtlas {
  id: string;
  size: number;
  frames: readonly Frame[];
  head: {
    at: Point;
    yaw: number;
    pitch: number;
    cols: number;
    rows: number;
    poses: readonly {
      f: number;
      eyes: readonly [Matrix, Matrix, Matrix];
      fins: readonly [FinLine, FinLine];
    }[];
  };
  fin: { yaw: number; poses: readonly { f: number; a: number; l: number }[] };
  body: { at: Point; yaw: number; poses: readonly { f: number; core: Point }[] };
  module: {
    yaw: number;
    pitch: number;
    cols: number;
    poses: readonly number[];
    places: readonly { x: number; y: number; k: number }[];
  };
  ring: { at: Point; f: number };
}

const ATLAS_ROOT = '/nex/v2/';
export const NEX_ATLAS_ID = 'NEX-ID-v2';

/** Nearest cell of a grid; leaves the current one only when clearly past it. */
export function stickyIndex(value: number, current: number, max: number): number {
  const nearest = Math.max(0, Math.min(max, Math.round(value)));
  return Math.abs(value - current) <= 0.62 && current <= max ? current : nearest;
}

export function isNexAtlas(value: unknown): value is NexAtlas {
  if (!value || typeof value !== 'object') return false;
  const atlas = value as Partial<NexAtlas>;
  return (
    atlas.id === NEX_ATLAS_ID &&
    Array.isArray(atlas.frames) &&
    atlas.head?.poses?.length === (atlas.head?.cols ?? 0) * (atlas.head?.rows ?? 0) &&
    atlas.module?.places?.length === 4 &&
    Boolean(atlas.fin?.poses?.length && atlas.body?.poses?.length && atlas.ring)
  );
}

/** The approved pictures, shrunk once to the size on screen. */
export class NexSprites {
  private readonly shrunk = new Map<number, HTMLCanvasElement | null>();
  private ratio = 1;

  constructor(
    readonly atlas: NexAtlas,
    private readonly image: CanvasImageSource,
  ) {}

  static async load(): Promise<NexSprites> {
    const response = await fetch(`${ATLAS_ROOT}nex-atlas.json`);
    if (!response.ok) throw new Error(`NEX atlas HTTP ${response.status}`);
    const atlas: unknown = await response.json();
    if (!isNexAtlas(atlas)) throw new Error('NEX atlas contract mismatch');
    const image = new Image();
    image.decoding = 'async';
    image.src = `${ATLAS_ROOT}nex-atlas.webp`;
    await image.decode();
    return new NexSprites(atlas, image);
  }

  setRatio(ratio: number): void {
    const next = Math.min(1, Math.max(0.1, ratio));
    if (Math.abs(next - this.ratio) < 0.005) return;
    this.release();
    this.ratio = next;
  }

  /** Paints a frame around the current origin. */
  draw(ctx: CanvasRenderingContext2D, index: number): void {
    const frame = this.atlas.frames[index];
    if (!frame) return;
    const [x, y, w, h, ox, oy] = frame;
    const small = this.shrink(index, frame);
    if (small) ctx.drawImage(small, ox, oy, w, h);
    else ctx.drawImage(this.image, x, y, w, h, ox, oy, w, h);
  }

  release(): void {
    for (const canvas of this.shrunk.values()) if (canvas) canvas.width = canvas.height = 0;
    this.shrunk.clear();
  }

  private shrink(index: number, [x, y, w, h]: Frame): HTMLCanvasElement | null {
    if (this.ratio >= 1) return null;
    const known = this.shrunk.get(index);
    if (known !== undefined) return known;
    const canvas = document.createElement('canvas');
    canvas.width = Math.max(1, Math.round(w * this.ratio));
    canvas.height = Math.max(1, Math.round(h * this.ratio));
    const ctx = canvas.getContext('2d');
    if (ctx) {
      ctx.imageSmoothingQuality = 'high';
      ctx.drawImage(this.image, x, y, w, h, 0, 0, canvas.width, canvas.height);
    }
    const result = ctx ? canvas : null;
    this.shrunk.set(index, result);
    return result;
  }
}
