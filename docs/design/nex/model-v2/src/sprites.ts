import * as THREE from 'three';
import { drawFace, type Face } from './face';
import { LED, ledPoint } from './nexModel';
import { mount } from './scene';

// Renders every pose the app needs into one atlas. Yaw is only rendered to one
// side: the light is even, so the app mirrors the picture for the other side.
const SIZE = 392; // artboard of the sprites, in pixels
const SS = 2; // supersampling
const HEAD_YAW = Array.from({ length: 9 }, (_, i) => i * 0.075);
const HEAD_PITCH = [-0.3, -0.15, 0, 0.15, 0.3];
const FIN_YAW = Array.from({ length: 17 }, (_, i) => (i - 8) * 0.075);
const BODY_YAW = [0, 0.09, 0.18, 0.27];
const MODULE_YAW = [0, 0.2, 0.4, 0.6];
const MODULE_PITCH = [-0.3, 0, 0.3];
const EYE_COLS = [11.5, 24, 36.5];
const EYE_ROW = 14;
const HEAD_SCALE = 1.05;

const { renderer, scene, cam, model, render } = mount(document.querySelector('canvas')!, SIZE * SS, 1);
renderer.setClearColor(0, 0);
const round = (v: number, k = 100) => Math.round(v * k) / k;
const project = (v: THREE.Vector3): [number, number] => {
  const p = v.clone().project(cam);
  return [((p.x + 1) / 2) * SIZE, ((1 - p.y) / 2) * SIZE];
};
const only = (...keep: THREE.Object3D[]) => {
  for (const o of [model.head, model.body, model.ring, ...model.modules]) o.visible = keep.includes(o);
};
interface Shot { canvas: HTMLCanvasElement; x: number; y: number; w: number; h: number }
const shots: Shot[] = [];

/** Renders the scene and keeps only the painted rectangle. */
function shoot(pivot: [number, number]) {
  render();
  const full = document.createElement('canvas');
  full.width = full.height = SIZE;
  const x = full.getContext('2d', { willReadFrequently: true })!;
  x.imageSmoothingQuality = 'high';
  x.drawImage(renderer.domElement, 0, 0, SIZE, SIZE);
  const d = x.getImageData(0, 0, SIZE, SIZE).data;
  let x0 = SIZE, y0 = SIZE, x1 = 0, y1 = 0;
  for (let j = 0; j < SIZE; j++) for (let i = 0; i < SIZE; i++) if (d[(j * SIZE + i) * 4 + 3] > 3) {
    if (i < x0) x0 = i; if (i > x1) x1 = i; if (j < y0) y0 = j; if (j > y1) y1 = j;
  }
  const w = x1 - x0 + 1, h = y1 - y0 + 1;
  const canvas = document.createElement('canvas');
  canvas.width = w; canvas.height = h;
  canvas.getContext('2d')!.drawImage(full, -x0, -y0);
  shots.push({ canvas, x: round(x0 - pivot[0]), y: round(y0 - pivot[1]), w, h });
  return shots.length - 1;
}

function run() {
  model.setSmall(true);
  model.head.scale.setScalar(HEAD_SCALE);
  const pose = (yaw: number, pitch: number) => { model.head.rotation.set(pitch, yaw, 0); scene.updateMatrixWorld(true); };
  const at = (o: THREE.Object3D, v = new THREE.Vector3()) => project(o.localToWorld(v.clone()));
  pose(0, 0);
  const neck = project(new THREE.Vector3(0, -0.75, 0));
  const finLine = (i: number) => {
    const [x, y] = at(model.fins[i]);
    const [tx, ty] = at(model.fins[i], new THREE.Vector3(0, 3, 0));
    return [round(x), round(y), round(Math.atan2(tx - x, y - ty), 1e4), round(Math.hypot(tx - x, ty - y))];
  };

  // Helmet without face and without blades.
  only(model.head); model.face.visible = false;
  for (const b of model.blades) b.visible = false;
  const head = HEAD_PITCH.flatMap((pitch) => HEAD_YAW.map((yaw) => {
    pose(yaw, pitch);
    const eyes = EYE_COLS.map((c) => {
      const o = at(model.head, ledPoint(c, EYE_ROW));
      const u = at(model.head, ledPoint(c + 1, EYE_ROW)), v = at(model.head, ledPoint(c, EYE_ROW + 1));
      const u0 = at(model.head, ledPoint(c - 1, EYE_ROW)), v0 = at(model.head, ledPoint(c, EYE_ROW - 1));
      return [(u[0] - u0[0]) / 2, (u[1] - u0[1]) / 2, (v[0] - v0[0]) / 2, (v[1] - v0[1]) / 2, o[0] - neck[0], o[1] - neck[1]].map((n) => round(n, 1000));
    });
    const fins = [0, 1].map((i) => { const f = finLine(i); return [round(f[0] - neck[0]), round(f[1] - neck[1]), f[2], f[3]]; });
    return { f: shoot(neck), eyes, fins };
  }));

  // One blade; the other is its mirror.
  const hidden = model.head.children.filter((o) => o !== model.fins[1] && o.visible);
  const base = model.fins[1].children.filter((o) => o !== model.blades[1]);
  for (const o of [...hidden, ...base]) o.visible = false;
  model.blades[1].visible = true;
  const fin = FIN_YAW.map((yaw) => { pose(yaw, 0); const [x, y, a, l] = finLine(1); return { f: shoot([x, y]), a, l }; });
  for (const o of [...hidden, ...base]) o.visible = true;

  only(model.body);
  const bodyAt = project(model.body.position);
  const coreAt = (yaw: number) => { model.body.rotation.y = yaw; scene.updateMatrixWorld(true); const [x, y] = at(model.core, new THREE.Vector3(0, 0, 0.1)); return [round(x - bodyAt[0]), round(y - bodyAt[1])]; };
  const body = BODY_YAW.map((yaw) => { const core = coreAt(yaw); return { f: shoot(bodyAt), core }; });
  model.body.rotation.y = 0;

  // One module, at the center of the picture, for all four.
  const one = model.modules[1];
  const places = model.modules.map((m) => { const [x, y] = project(m.position); return { x: round(x), y: round(y), k: round(m.scale.x / one.scale.x, 1000) }; });
  only(one);
  const keep = one.position.clone(); one.position.set(0, 0, 0.4); scene.updateMatrixWorld(true);
  const moduleAt = project(one.position);
  const module = MODULE_PITCH.flatMap((pitch) => MODULE_YAW.map((yaw) => { one.userData.spin.rotation.set(pitch, yaw, 0); return shoot(moduleAt); }));
  one.position.copy(keep);

  const ringAt = project(model.ring.position);
  only(model.ring);
  const ring = shoot(ringAt);

  // Shelf packing, tallest first.
  const W = 2048, order = shots.map((_, i) => i).sort((a, b) => shots[b].h - shots[a].h);
  const spot: [number, number][] = []; let x = 1, y = 1, shelf = 0;
  for (const i of order) { const s = shots[i]; if (x + s.w + 2 > W) { x = 1; y += shelf + 2; shelf = 0; } spot[i] = [x, y]; x += s.w + 2; shelf = Math.max(shelf, s.h); }
  const atlas = document.createElement('canvas'); atlas.width = W; atlas.height = y + shelf + 1;
  const a = atlas.getContext('2d')!;
  shots.forEach((s, i) => a.drawImage(s.canvas, ...spot[i]));
  const frames = shots.map((s, i) => [spot[i][0], spot[i][1], s.w, s.h, s.x, s.y]);
  const data = {
    id: 'NEX-ID-v2', size: SIZE, led: LED, width: atlas.width, height: atlas.height, frames,
    head: { at: neck.map((n) => round(n)), yaw: HEAD_YAW[1], pitch: HEAD_PITCH[4] / 2, cols: HEAD_YAW.length, rows: HEAD_PITCH.length, poses: head },
    fin: { yaw: FIN_YAW[1] - FIN_YAW[0], poses: fin }, body: { at: bodyAt.map((n) => round(n)), yaw: BODY_YAW[1], poses: body },
    module: { yaw: MODULE_YAW[1], pitch: 0.3, cols: MODULE_YAW.length, poses: module, places }, ring: { at: ringAt.map((n) => round(n)), f: ring },
  };
  return { json: JSON.stringify(data), webp: atlas.toDataURL('image/webp', 0.9) };
}

/** Full picture with name and seams, for docs and the store. */
function hero(face: Face) {
  model.head.scale.setScalar(1); model.head.rotation.set(0, 0, 0); model.body.rotation.y = 0;
  for (const o of [model.head, model.body, model.ring, model.face, ...model.modules, ...model.blades]) o.visible = true;
  model.modules.forEach((m) => m.userData.spin.rotation.set(0.04, m.position.x < 0 ? 0.12 : -0.12, 0));
  model.setSmall(false); model.setFace(drawFace(face)); renderer.setSize(1024, 1024, false); render();
  return renderer.domElement.toDataURL('image/png');
}
Object.assign(window, { nexSprites: run, nexHero: hero });
