import type { NexParticle } from './nexActs';

const GLYPHS: Readonly<Record<NexParticle, { rows: readonly string[]; color: string }>> = {
  heart: { rows: ['.#.#.', '#####', '#####', '.###.', '..#..'], color: '#ff7da5' },
  spark: { rows: ['..#..', '..#..', '#####', '..#..', '..#..'], color: '#9befff' },
  sleep: { rows: ['####', '..#.', '.#..', '####'], color: '#7cc7ff' },
  bang: { rows: ['#', '#', '#', '.', '#'], color: '#ff8a45' },
  question: { rows: ['###', '..#', '.#.', '...', '.#.'], color: '#ffc27a' },
  code: { rows: ['..#', '.#.', '#..', '.#.', '..#'], color: '#6fe3ff' },
};
const PIXEL = 5;
const MAX_ALIVE = 8;

interface Mote {
  kind: NexParticle;
  x: number;
  y: number;
  vx: number;
  vy: number;
  age: number;
  life: number;
}

/** A few pixel signs that float around the helmet. */
export class NexParticles {
  private readonly motes: Mote[] = [];
  private readonly baked = new Map<NexParticle, HTMLCanvasElement | null>();
  private wait = 0;

  constructor(private readonly random: () => number) {}

  get alive(): number {
    return this.motes.length;
  }

  step(kind: NexParticle | null, everySec: number, dt: number): void {
    for (let i = this.motes.length - 1; i >= 0; i -= 1) {
      const mote = this.motes[i];
      mote.age += dt;
      mote.x += (mote.vx + Math.sin(mote.age * 3) * 5) * dt;
      mote.y += mote.vy * dt;
      if (mote.age >= mote.life) this.motes.splice(i, 1);
    }
    this.wait -= dt;
    if (!kind || this.wait > 0 || this.motes.length >= MAX_ALIVE) return;
    this.wait = everySec;
    const side = this.random() < 0.5 ? -1 : 1;
    this.motes.push({
      kind,
      x: side * (128 + this.random() * 30) - 12,
      y: -118 - this.random() * 44,
      vx: side * 6,
      vy: -20 - this.random() * 8,
      age: 0,
      life: 1.7,
    });
  }

  draw(ctx: CanvasRenderingContext2D): void {
    for (const mote of this.motes) {
      const image = this.glyph(mote.kind);
      if (!image) continue;
      const t = mote.age / mote.life;
      ctx.globalAlpha = Math.min(1, t * 6, (1 - t) * 3);
      ctx.drawImage(image, mote.x, mote.y);
    }
    ctx.globalAlpha = 1;
  }

  clear(): void {
    this.motes.length = 0;
  }

  private glyph(kind: NexParticle): HTMLCanvasElement | null {
    const known = this.baked.get(kind);
    if (known !== undefined) return known;
    const { rows, color } = GLYPHS[kind];
    const canvas = document.createElement('canvas');
    canvas.width = rows[0].length * PIXEL + 8;
    canvas.height = rows.length * PIXEL + 8;
    const ctx = canvas.getContext('2d');
    if (ctx) {
      ctx.fillStyle = color;
      ctx.shadowColor = color;
      ctx.shadowBlur = 4;
      rows.forEach((row, y) =>
        [...row].forEach((cell, x) => {
          if (cell === '#') ctx.fillRect(4 + x * PIXEL, 4 + y * PIXEL, PIXEL - 0.3, PIXEL - 0.3);
        }),
      );
    }
    const result = ctx ? canvas : null;
    this.baked.set(kind, result);
    return result;
  }
}
