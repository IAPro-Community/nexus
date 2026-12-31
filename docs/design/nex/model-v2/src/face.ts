export type Face = 'happy' | 'open' | 'focus' | 'surprised' | 'sleepy' | 'love' | 'code' | 'worried' | 'error' | 'wink' | 'dizzy' | 'question';
const COLS = 48, ROWS = 28, CELL = 8;
const ICON: Record<string, string[]> = {
  heart: ['.##.##.', '#######', '#######', '#######', '.#####.', '..###..', '...#...'],
  cross: ['##...##', '###.###', '.#####.', '..###..', '.#####.', '###.###', '##...##'],
  quest: ['.#####.', '##...##', '....##.', '...##..', '...##..', '.......', '...##..'],
  lt: ['....##', '...##.', '..##..', '.##...', '..##..', '...##.', '....##'], gt: ['##....', '.##...', '..##..', '...##.', '..##..', '.##...', '##....'],
};
export function drawFace(kind: Face, color = '#c4fbff', halo = '#1688ff', target?: HTMLCanvasElement) {
  const c = target ?? document.createElement('canvas'); c.width = COLS * CELL; c.height = ROWS * CELL;
  const x = c.getContext('2d')!; x.fillStyle = color; x.shadowColor = halo; x.shadowBlur = 13;
  const cells: [number, number][] = [];
  const fill = (test: (dx: number, dy: number) => boolean, cx: number, cy = 14) => { for (let j = 0; j < ROWS; j++) for (let i = 0; i < COLS; i++) if (test(i + .5 - cx, j + .5 - cy)) cells.push([i, j]); };
  const icon = (n: string, cx: number, cy = 14, k = 1.45) => { const g = ICON[n], h = g.length, w = g[0].length; fill((dx, dy) => g[Math.floor(dy / k + h / 2)]?.[Math.floor(dx / k + w / 2)] === '#', cx, cy); };
  const oval = (a: number, b: number) => (dx: number, dy: number) => Math.abs(dx / a) ** 2.6 + Math.abs(dy / b) ** 2.6 < 1;
  const arch = (dx: number, dy: number) => { const r = Math.hypot(dx, dy / 1.12); return dy < .5 && r > 4.7 && r < 7.1; };
  const L = 11.5, R = 36.5;
  switch (kind) {
    case 'happy': fill(arch, L, 17); fill(arch, R, 17); break;
    case 'open': fill(oval(4.6, 7), L); fill(oval(4.6, 7), R); break;
    case 'surprised': for (const e of [L, R]) fill((dx, dy) => { const r = Math.hypot(dx, dy); return r < 8 && r > 5.2 || r < 2; }, e); break;
    case 'focus': fill((dx, dy) => oval(5.4, 6)(dx, dy) && dy > -2.5, L); fill((dx, dy) => oval(5.4, 6)(dx, dy) && dy > -2.5, R); break;
    case 'sleepy': fill((dx, dy) => Math.abs(dx) < 6 && Math.abs(dy - (1 - (dx / 6) ** 2) * 2.4) < 1.1, L, 14); fill((dx, dy) => Math.abs(dx) < 6 && Math.abs(dy - (1 - (dx / 6) ** 2) * 2.4) < 1.1, R, 14); break;
    case 'love': icon('heart', L, 14, 1.9); icon('heart', R, 14, 1.9); break;
    case 'error': icon('cross', L, 14, 1.8); icon('cross', R, 14, 1.8); break;
    case 'question': icon('quest', L, 14, 2); icon('quest', R, 14, 2); break;
    case 'code': icon('lt', 11, 14, 2); icon('gt', 37, 14, 2); fill((dx, dy) => Math.abs(dx + dy * .42) < 1.4 && Math.abs(dy) < 8, 24); break;
    case 'worried': fill((dx, dy) => oval(4.4, 6)(dx, dy) && dy > -3.4 - dx * .7, L, 15); fill((dx, dy) => oval(4.4, 6)(dx, dy) && dy > -3.4 + dx * .7, R, 15); break;
    case 'wink': fill(oval(4.6, 7), L); fill((dx, dy) => Math.abs(dy) < 1.1 && Math.abs(dx) < 6, R, 15); break;
    case 'dizzy': for (const e of [L, R]) fill((dx, dy) => { const r = Math.hypot(dx, dy), a = Math.atan2(dy, dx); const q = ((r - (a / (Math.PI * 2)) * 4) % 4 + 4) % 4; return r < 8 && q < 1.9; }, e); break;
  }
  for (const [i, j] of cells) x.fillRect(i * CELL + .4, j * CELL + .4, CELL - .8, CELL - .8);
  return c;
}
