import { useSyncExternalStore } from 'react';
import {
  createStack,
  type WorkspaceModel,
  type WorkspaceNode,
  type WorkspaceSurface,
} from '../workspace/model';

import { request } from '../api';

export const OPTIONAL_FEATURE_KEYS = [
  'COMPOSER',
  'FLOW',
  'MISSIONS',
  'PARALLEL_CHALLENGE',
  'COMPARISON_LAB',
  'VOICE_ACTIONS',
  'NEX_PROACTIVITY',
  'DESIGN_INSPECT',
  'VISUAL_DIFF',
  'SMART_LAYOUTS',
  'DEVICE_PREVIEW',
] as const;

export type OptionalFeatureKey = (typeof OPTIONAL_FEATURE_KEYS)[number];
export type PendingOptionalFeatureChanges = Readonly<Partial<Record<OptionalFeatureKey, boolean>>>;

// One immutable, observable snapshot per frontend instance. The server remains
// the only execution authority. Legacy exported bindings are compatibility
// projections for callers not yet migrated, not independent configuration.
export type OptionalFeatureSource = 'default' | 'settings' | 'environment';

/** Features that decide which tabs and which saved layout the workspace opens. */
export function isWorkspaceFeature(key: OptionalFeatureKey): boolean {
  return key === 'COMPOSER' || key === 'FLOW' || key === 'MISSIONS';
}

function parseOptionalFeatures(
  snapshot: unknown,
  pending: PendingOptionalFeatureChanges = Object.freeze({}),
) {
  const record =
    snapshot && typeof snapshot === 'object' ? (snapshot as Record<string, unknown>) : {};
  const features =
    record.features && typeof record.features === 'object'
      ? (record.features as Record<string, unknown>)
      : {};
  const global = record.global === true;
  const enabled = (name: string) => global && features[name] === true;
  const flags = Object.freeze(
    Object.fromEntries(OPTIONAL_FEATURE_KEYS.map((key) => [key, enabled(key)])) as Record<
      OptionalFeatureKey,
      boolean
    >,
  );
  const sources =
    record.sources && typeof record.sources === 'object'
      ? (record.sources as Record<string, unknown>)
      : {};
  return Object.freeze({
    LOADED: 'features' in record,
    SETTINGS_ERROR: record.settings_error === true,
    MISSIONS_HELD: record.missions_held_for_confirmation === true,
    PENDING: Object.freeze({ ...pending }),
    SOURCES: Object.freeze(
      Object.fromEntries(
        OPTIONAL_FEATURE_KEYS.map((key) => {
          const source = sources[key];
          return [key, source === 'settings' || source === 'environment' ? source : 'default'];
        }),
      ) as Record<OptionalFeatureKey, OptionalFeatureSource>,
    ),
    OPTIONAL_FEATURES_ENABLED: global,
    COMPOSER_FLOW_ENABLED: enabled('COMPOSER') && enabled('FLOW') && enabled('MISSIONS'),
    VOICE_ACTIONS_ENABLED: enabled('VOICE_ACTIONS'),
    DESIGN_INSPECT_ENABLED: enabled('DESIGN_INSPECT'),
    VISUAL_DIFF_ENABLED: enabled('VISUAL_DIFF'),
    NEX_PROACTIVITY_ENABLED: enabled('NEX_PROACTIVITY'),
    COMPARISON_LAB_ENABLED: enabled('COMPARISON_LAB'),
    SMART_LAYOUTS_ENABLED: enabled('SMART_LAYOUTS'),
    DEVICE_PREVIEW_ENABLED: enabled('DEVICE_PREVIEW'),
    FLAGS: flags,
  });
}

const disabled = parseOptionalFeatures(null);
let effective = disabled;
let pendingWorkspaceFeatures: Partial<Record<OptionalFeatureKey, boolean>> = {};
let originalWorkspaceFeatures: Partial<Record<OptionalFeatureKey, boolean>> = {};
const subscribers = new Set<() => void>();
let loadGeneration = 0;

export function getOptionalFeatures() {
  return effective;
}

export function subscribeOptionalFeatures(listener: () => void) {
  subscribers.add(listener);
  return () => {
    subscribers.delete(listener);
  };
}

export function useOptionalFeatures() {
  return useSyncExternalStore(subscribeOptionalFeatures, getOptionalFeatures, () => disabled);
}

// Compatibility bindings. New React consumers use the observable snapshot.
export let {
  OPTIONAL_FEATURES_ENABLED,
  COMPOSER_FLOW_ENABLED,
  VOICE_ACTIONS_ENABLED,
  DESIGN_INSPECT_ENABLED,
  VISUAL_DIFF_ENABLED,
  NEX_PROACTIVITY_ENABLED,
  COMPARISON_LAB_ENABLED,
  SMART_LAYOUTS_ENABLED,
  DEVICE_PREVIEW_ENABLED,
} = disabled;

function publish(snapshot: unknown) {
  const parsed = parseOptionalFeatures(snapshot);
  const record =
    snapshot && typeof snapshot === 'object' ? (snapshot as Record<string, unknown>) : {};
  const features = { ...parsed.FLAGS };
  for (const key of OPTIONAL_FEATURE_KEYS) {
    const original = originalWorkspaceFeatures[key];
    if (original !== undefined) features[key] = original;
  }
  const published = parseOptionalFeatures({ ...record, features }, pendingWorkspaceFeatures);
  effective = Object.freeze({
    ...published,
    LOADED: parsed.LOADED,
    SETTINGS_ERROR: parsed.SETTINGS_ERROR,
    MISSIONS_HELD: parsed.MISSIONS_HELD,
  });
  ({
    OPTIONAL_FEATURES_ENABLED,
    COMPOSER_FLOW_ENABLED,
    VOICE_ACTIONS_ENABLED,
    DESIGN_INSPECT_ENABLED,
    VISUAL_DIFF_ENABLED,
    NEX_PROACTIVITY_ENABLED,
    COMPARISON_LAB_ENABLED,
    SMART_LAYOUTS_ENABLED,
    DEVICE_PREVIEW_ENABLED,
  } = effective);
  for (const listener of subscribers) listener();
}

/** Reconcile deferred workspace changes whenever a fresh server snapshot arrives. */
function reconcileWorkspaceFeatureBaselines(snapshot: unknown): void {
  const parsed = parseOptionalFeatures(snapshot);
  if (!parsed.LOADED || parsed.SETTINGS_ERROR) return;

  for (const key of OPTIONAL_FEATURE_KEYS) {
    if (!isWorkspaceFeature(key)) continue;
    const original = originalWorkspaceFeatures[key];
    if (original === undefined) continue;

    const serverValue = parsed.FLAGS[key];
    if (serverValue === original) {
      delete originalWorkspaceFeatures[key];
      delete pendingWorkspaceFeatures[key];
    } else {
      pendingWorkspaceFeatures[key] = serverValue;
    }
  }
}

/** `keep` lists features whose new value only counts after a page reload. */
export function applyOptionalFeatureSnapshot(snapshot: unknown): void {
  if (snapshot === null) {
    pendingWorkspaceFeatures = {};
    originalWorkspaceFeatures = {};
  } else {
    reconcileWorkspaceFeatureBaselines(snapshot);
  }
  // Explicit reset/update invalidates older in-flight authentication requests.
  loadGeneration++;
  publish(snapshot);
}

/** Keep workspace structure stable until reload, even while Settings unmounts. */
export function setPendingWorkspaceFeature(
  key: OptionalFeatureKey,
  enabled: boolean,
  snapshot: unknown,
): void {
  if (!isWorkspaceFeature(key)) {
    applyOptionalFeatureSnapshot(snapshot);
    return;
  }
  reconcileWorkspaceFeatureBaselines(snapshot);
  const original = originalWorkspaceFeatures[key] ?? effective.FLAGS[key];
  if (enabled === original) {
    delete pendingWorkspaceFeatures[key];
    delete originalWorkspaceFeatures[key];
  } else {
    originalWorkspaceFeatures[key] = original;
    pendingWorkspaceFeatures[key] = enabled;
  }
  // A completed save is newer than any feature refresh that started earlier.
  loadGeneration++;
  publish(snapshot);
}

/** Keep the open workspace shape stable while an authoritative refresh is pending. */
export function rememberWorkspaceFeatureBaseline(key: OptionalFeatureKey): void {
  if (isWorkspaceFeature(key) && originalWorkspaceFeatures[key] === undefined) {
    originalWorkspaceFeatures[key] = effective.FLAGS[key];
  }
}

export function optionalFeatureValue(snapshot: unknown, key: OptionalFeatureKey): boolean | null {
  const parsed = parseOptionalFeatures(snapshot);
  return parsed.LOADED && !parsed.SETTINGS_ERROR ? parsed.FLAGS[key] : null;
}

export async function loadOptionalFeatures(): Promise<unknown | null> {
  const generation = ++loadGeneration;
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 4000);
  try {
    const snapshot = await request<unknown>('/api/v1/system/features', {
      signal: controller.signal,
    });
    if (generation !== loadGeneration) return null;
    reconcileWorkspaceFeatureBaselines(snapshot);
    publish(snapshot);
    return snapshot;
  } catch {
    // A failed refresh keeps the current snapshot; initial state is disabled.
    return null;
  } finally {
    clearTimeout(timeout);
  }
}

export function isExperimentalComposerFlowSurface(type: string): boolean {
  return type === 'work' || type === 'missions' || type === 'flow-run';
}

/**
 * Composer, Flow and Mission surfaces are hidden while turned off,
 * including deep links to historic runs; their data is not deleted.
 */
export function isExperimentalRouteBlocked(type: string, _subId?: string): boolean {
  if (!isExperimentalComposerFlowSurface(type)) return false;
  return true;
}

/**
 * Restored experimental surfaces are hidden, including run detail tabs.
 * Backend history remains available through authenticated read-only APIs.
 */
export function isExperimentalWorkspaceSurfaceBlocked(
  surface: Pick<WorkspaceSurface, 'type' | 'data'>,
): boolean {
  if (!isExperimentalComposerFlowSurface(surface.type)) return false;
  return true;
}

/**
 * Remove beta-only product views from a restored layout. Does not delete
 * Composer sessions, plans, mission runs or any backend state.
 * Keep the remaining split layout and restore a valid active tab.
 */
export function withoutExperimentalComposerFlow(
  model: WorkspaceModel,
  fallback: WorkspaceSurface,
): WorkspaceModel {
  const strip = (node: WorkspaceNode): WorkspaceNode | null => {
    if (node.kind === 'stack') {
      const tabs = node.tabs.filter((tab) => !isExperimentalComposerFlowSurface(tab.type));
      if (tabs.length === 0) return null;
      return {
        ...node,
        tabs,
        activeId: tabs.some((tab) => tab.id === node.activeId) ? node.activeId : tabs[0].id,
      };
    }
    const first = strip(node.first);
    const second = strip(node.second);
    if (!first) return second;
    if (!second) return first;
    return { ...node, first, second };
  };
  const root = strip(model.root) ?? createStack(fallback);
  const maximizedSurfaceId = model.maximizedSurfaceId;
  const stillExists = (node: WorkspaceNode): boolean =>
    node.kind === 'stack'
      ? node.tabs.some((tab) => tab.id === maximizedSurfaceId)
      : stillExists(node.first) || stillExists(node.second);
  return {
    ...model,
    root,
    maximizedSurfaceId: maximizedSurfaceId && stillExists(root) ? maximizedSurfaceId : undefined,
  };
}
