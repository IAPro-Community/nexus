import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { NEX_ACTIVITIES, NEX_ACTS } from './nexActs';
import { faceBlinks, faceCells, NEX_FACES } from './nexFace';
import { addPose, NexSprings, POSE_KEYS, REST_POSE } from './nexPose';
import { isNexAtlas, NexSprites, stickyIndex, type NexAtlas } from './nexSprites';

const atlas = JSON.parse(
  readFileSync(new URL('../../../public/nex/v2/nex-atlas.json', import.meta.url), 'utf8'),
) as NexAtlas;
const PICTURE = { width: 2048, height: 1659 };

describe('faces', () => {
  it('draws sixteen different faces inside the visor', () => {
    const drawings = NEX_FACES.map((face) =>
      JSON.stringify([faceCells(face, 0), faceCells(face, 1), faceCells(face, 2)]),
    );
    expect(NEX_FACES).toHaveLength(16);
    expect(new Set(drawings).size).toBe(16);
    for (const face of NEX_FACES) {
      expect(faceCells(face, 0).length).toBeGreaterThan(8);
      expect(faceCells(face, 2).length).toBeGreaterThan(8);
    }
  });

  it('blinks only with open eyes', () => {
    expect(faceBlinks('open')).toBe(true);
    expect(faceBlinks('asleep')).toBe(false);
    expect(faceBlinks('error')).toBe(false);
  });

  it('is used by every activity and gesture', () => {
    const used = [...Object.values(NEX_ACTS), ...Object.values(NEX_ACTIVITIES)].map((x) => x.face);
    for (const face of used) expect(NEX_FACES).toContain(face);
    expect(new Set(used).size).toBeGreaterThan(11);
  });
});

describe('movement', () => {
  it('keeps every pose finite and close to the body', () => {
    const gaze = { yaw: 0.5, pitch: 0.2 };
    const motions = [
      ...Object.values(NEX_ACTS).map((act) => (p: number) => act.pose(p, p * act.sec)),
      ...Object.values(NEX_ACTIVITIES).map((now) => (p: number) => now.pose(p * 30, gaze)),
    ];
    for (const motion of motions)
      for (let i = 0; i <= 40; i += 1) {
        const pose = addPose(motion(i / 40));
        for (const key of POSE_KEYS) expect(Number.isFinite(pose[key])).toBe(true);
        expect(Math.abs(pose.x)).toBeLessThan(40);
        expect(Math.abs(pose.y)).toBeLessThan(60);
        expect(Math.abs(pose.yaw)).toBeLessThan(1);
        expect(Math.abs(pose.pitch)).toBeLessThan(0.6);
      }
  });

  it('settles on the target at any frame rate', () => {
    for (const fps of [8, 20, 60]) {
      const springs = new NexSprings();
      const target = { ...REST_POSE, yaw: 0.5, finL: 0.4, y: -12 };
      for (let i = 0; i < fps * 4; i += 1) springs.step(target, 1 / fps);
      for (const key of POSE_KEYS) expect(springs.pose[key]).toBeCloseTo(target[key], 2);
    }
  });

  it('survives a long pause without exploding', () => {
    const springs = new NexSprings();
    springs.push('roll', 6);
    for (let i = 0; i < 50; i += 1) springs.step({ ...REST_POSE }, 30);
    for (const key of POSE_KEYS) expect(springs.pose[key]).toBeCloseTo(REST_POSE[key], 2);
  });

  it('does not unwind the modules after a full lap', () => {
    const springs = new NexSprings();
    springs.settle({ ...REST_POSE, orbit: Math.PI * 2 });
    springs.step({ ...REST_POSE }, 1 / 60);
    expect(Math.abs(springs.pose.orbit)).toBeLessThan(0.01);
  });
});

describe('the approved atlas', () => {
  it('has one body, a head with two eyes and two fins, and four modules', () => {
    expect(isNexAtlas(atlas)).toBe(true);
    expect(atlas.module.places).toHaveLength(4);
    for (const pose of atlas.head.poses) {
      expect(pose.eyes).toHaveLength(3);
      expect(pose.fins).toHaveLength(2);
    }
  });

  it('names only frames that exist inside the picture', () => {
    const used = [
      ...atlas.head.poses.map((p) => p.f),
      ...atlas.fin.poses.map((p) => p.f),
      ...atlas.body.poses.map((p) => p.f),
      ...atlas.module.poses,
      atlas.ring.f,
    ];
    for (const index of used) expect(atlas.frames[index]).toBeDefined();
    for (const [x, y, w, h] of atlas.frames) {
      expect(x + w).toBeLessThanOrEqual(PICTURE.width);
      expect(y + h).toBeLessThanOrEqual(PICTURE.height);
      expect(Math.min(x, y, w, h)).toBeGreaterThanOrEqual(0);
    }
  });

  it('refuses another character', () => {
    expect(isNexAtlas({ ...atlas, id: 'NEX-ID-v1' })).toBe(false);
    expect(
      isNexAtlas({ ...atlas, module: { ...atlas.module, places: atlas.module.places.slice(1) } }),
    ).toBe(false);
    expect(isNexAtlas(null)).toBe(false);
  });

  it('changes the head picture only when clearly past the current one', () => {
    expect(stickyIndex(2.55, 2, 6)).toBe(2);
    expect(stickyIndex(2.7, 2, 6)).toBe(3);
    expect(stickyIndex(-3, 0, 6)).toBe(0);
    expect(stickyIndex(9, 5, 6)).toBe(6);
  });

  it('draws a frame at its own size and ignores a missing one', () => {
    const drawn: unknown[][] = [];
    const ctx = { drawImage: (...args: unknown[]) => drawn.push(args) };
    const sprites = new NexSprites(atlas, {} as CanvasImageSource);
    sprites.draw(ctx as unknown as CanvasRenderingContext2D, 0);
    sprites.draw(ctx as unknown as CanvasRenderingContext2D, 9999);
    expect(drawn).toHaveLength(1);
    expect(drawn[0].slice(1)).toEqual([
      ...atlas.frames[0].slice(0, 4),
      ...atlas.frames[0].slice(4),
      ...atlas.frames[0].slice(2, 4),
    ]);
  });
});
