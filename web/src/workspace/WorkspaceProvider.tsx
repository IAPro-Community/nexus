import React, { createContext, useContext, useEffect, useMemo, useReducer, useRef } from 'react';
import {
  closeSurface,
  createWorkspace,
  ensureSurface,
  moveSurface,
  openSurface,
  setActiveSurface,
  setSplitRatio,
  splitWithSurface,
  toggleMaximize,
  updateSurface,
  listSurfaces,
  type WorkspaceDirection,
  type WorkspaceModel,
  type WorkspaceSurface,
} from './model';
import { WorkspaceLayoutService, selectFeatureLayout } from '../services/WorkspaceLayoutService';
import {
  COMPOSER_FLOW_ENABLED,
  isExperimentalWorkspaceSurfaceBlocked,
} from '../app/composerFlowFlag';
import type { WorkspacePresentationState } from './presentation';

interface WorkspaceContextValue {
  model: WorkspaceModel;
  open: (surface: WorkspaceSurface, targetStackId?: string) => void;
  ensure: (surface: WorkspaceSurface, targetStackId?: string) => void;
  activate: (surfaceId: string) => void;
  close: (surfaceId: string) => void;
  replaceModel: (model: WorkspaceModel) => void;
  updateSurface: (surfaceId: string, patch: Partial<WorkspaceSurface>) => void;
  split: (
    relativeSurfaceId: string,
    surface: WorkspaceSurface,
    direction: WorkspaceDirection,
  ) => void;
  move: (surfaceId: string, targetStackId: string) => void;
  resize: (splitId: string, ratio: number) => void;
  maximize: (surfaceId: string) => void;
  reset: () => void;
}

export interface WorkspaceLayoutPersistence {
  initialPresentation: WorkspacePresentationState;
  registerPresentation: (state: WorkspacePresentationState) => void;
}

const WorkspaceLayoutPersistenceContext = createContext<WorkspaceLayoutPersistence | null>(null);

export function useWorkspaceLayoutPersistence(): WorkspaceLayoutPersistence {
  const context = useContext(WorkspaceLayoutPersistenceContext);
  if (!context)
    throw new Error('useWorkspaceLayoutPersistence must be used inside WorkspaceProvider');
  return context;
}

type Action =
  | { type: 'replace'; model: WorkspaceModel }
  | { type: 'open'; surface: WorkspaceSurface; stackId?: string }
  | { type: 'ensure'; surface: WorkspaceSurface; stackId?: string }
  | { type: 'activate'; surfaceId: string }
  | { type: 'close'; surfaceId: string }
  | { type: 'updateSurface'; surfaceId: string; patch: Partial<WorkspaceSurface> }
  | {
      type: 'split';
      relativeSurfaceId: string;
      surface: WorkspaceSurface;
      direction: WorkspaceDirection;
    }
  | { type: 'move'; surfaceId: string; targetStackId: string }
  | { type: 'resize'; splitId: string; ratio: number }
  | { type: 'maximize'; surfaceId: string };

function reducer(model: WorkspaceModel, action: Action): WorkspaceModel {
  switch (action.type) {
    case 'replace':
      return action.model;
    case 'open':
      return openSurface(model, action.surface, action.stackId);
    case 'ensure':
      return ensureSurface(model, action.surface, action.stackId);
    case 'activate':
      return setActiveSurface(model, action.surfaceId);
    case 'close':
      return closeSurface(model, action.surfaceId);
    case 'updateSurface':
      return updateSurface(model, action.surfaceId, action.patch);
    case 'split':
      return splitWithSurface(model, action.relativeSurfaceId, action.surface, action.direction);
    case 'move':
      return moveSurface(model, action.surfaceId, action.targetStackId);
    case 'resize':
      return setSplitRatio(model, action.splitId, action.ratio);
    case 'maximize':
      return toggleMaximize(model, action.surfaceId);
  }
}

const WorkspaceContext = createContext<WorkspaceContextValue | null>(null);

const defaultSurface = (projectId: string): WorkspaceSurface => {
  const logicalKey = `project:${projectId}:overview`;
  return {
    id: logicalKey,
    viewId: `view:${logicalKey}`,
    logicalKey,
    type: 'overview',
    title: 'Overview',
    titleKey: 'nav.overview',
    closable: false,
    data: { projectId },
  };
};

export const WorkspaceProvider: React.FC<{
  projectId: string;
  initialLayout?: string;
  initialRevision?: number;
  saveLayout?: (layout: string, revision?: number) => Promise<unknown>;
  onSurfaceClosed?: (surface: WorkspaceSurface) => void | Promise<void>;
  children: React.ReactNode;
}> = ({ projectId, initialLayout, initialRevision, saveLayout, onSurfaceClosed, children }) => {
  const layoutService = useMemo(() => new WorkspaceLayoutService(projectId), [projectId]);
  const fallback = useMemo(() => createWorkspace(defaultSurface(projectId)), [projectId]);
  const initialPersisted = useMemo(() => {
    let loaded;
    if (!initialLayout) {
      loaded = layoutService.load(fallback);
    } else {
      try {
        loaded = layoutService.migrateAndNormalize(JSON.parse(initialLayout), fallback);
      } catch {
        loaded = layoutService.load(fallback);
      }
    }
    return selectFeatureLayout(loaded, COMPOSER_FLOW_ENABLED ? 'full' : 'core', fallback);
  }, [fallback, initialLayout, layoutService]);
  const revisionRef = useRef<number>(initialRevision || initialPersisted.revision || 1);
  const saveLayoutRef = useRef(saveLayout);
  saveLayoutRef.current = saveLayout;
  const remoteSaveChainRef = useRef<Promise<unknown>>(Promise.resolve());
  const latestEnvelopeRef = useRef<ReturnType<WorkspaceLayoutService['normalize']> | null>(null);
  const [presentation, setPresentation] = React.useState(initialPersisted.presentation);
  // Debounced snapshots avoid synchronous localStorage writes on every drag frame.
  const pendingLocalLayoutRef = useRef<{
    service: WorkspaceLayoutService;
    envelope: ReturnType<WorkspaceLayoutService['normalize']>;
  } | null>(null);
  const pendingRemoteSaveRef = useRef<(() => void) | null>(null);
  const lastPresentationKeyRef = useRef(
    `${initialPersisted.presentation.mode}:${initialPersisted.presentation.splitOrientation}`,
  );

  useEffect(() => {
    if (typeof initialRevision === 'number' && initialRevision > 0) {
      revisionRef.current = initialRevision;
    }
  }, [initialRevision]);

  const [model, dispatch] = useReducer(reducer, initialPersisted.model);

  // The reducer already initializes from the persisted layout of the first
  // render. Replacing the model for that same layout would discard surfaces
  // opened by children during that commit — for example the deep-linked
  // terminal surface applied by the route sync — and leave the URL and the
  // active tab out of sync. Replace only for layouts that arrive after
  // hydration (a later project reload pushing a new saved layout).
  const hydratedLayoutRef = useRef<string | undefined>(initialLayout);

  useEffect(() => {
    if (!initialLayout || hydratedLayoutRef.current === initialLayout) return;
    hydratedLayoutRef.current = initialLayout;
    dispatch({
      type: 'replace',
      model: initialPersisted.model,
    });
  }, [initialLayout, initialPersisted.model]);

  useEffect(() => {
    const flushOnPageHide = () => {
      const pending = pendingLocalLayoutRef.current;
      if (pending) {
        pending.service.save(pending.envelope);
        pendingLocalLayoutRef.current = null;
      }
      const remoteFlush = pendingRemoteSaveRef.current;
      if (remoteFlush) {
        pendingRemoteSaveRef.current = null;
        remoteFlush();
      }
    };
    window.addEventListener('pagehide', flushOnPageHide);
    return () => {
      window.removeEventListener('pagehide', flushOnPageHide);
      // Also preserve a pending edit when switching workspaces in the SPA.
      flushOnPageHide();
    };
  }, []);

  useEffect(() => {
    const envelope = layoutService.normalize({
      ...initialPersisted,
      revision: revisionRef.current,
      model,
      presentation,
      updatedAt: new Date().toISOString(),
    });
    latestEnvelopeRef.current = envelope;
    // Persist locally even without the remote writer. Drag/move can update
    // state every frame, so coalesce writes while flushing on pagehide.
    const pending = { service: layoutService, envelope };
    pendingLocalLayoutRef.current = pending;
    const presentationKey = `${presentation.mode}:${presentation.splitOrientation}`;
    const presentationChanged = presentationKey !== lastPresentationKeyRef.current;
    lastPresentationKeyRef.current = presentationKey;
    const localTimer = window.setTimeout(
      () => {
        layoutService.save(envelope);
        if (pendingLocalLayoutRef.current === pending) pendingLocalLayoutRef.current = null;
      },
      presentationChanged ? 0 : 200,
    );
    const remoteSave = saveLayoutRef.current;
    if (!remoteSave) return () => window.clearTimeout(localTimer);
    const saveEnvelope = async () => {
      try {
        const res = (await remoteSave(JSON.stringify(envelope), revisionRef.current)) as
          { revision?: number } | undefined;
        if (res && typeof res.revision === 'number') {
          revisionRef.current = res.revision;
        }
      } catch (error) {
        const currentRevision = (error as { payload?: { current_revision?: number } })?.payload
          ?.current_revision;
        if (typeof currentRevision !== 'number') return;
        revisionRef.current = currentRevision;
        try {
          const retried = (await remoteSave(
            JSON.stringify(latestEnvelopeRef.current ?? envelope),
            currentRevision,
          )) as { revision?: number } | undefined;
          if (retried && typeof retried.revision === 'number') {
            revisionRef.current = retried.revision;
          }
        } catch {
          // Retry failed; the next layout change retries again.
        }
      }
    };
    const triggerRemoteSave = () => {
      remoteSaveChainRef.current = remoteSaveChainRef.current
        .then(saveEnvelope, saveEnvelope)
        .catch(() => undefined);
    };
    if (presentationChanged) {
      pendingRemoteSaveRef.current = null;
      triggerRemoteSave();
      return () => window.clearTimeout(localTimer);
    }
    const remoteRunner = () => {
      if (pendingRemoteSaveRef.current === remoteRunner) pendingRemoteSaveRef.current = null;
      triggerRemoteSave();
    };
    pendingRemoteSaveRef.current = remoteRunner;
    const timer = window.setTimeout(remoteRunner, 500);
    return () => {
      window.clearTimeout(localTimer);
      window.clearTimeout(timer);
    };
  }, [layoutService, model, initialPersisted, presentation, projectId]);

  const persistence = useMemo<WorkspaceLayoutPersistence>(
    () => ({
      initialPresentation: initialPersisted.presentation,
      registerPresentation: setPresentation,
    }),
    [initialPersisted.presentation],
  );

  const value = useMemo<WorkspaceContextValue>(
    () => ({
      model,
      open: (surface, stackId) => {
        if (!COMPOSER_FLOW_ENABLED && isExperimentalWorkspaceSurfaceBlocked(surface)) return;
        dispatch({ type: 'open', surface, stackId });
      },
      ensure: (surface, stackId) => {
        if (!COMPOSER_FLOW_ENABLED && isExperimentalWorkspaceSurfaceBlocked(surface)) return;
        dispatch({ type: 'ensure', surface, stackId });
      },
      activate: (surfaceId) => dispatch({ type: 'activate', surfaceId }),
      replaceModel: (nextModel) => dispatch({ type: 'replace', model: nextModel }),
      close: (surfaceId) => {
        const surface = listSurfaces(model.root).find(
          (candidate) =>
            candidate.id === surfaceId ||
            candidate.viewId === surfaceId ||
            candidate.legacyId === surfaceId ||
            candidate.logicalKey === surfaceId,
        );
        if (surface && onSurfaceClosed)
          void Promise.resolve(onSurfaceClosed(surface)).catch(() => undefined);
        dispatch({ type: 'close', surfaceId });
      },
      updateSurface: (surfaceId, patch) => dispatch({ type: 'updateSurface', surfaceId, patch }),
      split: (relativeSurfaceId, surface, direction) => {
        if (!COMPOSER_FLOW_ENABLED && isExperimentalWorkspaceSurfaceBlocked(surface)) return;
        dispatch({ type: 'split', relativeSurfaceId, surface, direction });
      },
      move: (surfaceId, targetStackId) => dispatch({ type: 'move', surfaceId, targetStackId }),
      resize: (splitId, ratio) => dispatch({ type: 'resize', splitId, ratio }),
      maximize: (surfaceId) => dispatch({ type: 'maximize', surfaceId }),
      reset: () => dispatch({ type: 'replace', model: fallback }),
    }),
    [model, fallback, onSurfaceClosed],
  );

  return (
    <WorkspaceLayoutPersistenceContext.Provider value={persistence}>
      <WorkspaceContext.Provider value={value}>{children}</WorkspaceContext.Provider>
    </WorkspaceLayoutPersistenceContext.Provider>
  );
};

export function useWorkspace(): WorkspaceContextValue {
  const context = useContext(WorkspaceContext);
  if (!context) throw new Error('useWorkspace must be used inside WorkspaceProvider');
  return context;
}
