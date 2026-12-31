import { NexFacePainter, faceBlinks, type NexFace, type NexFaceTone } from './nexFace';
import { modulePlace } from './nexModules';
import type { NexParticles } from './nexParticles';
import type { NexPose } from './nexPose';
import { stickyIndex, type NexSprites } from './nexSprites';

/** Side of the drawing, with room above for jumps. */
export const STAGE_SIZE = 432;
const DROP = 30;
/** Pixels the helmet shifts per radian between two pictures. */
const SLIDE = 58;

export interface NexFrame {
  pose: NexPose;
  face: NexFace;
  tone: NexFaceTone;
  /** 1 open, 0 closed. */
  lids: number;
  /** Offset of the eyes in LED cells. */
  eyes: { x: number; y: number };
}

/** Puts the approved pictures together into one frame of Canvas 2D. */
export class NexPainter {
  private readonly faces = new NexFacePainter();
  private headYaw = 0;
  private headPitch = 2;

  constructor(private readonly sprites: NexSprites) {}

  paint(ctx: CanvasRenderingContext2D, sizePx: number, frame: NexFrame, motes: NexParticles) {
    const { atlas } = this.sprites;
    const { pose } = frame;
    const k = sizePx / STAGE_SIZE;
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    ctx.clearRect(0, 0, sizePx, sizePx);
    ctx.setTransform(k, 0, 0, k, ((STAGE_SIZE - atlas.size) / 2) * k, DROP * k);

    const [rx, ry] = atlas.ring.at;
    const height = Math.max(0, -pose.y);
    ctx.save();
    ctx.translate(rx + pose.x, ry);
    ctx.scale(1 - height / 90, 1 - height / 90);
    ctx.globalAlpha = Math.max(0, Math.min(1, 0.75 + pose.glow * 0.25));
    this.sprites.draw(ctx, atlas.ring.f);
    ctx.restore();

    ctx.translate(196 + pose.x, 345 + pose.y);
    ctx.rotate(pose.roll);
    ctx.scale(1 - pose.squash * 0.6, 1 + pose.squash);
    ctx.translate(-196, -345);

    const places = atlas.module.places.map((home, index) =>
      modulePlace(index, home, pose.orbit, pose.spread, pose.lift),
    );
    for (const place of places) if (place.behind) this.module(ctx, place, pose);
    this.body(ctx, pose);
    this.head(ctx, frame);
    for (const place of places) if (!place.behind) this.module(ctx, place, pose);
    ctx.save();
    ctx.translate(...atlas.head.at);
    motes.draw(ctx);
    ctx.restore();
  }

  release(): void {
    this.faces.clear();
    this.sprites.release();
  }

  private module(
    ctx: CanvasRenderingContext2D,
    place: { x: number; y: number; scale: number },
    pose: NexPose,
  ): void {
    const { module } = this.sprites.atlas;
    const col = Math.min(module.cols - 1, Math.round(Math.abs(pose.yaw) / module.yaw));
    const row = Math.max(0, Math.min(2, Math.round(pose.pitch / module.pitch) + 1));
    ctx.save();
    ctx.translate(place.x, place.y);
    ctx.scale(pose.yaw < 0 ? -place.scale : place.scale, place.scale);
    this.sprites.draw(ctx, module.poses[row * module.cols + col]);
    ctx.restore();
  }

  private body(ctx: CanvasRenderingContext2D, pose: NexPose): void {
    const { body } = this.sprites.atlas;
    const turn = pose.yaw * 0.45;
    const picture =
      body.poses[Math.min(body.poses.length - 1, Math.round(Math.abs(turn) / body.yaw))];
    ctx.save();
    ctx.translate(...body.at);
    if (turn < 0) ctx.scale(-1, 1);
    this.sprites.draw(ctx, picture.f);
    const shine = Math.max(0, Math.min(1, pose.glow));
    const [cx, cy] = picture.core;
    const light = ctx.createRadialGradient(cx, cy, 0, cx, cy, 40);
    light.addColorStop(0, `rgba(170,240,255,${0.5 * shine})`);
    light.addColorStop(1, 'rgba(30,140,255,0)');
    ctx.globalCompositeOperation = 'lighter';
    ctx.fillStyle = light;
    ctx.fillRect(cx - 24, cy - 24, 48, 48);
    ctx.restore();
  }

  private head(ctx: CanvasRenderingContext2D, frame: NexFrame): void {
    const { head, fin } = this.sprites.atlas;
    const { pose } = frame;
    const side = pose.yaw < 0 ? -1 : 1;
    const yaw = Math.abs(pose.yaw);
    this.headYaw = stickyIndex(yaw / head.yaw, this.headYaw, head.cols - 1);
    const middle = (head.rows - 1) / 2;
    this.headPitch = stickyIndex(pose.pitch / head.pitch + middle, this.headPitch, head.rows - 1);
    const picture = head.poses[this.headPitch * head.cols + this.headYaw];

    ctx.save();
    ctx.translate(head.at[0], head.at[1] + pose.neck);
    ctx.rotate(pose.tilt);
    // The rest of the turn, so slow movements do not jump between pictures.
    const slide = (value: number) => Math.max(-3, Math.min(3, value * SLIDE));
    ctx.translate(
      side * slide(yaw - this.headYaw * head.yaw),
      slide(pose.pitch - (this.headPitch - middle) * head.pitch),
    );
    ctx.scale(side, 1);

    const turned = this.headYaw * head.yaw;
    const raise = side < 0 ? [pose.finR, pose.finL] : [pose.finL, pose.finR];
    for (const index of [0, 1] as const) {
      const [x, y, angle, length] = picture.fins[index];
      // Pictures show the right fin; the left one is its mirror.
      const mirror = index === 0 ? -1 : 1;
      const spot = Math.round((mirror * turned) / fin.yaw) + (fin.poses.length - 1) / 2;
      const blade = fin.poses[Math.max(0, Math.min(fin.poses.length - 1, spot))];
      ctx.save();
      ctx.translate(x, y);
      ctx.scale(mirror, 1);
      ctx.rotate(mirror * angle - blade.a + raise[index]);
      ctx.scale(1, length / blade.l);
      this.sprites.draw(ctx, blade.f);
      ctx.restore();
    }
    this.sprites.draw(ctx, picture.f);

    const lids = faceBlinks(frame.face) ? Math.max(0.08, frame.lids) : 1;
    for (const slot of [0, 1, 2] as const) {
      // Signs such as </> must read the same way on both sides.
      const eye = this.faces.eye(frame.face, slot, frame.tone);
      if (!eye) continue;
      const matrix = picture.eyes[side < 0 ? ((2 - slot) as 0 | 1 | 2) : slot];
      ctx.save();
      ctx.transform(...matrix);
      ctx.scale(side, 1);
      ctx.translate(frame.eyes.x, frame.eyes.y);
      ctx.scale(1, lids);
      ctx.drawImage(eye.image, eye.offset, eye.offset, eye.size, eye.size);
      ctx.restore();
    }
    ctx.restore();
  }
}
