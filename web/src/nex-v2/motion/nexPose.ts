/** Everything that moves, in artboard pixels and radians. */
export interface NexPose {
  /** Whole robot. */
  x: number;
  y: number;
  roll: number;
  squash: number;
  /** Helmet: turn, nod (positive looks down), lean and height. */
  yaw: number;
  pitch: number;
  tilt: number;
  neck: number;
  /** Fins, positive raises them outwards. */
  finL: number;
  finR: number;
  /** Modules: distance from the body, height and turns around it. */
  spread: number;
  lift: number;
  orbit: number;
  glow: number;
}

export type NexPoseTarget = Partial<NexPose>;

export const REST_POSE: Readonly<NexPose> = {
  x: 0,
  y: 0,
  roll: 0,
  squash: 0,
  yaw: 0,
  pitch: 0,
  tilt: 0,
  neck: 0,
  finL: 0,
  finR: 0,
  spread: 0,
  lift: 0,
  orbit: 0,
  glow: 0.6,
};

export const POSE_KEYS = Object.keys(REST_POSE) as (keyof NexPose)[];

export function addPose(...parts: readonly NexPoseTarget[]): NexPose {
  const sum = { ...REST_POSE };
  for (const part of parts) for (const key of POSE_KEYS) sum[key] += part[key] ?? 0;
  return sum;
}

/** Stiffness and damping of each joint: the head is quick, the fins follow. */
const JOINTS: Readonly<Record<keyof NexPose, readonly [number, number]>> = {
  x: [120, 15],
  y: [260, 26],
  roll: [90, 11],
  squash: [320, 20],
  yaw: [110, 17],
  pitch: [110, 17],
  tilt: [100, 13],
  neck: [160, 16],
  finL: [150, 10],
  finR: [150, 10],
  spread: [70, 11],
  lift: [70, 10],
  orbit: [60, 15],
  glow: [40, 12],
};
const STEP_SEC = 1 / 90;

/** Springs that carry the drawn pose towards the wanted one. */
export class NexSprings {
  readonly pose: NexPose = { ...REST_POSE };
  private readonly speed: NexPose = {
    ...(Object.fromEntries(POSE_KEYS.map((key) => [key, 0])) as unknown as NexPose),
  };

  step(target: NexPose, dtSec: number): NexPose {
    // Finishing a full lap must not unwind the modules back through it.
    const lap = Math.PI * 2;
    this.pose.orbit += Math.round((target.orbit - this.pose.orbit) / lap) * lap;
    const steps = Math.max(1, Math.ceil(Math.min(dtSec, 0.1) / STEP_SEC));
    const dt = Math.min(dtSec, 0.1) / steps;
    for (let i = 0; i < steps; i += 1)
      for (const key of POSE_KEYS) {
        const [stiffness, damping] = JOINTS[key];
        this.speed[key] +=
          (stiffness * (target[key] - this.pose[key]) - damping * this.speed[key]) * dt;
        this.pose[key] += this.speed[key] * dt;
      }
    return this.pose;
  }

  /** Pushes a joint, e.g. the wind of being carried around. */
  push(key: keyof NexPose, speed: number): void {
    this.speed[key] += speed;
  }

  settle(target: NexPose): NexPose {
    for (const key of POSE_KEYS) {
      this.pose[key] = target[key];
      this.speed[key] = 0;
    }
    return this.pose;
  }
}
