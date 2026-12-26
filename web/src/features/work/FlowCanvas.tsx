import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  Background,
  Controls,
  MiniMap,
  ReactFlow,
  applyNodeChanges,
  type Connection,
  type Edge,
  type Node,
  type OnNodesChange,
  type ReactFlowInstance,
  type XYPosition,
} from '@xyflow/react';
import '@xyflow/react/dist/style.css';
import { useTranslation } from 'react-i18next';
import { executionWaves, flowGraphSignature, type FlowDraftModel } from './flowModel';
import { FlowTaskNode, type FlowTaskNodeData } from './FlowTaskNode';
import styles from './FlowCanvas.module.scss';
import { asArray } from '../../lib/safeArray';

const NODE_WIDTH = 190;
const NODE_HEIGHT = 122;
const COLUMN_GAP = 90;
const ROW_GAP = 24;
type FlowNode = Node<FlowTaskNodeData, 'task'>;
const nodeTypes = { task: FlowTaskNode };

function initialPositions(flow: FlowDraftModel): Record<string, XYPosition> {
  const positions: Record<string, XYPosition> = {};
  executionWaves(flow).forEach((wave, column) =>
    wave.forEach((id, row) => {
      positions[id] = { x: column * (NODE_WIDTH + COLUMN_GAP), y: row * (NODE_HEIGHT + ROW_GAP) };
    }),
  );
  return positions;
}

export const FlowCanvas = ({
  flow,
  selectedId,
  onSelect,
  onConnect,
}: {
  flow: FlowDraftModel;
  selectedId?: string;
  onSelect: (stepId: string) => void;
  onConnect?: (from: string, to: string) => void;
}) => {
  const { t } = useTranslation();
  const [nodes, setNodes] = useState<FlowNode[]>([]);
  const [edges, setEdges] = useState<Edge[]>([]);
  /** The graph is only usable after it reports that it opened. */
  const [ready, setReady] = useState(false);
  const [invalid, setInvalid] = useState(false);
  const graphSignature = useMemo(() => flowGraphSignature(flow), [flow]);
  const flowRef = useRef(flow);
  flowRef.current = flow;
  const selectedIdRef = useRef(selectedId);
  selectedIdRef.current = selectedId;
  const reactFlowRef = useRef<ReactFlowInstance<FlowNode> | null>(null);
  const fitForSignatureRef = useRef<string | null>(null);
  const stepById = useMemo(
    () => new Map((flow.steps || []).map((step) => [step.id, step])),
    [flow.steps],
  );

  useEffect(() => {
    const nextFlow = flowRef.current;
    const selected = selectedIdRef.current;
    try {
      const positions = initialPositions(nextFlow);
      setNodes((current) => {
        const byId = new Map(current.map((node) => [node.id, node]));
        return (nextFlow.steps || []).map((step) => {
          const existing = byId.get(step.id);
          return {
            id: step.id,
            type: 'task' as const,
            position: existing?.position || positions[step.id] || { x: 0, y: 0 },
            data: { step, selected: step.id === selected },
          };
        });
      });
      setEdges(
        (nextFlow.steps || []).flatMap((step) =>
          (step.dependencies || []).map((from) => ({
            id: `${from}-${step.id}`,
            source: from,
            target: step.id,
            type: 'smoothstep',
            animated: step.status === 'EXECUTING',
          })),
        ),
      );
      setInvalid(false);
      fitForSignatureRef.current = graphSignature;
    } catch {
      // The editor already says which step breaks the plan.
      setInvalid(true);
      setNodes([]);
      setEdges([]);
    }
  }, [graphSignature]);

  useEffect(() => {
    setNodes((current) => {
      let changed = false;
      const next = current.map((node) => {
        const selected = node.id === selectedId;
        if (node.data.selected === selected) return node;
        changed = true;
        return { ...node, data: { ...node.data, selected } };
      });
      return changed ? next : current;
    });
  }, [selectedId]);

  useEffect(() => {
    const instance = reactFlowRef.current;
    if (!ready || !instance || !fitForSignatureRef.current) return;
    if (nodes.length === 0 || !nodes.every((node) => node.measured)) return;
    fitForSignatureRef.current = null;
    // The graph learns the measured sizes after this render.
    window.requestAnimationFrame(() => void instance.fitView({ padding: 0.2 }));
  }, [nodes, ready]);

  const onNodesChange = useCallback<OnNodesChange<FlowNode>>((changes) => {
    setNodes((current) => applyNodeChanges(changes, current));
  }, []);
  const handleConnect = useCallback(
    (connection: Connection) => {
      if (!connection.source || !connection.target || connection.source === connection.target)
        return;
      onConnect?.(connection.source, connection.target);
    },
    [onConnect],
  );
  const onInit = useCallback((instance: ReactFlowInstance<FlowNode>) => {
    reactFlowRef.current = instance;
    setReady(true);
  }, []);

  if (invalid) return null;

  return (
    <section className={styles.canvas} aria-label={t('flow.graph.label')}>
      <div className={styles.summary} role="status">
        <span>
          {t('flow.graph.summary', {
            nodes: nodes.length,
            edges: edges.length,
          })}
        </span>
        <span>{t('flow.graph.hint')}</span>
      </div>
      <div className={styles.viewport}>
        <ReactFlow
          nodes={nodes}
          edges={edges}
          nodeTypes={nodeTypes}
          onNodesChange={onNodesChange}
          onConnect={handleConnect}
          onInit={onInit}
          onNodeClick={(_, node) => onSelect(node.id)}
          nodesDraggable
          nodesConnectable={Boolean(onConnect)}
          deleteKeyCode={null}
          aria-label={t('flow.graph.label')}
        >
          <Background gap={20} size={1} />
          <Controls showInteractive={false} />
          <MiniMap
            nodeColor={(node) =>
              node.id === selectedId ? 'var(--nx-accent)' : 'var(--nx-border-strong)'
            }
          />
        </ReactFlow>
      </div>
      <span className={styles.visuallyHidden}>
        {Array.from(stepById.values())
          .map((step) => `${step.title}: ${asArray<string>(step.dependencies).join(', ')}`)
          .join('. ')}
      </span>
    </section>
  );
};
