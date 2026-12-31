import * as THREE from 'three';
import { buildNexModel } from './nexModel';
import { drawFace } from './face';

/** Studio light: soft white from above, blue from the sides, dark floor. */
function studio(renderer: THREE.WebGLRenderer) {
  const s = new THREE.Scene();
  const add = (w: number, h: number, color: number, k: number, p: [number, number, number]) => {
    const m = new THREE.Mesh(new THREE.PlaneGeometry(w, h), new THREE.MeshBasicMaterial({ color: new THREE.Color(color).multiplyScalar(k), side: THREE.DoubleSide }));
    m.position.set(...p); m.lookAt(0, 0, 0); s.add(m);
  };
  s.background = new THREE.Color(0x27304a);
  add(9, 5, 0xffffff, 5, [0, 9, 5]);
  // Even on both sides, so a mirrored pose is the same picture.
  add(3.5, 5, 0xeff5ff, 2.2, [-6.5, 4.5, 7.5]);
  add(3.5, 5, 0xeff5ff, 2.2, [6.5, 4.5, 7.5]);
  add(3, 9, 0x1f6bff, 5, [-10, -1, -2]);
  add(3, 9, 0x1f6bff, 5, [10, -1, -2]);
  add(12, 5, 0x1a59ff, 2.0, [0, -9, 3]);
  const pmrem = new THREE.PMREMGenerator(renderer);
  const rt = pmrem.fromScene(s, 0.03);
  pmrem.dispose();
  return rt.texture;
}

export function mount(canvas: HTMLCanvasElement, size: number, dpr = 2) {
  const renderer = new THREE.WebGLRenderer({ canvas, alpha: true, antialias: true, premultipliedAlpha: true, preserveDrawingBuffer: true });
  renderer.setPixelRatio(dpr); renderer.setSize(size, size, false);
  renderer.toneMapping = THREE.ACESFilmicToneMapping; renderer.toneMappingExposure = 1.22;
  const scene = new THREE.Scene(); scene.environment = studio(renderer); scene.environmentIntensity = 0.85;
  const cam = new THREE.PerspectiveCamera(18, 1, 1, 100); cam.position.set(0, 1.4, 44); cam.lookAt(0, 0.22, 0);
  const key = new THREE.DirectionalLight(0xffffff, 1.7); key.position.set(0, 9, 12); scene.add(key);
  for (const s of [-1, 1]) { const rim = new THREE.DirectionalLight(0x2a7bff, 3.2); rim.position.set(s * 10, -2, -6); scene.add(rim); }
  const model = buildNexModel(); scene.add(model.root); model.setFace(drawFace('happy'));
  return { renderer, scene, cam, model, render: () => renderer.render(scene, cam) };
}
