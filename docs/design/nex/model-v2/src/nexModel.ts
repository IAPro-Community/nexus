import * as THREE from 'three';
import { RoundedBoxGeometry } from 'three/examples/jsm/geometries/RoundedBoxGeometry.js';

// One unit is 100 px of the approved drawing, origin at its center.
export interface NexModel {
  root: THREE.Group;
  head: THREE.Group;
  body: THREE.Group;
  fins: [THREE.Group, THREE.Group];
  /** Moving part of each fin; its base belongs to the helmet. */
  blades: [THREE.Group, THREE.Group];
  face: THREE.Mesh;
  shoulders: [THREE.Group, THREE.Group];
  modules: THREE.Group[];
  ring: THREE.Group;
  core: THREE.Group;
  setFace(source: HTMLCanvasElement): void;
  setAccent(color: THREE.ColorRepresentation): void;
  /** Small sizes drop the seams and the name, which would only be noise. */
  setSmall(small: boolean): void;
  dispose(): void;
}

const CYAN = 0x35d6ff;

const spow = (v: number, e: number) => Math.sign(v) * Math.abs(v) ** e;

/** Superellipsoid: between a ball and a rounded box, like the approved helmet. */
function superEllipsoid(a: number, b: number, c: number, ew: number, ns: number, seg = 72) {
  const g = new THREE.SphereGeometry(1, seg, Math.round(seg * 0.7));
  const p = g.attributes.position;
  for (let i = 0; i < p.count; i++) {
    const x = p.getX(i), y = p.getY(i), z = p.getZ(i);
    const r = Math.hypot(x, z) || 1e-6;
    const cu = x / r, su = z / r;
    const k = r ** ns;
    p.setXYZ(i, a * k * spow(cu, ew), b * spow(y, ns), c * k * spow(su, ew));
  }
  g.computeVertexNormals();
  // The sphere seam duplicates vertices; average them so no line shows.
  const n = g.attributes.normal;
  const w = seg + 1;
  for (let row = 0; row * w + seg < p.count; row++) {
    const i = row * w, j = i + seg;
    const v = new THREE.Vector3(n.getX(i) + n.getX(j), n.getY(i) + n.getY(j), n.getZ(i) + n.getZ(j)).normalize();
    n.setXYZ(i, v.x, v.y, v.z); n.setXYZ(j, v.x, v.y, v.z);
  }
  return g;
}

export const HEAD = { a: 4.15, b: 3.02, c: 3.5, ew: 0.82, ns: 0.8 };
/** Center and half size of the glass on the helmet. */
const VY = -0.55, VA = 3.12, VB = 1.86;
/** Cells of the LED panel behind the glass. */
export const LED = { cols: 48, rows: 28 };
/** Point of the helmet under one LED cell, in head space. */
export function ledPoint(col: number, row: number) {
  const x = (col / LED.cols - 0.5) * 2 * VA * 0.93;
  const y = VY + (0.5 - row / LED.rows) * 2 * VB * 0.9;
  return new THREE.Vector3(x, y, headZ(x, y) + 0.16);
}

/** Front surface of the helmet at x, y. */
export function headZ(x: number, y: number, inflate = 0) {
  const a = HEAD.a + inflate, b = HEAD.b + inflate, c = HEAD.c + inflate;
  const ky = Math.max(0, 1 - Math.abs(y / b) ** (2 / HEAD.ns)) ** (HEAD.ns / 2);
  if (ky <= 0) return 0;
  const kx = Math.max(0, 1 - Math.abs(x / (a * ky)) ** (2 / HEAD.ew));
  return c * ky * kx ** (HEAD.ew / 2);
}

function glowTexture() {
  const c = document.createElement('canvas');
  c.width = c.height = 128;
  const x = c.getContext('2d')!;
  const g = x.createRadialGradient(64, 64, 0, 64, 64, 64);
  g.addColorStop(0, 'rgba(255,255,255,1)');
  g.addColorStop(0.22, 'rgba(255,255,255,.55)');
  g.addColorStop(0.55, 'rgba(255,255,255,.13)');
  g.addColorStop(1, 'rgba(255,255,255,0)');
  x.fillStyle = g;
  x.fillRect(0, 0, 128, 128);
  return new THREE.CanvasTexture(c);
}

/** Lamp disc: hot center falling to deep blue, so small lights read as lit. */
function lampTexture() {
  const c = document.createElement('canvas');
  c.width = c.height = 128;
  const x = c.getContext('2d')!;
  const g = x.createRadialGradient(64, 64, 2, 64, 64, 64);
  g.addColorStop(0, '#ffffff');
  g.addColorStop(0.18, '#d8fbff');
  g.addColorStop(0.42, '#3fd9ff');
  g.addColorStop(0.72, '#0f7dff');
  g.addColorStop(1, '#0a2fb4');
  x.fillStyle = g;
  x.fillRect(0, 0, 128, 128);
  const t = new THREE.CanvasTexture(c);
  t.colorSpace = THREE.SRGBColorSpace;
  return t;
}

export function buildNexModel(): NexModel {
  const root = new THREE.Group();
  const white = new THREE.MeshPhysicalMaterial({
    color: 0xf3f6fd, roughness: 0.32, metalness: 0.02, clearcoat: 1, clearcoatRoughness: 0.12,
  });
  const dark = new THREE.MeshPhysicalMaterial({
    color: 0x0b1330, roughness: 0.35, metalness: 0.55, clearcoat: 0.6, clearcoatRoughness: 0.2,
  });
  const navy = new THREE.MeshPhysicalMaterial({
    color: 0x1238b8, roughness: 0.28, metalness: 0.45, clearcoat: 1, clearcoatRoughness: 0.15,
  });
  const seamMat = new THREE.MeshStandardMaterial({ color: 0x3f4f7d, roughness: 0.7 });
  const light = new THREE.MeshBasicMaterial({ color: CYAN, toneMapped: false });
  const hot = new THREE.MeshBasicMaterial({ color: 0xdffaff, toneMapped: false });
  const blue = new THREE.MeshBasicMaterial({ color: 0x0f7bff, toneMapped: false });
  const lampMap = lampTexture();
  const lamp = new THREE.MeshBasicMaterial({ map: lampMap, toneMapped: false });
  const glowMap = glowTexture();
  const glowMat = new THREE.SpriteMaterial({
    map: glowMap, color: CYAN, transparent: true, depthWrite: false, opacity: 0.85, toneMapped: false,
  });

  const mesh = (g: THREE.BufferGeometry, m: THREE.Material, parent: THREE.Object3D, x = 0, y = 0, z = 0) => {
    const o = new THREE.Mesh(g, m);
    o.position.set(x, y, z);
    parent.add(o);
    return o;
  };
  const glow = (parent: THREE.Object3D, size: number, x: number, y: number, z: number) => {
    const s = new THREE.Sprite(glowMat);
    s.scale.setScalar(size);
    s.position.set(x, y, z);
    parent.add(s);
    return s;
  };
  const tube = (pts: THREE.Vector3[], r: number, m: THREE.Material, parent: THREE.Object3D, closed = false) =>
    mesh(new THREE.TubeGeometry(new THREE.CatmullRomCurve3(pts, closed), pts.length * 3, r, 8, closed), m, parent);

  // ---- head -------------------------------------------------------------
  const head = new THREE.Group();
  head.position.set(0, 1.95, 0);
  root.add(head);
  mesh(superEllipsoid(HEAD.a, HEAD.b, HEAD.c, HEAD.ew, HEAD.ns), white, head);

  const loop = (a: number, b: number, n: number, lift: number, count = 64) =>
    Array.from({ length: count }, (_, i) => {
      const t = (i / count) * Math.PI * 2;
      const x = a * spow(Math.cos(t), 2 / n), y = VY + b * spow(Math.sin(t), 2 / n);
      return new THREE.Vector3(x, y, headZ(x, y) + lift);
    });
  const VN = 2.9;
  // Glass: a patch that follows the helmet and bulges slightly.
  const patch = (a: number, b: number, lift: number, bulge: number, rings = 18, segs = 64) => {
    const pos: number[] = [], uv: number[] = [], idx: number[] = [];
    for (let r = 0; r <= rings; r++) for (let s = 0; s <= segs; s++) {
      const t = (s / segs) * Math.PI * 2, k = r / rings;
      const x = a * k * spow(Math.cos(t), 2 / VN), y0 = b * k * spow(Math.sin(t), 2 / VN);
      pos.push(x, VY + y0, headZ(x, VY + y0) + lift + bulge * (1 - k * k));
      uv.push(0.5 + x / (2 * a), 0.5 + y0 / (2 * b));
      if (r < rings && s < segs) {
        const i = r * (segs + 1) + s, j = i + segs + 1;
        idx.push(i, j, i + 1, i + 1, j, j + 1);
      }
    }
    const g = new THREE.BufferGeometry();
    g.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3));
    g.setAttribute('uv', new THREE.Float32BufferAttribute(uv, 2));
    g.setIndex(idx);
    g.computeVertexNormals();
    return g;
  };
  const glass = new THREE.MeshPhysicalMaterial({
    color: 0x02040f, roughness: 0.12, metalness: 0, clearcoat: 1, clearcoatRoughness: 0.08, envMapIntensity: 0.4,
  });
  mesh(patch(VA, VB, 0.05, 0.1), glass, head);
  tube(loop(VA + 0.17, VB + 0.17, VN, 0.02), 0.2, white, head, true);
  tube(loop(VA, VB, VN, 0.07), 0.1, dark, head, true);
  // Light pieces around the glass, like the marks in the drawing.
  const arc = (from: number, to: number) => {
    const pts = Array.from({ length: 10 }, (_, i) => {
      const t = from + ((to - from) * i) / 9;
      const x = (VA - 0.17) * spow(Math.cos(t), 2 / VN), y = VY + (VB - 0.17) * spow(Math.sin(t), 2 / VN);
      return new THREE.Vector3(x, y, headZ(x, y) + 0.12);
    });
    tube(pts, 0.035, light, head);
  };
  for (const [f, t] of [[2.35, 2.8], [0.34, 0.79], [3.5, 3.85], [5.57, 5.92], [4.0, 4.25], [5.17, 5.42]]) arc(f, t);

  const faceTexture = new THREE.CanvasTexture(document.createElement('canvas'));
  faceTexture.colorSpace = THREE.SRGBColorSpace;
  const faceMat = new THREE.MeshBasicMaterial({ map: faceTexture, transparent: true, depthWrite: false, toneMapped: false });
  const face = mesh(patch(VA * 0.93, VB * 0.9, 0.09, 0.1), faceMat, head);
  face.renderOrder = 2;

  // Panel seams, drawn on the surface.
  const seam = (pts: [number, number][], r = 0.022) =>
    tube(pts.map(([x, y]) => new THREE.Vector3(x, y, headZ(x, y) + 0.004)), r, seamMat, head);
  for (const s of [-1, 1]) {
    seam([[s * 1.42, 1.5], [s * 1.36, 1.9], [s * 1.2, 2.4], [s * 0.98, 2.72]]);
    seam([[s * 2.0, -2.62], [s * 1.95, -2.5], [s * 1.98, -2.38]]);
    seam([[s * 2.1, 1.48], [s * 2.35, 1.75], [s * 2.3, 2.1]]);
  }
  // Crest light, following the helmet.
  const crestAt = (x: number, y: number, lift: number) => new THREE.Vector3(x, y, headZ(x, y) + lift);
  const strip = (half: number, y0: number, y1: number, lift: number, m: THREE.Material) => {
    const pos: number[] = [], idx: number[] = [], nx = 20, ny = 6;
    for (let j = 0; j <= ny; j++) for (let i = 0; i <= nx; i++) {
      const k = j / ny, u = (i / nx) * 2 - 1;
      const v = crestAt(u * half * (1 - 0.16 * (1 - k)), y0 + (y1 - y0) * k, 0);
      const n = new THREE.Vector3(v.x / 17, v.y / 9, v.z / 12).normalize();
      v.addScaledVector(n, lift * Math.min(1, (1 - Math.abs(u)) * 9, k * 7, (1 - k) * 7 + 0.35));
      pos.push(v.x, v.y, v.z);
      if (i < nx && j < ny) { const q = j * (nx + 1) + i, w = q + nx + 1; idx.push(q, q + 1, w, q + 1, w + 1, w); }
    }
    const g = new THREE.BufferGeometry();
    g.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3));
    g.setIndex(idx); g.computeVertexNormals();
    return mesh(g, m, head);
  };
  strip(1.12, 2.5, 2.98, 0.1, dark);
  strip(0.86, 2.62, 2.95, 0.17, light);

  // Name plate: only readable when large, faint when small.
  const plate = document.createElement('canvas');
  plate.width = 512; plate.height = 128;
  const px = plate.getContext('2d')!;
  px.fillStyle = '#12309c'; px.font = '800 104px Arial, sans-serif';
  px.textAlign = 'center'; px.textBaseline = 'middle'; px.fillText('NEXUS', 256, 68, 480);
  const plateMap = new THREE.CanvasTexture(plate);
  plateMap.colorSpace = THREE.SRGBColorSpace; plateMap.anisotropy = 4;
  const pg = new THREE.PlaneGeometry(2.1, 0.52, 24, 6);
  for (let i = 0; i < pg.attributes.position.count; i++) {
    const x = pg.attributes.position.getX(i), y = pg.attributes.position.getY(i) + 1.98;
    pg.attributes.position.setXYZ(i, x, y, headZ(x, y) + 0.02);
  }
  pg.computeVertexNormals();
  const name = mesh(pg, new THREE.MeshStandardMaterial({ map: plateMap, transparent: true, roughness: 0.4 }), head);
  name.renderOrder = 1;

  // ---- ear couplings and fins --------------------------------------------
  const fins: THREE.Group[] = [];
  const blades: THREE.Group[] = [];
  for (const s of [-1, 1]) {
    const ear = new THREE.Group();
    ear.position.set(s * 3.95, -0.62, 0.1);
    ear.rotation.y = s * 1.12;
    head.add(ear);
    const cup = mesh(new THREE.SphereGeometry(1.42, 48, 32), white, ear);
    cup.scale.set(0.95, 1.05, 0.62);
    const band = mesh(new THREE.TorusGeometry(1.42, 0.13, 16, 56), dark, ear, 0, 0, -0.1);
    band.scale.set(0.96, 1.06, 1);
    mesh(new THREE.TorusGeometry(0.82, 0.15, 16, 48), dark, ear, 0, 0, 0.8);
    mesh(new THREE.TorusGeometry(0.62, 0.1, 16, 48), navy, ear, 0, 0, 0.88);
    mesh(new THREE.CircleGeometry(0.6, 40), lamp, ear, 0, 0, 0.93);
    glow(ear, 2.6, 0, 0, 0.2);

    const fin = new THREE.Group();
    fin.position.set(s * 3.42, 1.1, 0);
    fin.rotation.z = s * 0.3;
    head.add(fin);
    const moving = new THREE.Group();
    fin.add(moving);
    blades.push(moving);
    const blade = (w: number, h: number, depth: number, bevel: number) => {
      const sh = new THREE.Shape();
      sh.moveTo(-w, 0);
      sh.bezierCurveTo(-w * 1.05, h * 0.45, -w * 0.45, h * 0.86, -w * 0.12, h);
      sh.quadraticCurveTo(0, h * 1.045, w * 0.12, h);
      sh.bezierCurveTo(w * 0.5, h * 0.82, w * 1.02, h * 0.42, w * 0.9, 0);
      const g = new THREE.ExtrudeGeometry(sh, { depth, bevelEnabled: true, bevelSize: bevel, bevelThickness: bevel, bevelSegments: 5, curveSegments: 20 });
      g.translate(0, 0, -depth / 2);
      return g;
    };
    mesh(blade(0.5, 3.35, 0.26, 0.1), navy, moving);
    mesh(blade(0.24, 2.85, 0.32, 0.08), light, moving, -s * 0.08, 0.3, 0.06);
    mesh(blade(0.08, 2.2, 0.3, 0.04), hot, moving, -s * 0.08, 0.55, 0.2);
    const base = mesh(new RoundedBoxGeometry(0.72, 1.15, 0.95, 5, 0.2), white, fin, s * 0.42, 0.02, 0.06);
    base.rotation.z = -s * 0.06;
    mesh(new RoundedBoxGeometry(0.72, 0.5, 0.7, 4, 0.14), dark, fin, s * 0.3, -0.72, 0);
    const aura = glow(moving, 1, 0, 1.6, -0.5);
    aura.scale.set(2.4, 4.4, 1);
    fins.push(fin);
  }

  // ---- body --------------------------------------------------------------
  const body = new THREE.Group();
  body.position.set(0, -2.65, 0);
  root.add(body);
  const profile = [[0.0, -1.95], [0.5, -1.9], [1.05, -1.62], [1.55, -1.1], [1.85, -0.4], [1.92, 0.3], [1.72, 0.95], [1.3, 1.42], [0.8, 1.66], [0, 1.7]]
    .map(([x, y]) => new THREE.Vector2(x, y));
  const shell = new THREE.LatheGeometry(new THREE.SplineCurve(profile).getPoints(48), 64);
  mesh(shell, white, body).scale.z = 0.92;
  mesh(new THREE.CylinderGeometry(0.85, 1.12, 0.8, 40), dark, body, 0, 1.62, 0);
  mesh(new THREE.TorusGeometry(0.98, 0.07, 12, 48), blue, body, 0, 1.52, 0).rotation.x = Math.PI / 2;
  const bodyR = (y: number) => {
    const pts = profile;
    for (let i = 1; i < pts.length; i++) if (y <= pts[i].y) {
      const k = (y - pts[i - 1].y) / (pts[i].y - pts[i - 1].y || 1);
      return pts[i - 1].x + (pts[i].x - pts[i - 1].x) * k;
    }
    return 0;
  };
  const onBody = (ang: number, y: number, lift = 0.02) =>
    new THREE.Vector3(Math.sin(ang) * (bodyR(y) + lift), y, Math.cos(ang) * (bodyR(y) + lift) * 0.92);
  const waist = Array.from({ length: 24 }, (_, i) => onBody(-1.4 + (2.8 * i) / 23, -1.28, 0.03));
  tube(waist, 0.05, dark, body);
  for (const s of [-1, 1]) {
    tube([onBody(s * 0.22, -0.95), onBody(s * 0.2, -1.2), onBody(s * 0.24, -1.6)], 0.022, seamMat, body);
    tube([onBody(s * 0.95, 0.9, 0.03), onBody(s * 0.86, 0.3, 0.03), onBody(s * 1.0, -0.35, 0.03), onBody(s * 0.8, -1.0, 0.03)], 0.055, dark, body);
    const slot = tube([onBody(s * 0.95, -0.55, 0.06), onBody(s * 0.78, -0.95, 0.06)], 0.13, light, body);
    slot.renderOrder = 1;
    tube([onBody(s * 0.72, 1.12, 0.03), onBody(s * 0.86, 0.96, 0.03)], 0.045, blue, body);
  }
  const core = new THREE.Group();
  core.position.set(0, 0.2, 1.72);
  body.add(core);
  mesh(new THREE.TorusGeometry(0.86, 0.16, 18, 56), dark, core);
  for (let i = 0; i < 4; i++) {
    const tab = mesh(new RoundedBoxGeometry(0.42, 0.24, 0.3, 3, 0.06), dark, core);
    tab.position.set(Math.cos((i * Math.PI) / 2) * 0.98, Math.sin((i * Math.PI) / 2) * 0.98, 0.02);
    tab.rotation.z = (i * Math.PI) / 2 + Math.PI / 2;
  }
  mesh(new THREE.CircleGeometry(0.76, 48), new THREE.MeshBasicMaterial({ color: 0x0a2a8a, toneMapped: false }), core, 0, 0, 0.04);
  const dial = new THREE.Group();
  core.add(dial);
  for (let i = 0; i < 8; i++) mesh(new THREE.TorusGeometry(0.6, 0.075, 10, 10, 0.5), light, dial, 0, 0, 0.09).rotation.z = (i * Math.PI) / 4;
  mesh(new THREE.CircleGeometry(0.46, 40), lamp, core, 0, 0, 0.1);
  core.userData.dial = dial;

  const shoulders: THREE.Group[] = [];
  for (const s of [-1, 1]) {
    const arm = new THREE.Group();
    arm.position.set(s * 1.8, 0.75, 0.1);
    arm.rotation.z = -s * 0.32;
    body.add(arm);
    for (let i = 0; i < 3; i++) {
      const j = mesh(new THREE.TorusGeometry(0.52 + i * 0.05, 0.15, 14, 40), dark, arm, s * (0.05 + i * 0.22), 0, 0);
      j.rotation.y = Math.PI / 2;
    }
    const pod = mesh(new THREE.SphereGeometry(0.88, 40, 28), white, arm, s * 1.02, -0.08, 0);
    pod.scale.set(0.92, 0.98, 0.95);
    const cap = mesh(new THREE.TorusGeometry(0.34, 0.09, 12, 32), dark, arm, s * 1.02, -0.62, 0.62);
    cap.rotation.x = 0.8;
    const bulb = mesh(new THREE.CircleGeometry(0.28, 28), lamp, arm, s * 1.02, -0.62, 0.63);
    bulb.rotation.x = 0.8;
    shoulders.push(arm);
  }

  // ---- four modules ------------------------------------------------------
  const modules: THREE.Group[] = [];
  for (const [x, y, r] of [[-4.64, -1.53, 1.15], [4.78, -1.55, 1.15], [-3.0, -3.7, 0.86], [3.05, -3.7, 0.86]] as const) {
    const m = new THREE.Group();
    m.position.set(x, y, 0.4);
    m.scale.setScalar(r);
    root.add(m);
    const spin = new THREE.Group();
    m.add(spin);
    spin.rotation.set(0.04, x < 0 ? 0.12 : -0.12, 0);
    mesh(new THREE.SphereGeometry(1, 48, 32), white, spin);
    mesh(new THREE.TorusGeometry(0.4, 0.1, 14, 40), dark, spin, 0, 0, 0.94);
    mesh(new THREE.CircleGeometry(0.38, 32), lamp, spin, 0, 0, 1.005);
    for (let i = 0; i < 5; i++) {
      const a = (i / 5) * Math.PI * 2 + 0.6 * Math.sign(x);
      const pts = (k: number) => [-0.24, 0, 0.24].map((d) => {
        const v = new THREE.Vector3(Math.cos(a + d) * 0.9, Math.sin(a + d) * 0.9, 0.42).normalize();
        return v.multiplyScalar(k);
      });
      tube(pts(0.965), 0.13, dark, spin);
      tube(pts(1.03), 0.075, light, spin);
      const b = a + Math.PI / 5;
      tube([0.5, 0.7, 0.9].map((q) => new THREE.Vector3(Math.cos(b) * q, Math.sin(b) * q, Math.sqrt(Math.max(0, 1 - q * q))).normalize().multiplyScalar(1.004)), 0.016, seamMat, spin);
    }
    m.userData.spin = spin;
    modules.push(m);
  }

  // ---- floor ring ----------------------------------------------------------
  const ring = new THREE.Group();
  ring.position.set(0, -4.85, 0);
  root.add(ring);
  const ringMat = new THREE.MeshBasicMaterial({ color: 0x8ff0ff, toneMapped: false, transparent: true });
  mesh(new THREE.TorusGeometry(2.55, 0.06, 10, 96), ringMat, ring).rotation.x = Math.PI / 2;
  const halo = glow(ring, 1, 0, 0, 0);
  halo.scale.set(7.2, 2.2, 1);

  return {
    root, head, body, face, fins: fins as NexModel['fins'], blades: blades as NexModel['blades'], shoulders: shoulders as NexModel['shoulders'], modules, ring, core,
    setFace(source) { faceTexture.image = source; faceTexture.needsUpdate = true; },
    setSmall(small) {
      root.traverse((o) => { if ((o as THREE.Mesh).material === seamMat) o.visible = !small; });
      name.visible = !small;
    },
    setAccent(color) { light.color.set(color); glowMat.color.set(color); },
    dispose() {
      const seen = new Set<{ dispose(): void }>([glowMap, lampMap, faceTexture, plateMap]);
      root.traverse((o) => {
        const m = o as THREE.Mesh;
        if (m.geometry) seen.add(m.geometry);
        if (m.material) for (const one of ([] as THREE.Material[]).concat(m.material)) seen.add(one);
      });
      for (const item of seen) item.dispose();
    },
  };
}
