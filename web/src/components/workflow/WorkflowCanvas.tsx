import { useCallback } from 'react'
import ReactFlow, {
  Node,
  Edge,
  addEdge,
  Connection,
  useNodesState,
  useEdgesState,
  Controls,
  Background,
  BackgroundVariant,
  MiniMap,
} from 'reactflow'
import 'reactflow/dist/style.css'
import { PlaceNode } from './PlaceNode'
import { TransitionEdge } from './TransitionEdge'

const nodeTypes = {
  place: PlaceNode,
}

const edgeTypes = {
  transition: TransitionEdge,
}

interface WorkflowCanvasProps {
  initialNodes?: Node[]
  initialEdges?: Edge[]
  onNodesChange?: (nodes: Node[]) => void
  onEdgesChange?: (edges: Edge[]) => void
  onUpdateEdge?: (edgeId: string, newData: any) => void
  onDeleteEdge?: (edgeId: string) => void
  onUpdateNode?: (nodeId: string, newData: any) => void
  onDeleteNode?: (nodeId: string) => void
}

export function WorkflowCanvas({
  initialNodes = [],
  initialEdges = [],
  onNodesChange,
  onEdgesChange,
  onUpdateEdge,
  onDeleteEdge,
  onUpdateNode,
  onDeleteNode,
}: WorkflowCanvasProps) {
  const [nodes, setNodes, handleNodesChange] = useNodesState(
    initialNodes.map(node => ({
      ...node,
      data: {
        ...node.data,
        onUpdate: (nodeId: string, newData: any) => {
          setNodes((nds) =>
            nds.map((n) => (n.id === nodeId ? { ...n, data: newData } : n))
          )
          if (onUpdateNode) onUpdateNode(nodeId, newData)
        },
        onDelete: (nodeId: string) => {
          setNodes((nds) => nds.filter((n) => n.id !== nodeId))
          setEdges((eds) => eds.filter((e) => e.source !== nodeId && e.target !== nodeId))
          if (onDeleteNode) onDeleteNode(nodeId)
        },
      },
    }))
  )
  
  const [edges, setEdges, handleEdgesChange] = useEdgesState(
    initialEdges.map(edge => ({
      ...edge,
      data: {
        ...edge.data,
        onUpdate: (edgeId: string, newData: any) => {
          setEdges((eds) =>
            eds.map((e) => (e.id === edgeId ? { ...e, data: newData } : e))
          )
          if (onUpdateEdge) onUpdateEdge(edgeId, newData)
        },
        onDelete: (edgeId: string) => {
          setEdges((eds) => eds.filter((e) => e.id !== edgeId))
          if (onDeleteEdge) onDeleteEdge(edgeId)
        },
      },
    }))
  )

  const onConnect = useCallback(
    (params: Connection) => {
      const newEdge = {
        ...params,
        type: 'transition',
        animated: true,
        label: 'transition',
        data: {
          label: 'transition',
          onUpdate: (edgeId: string, newData: any) => {
            setEdges((eds) =>
              eds.map((e) => (e.id === edgeId ? { ...e, data: newData } : e))
            )
            if (onUpdateEdge) onUpdateEdge(edgeId, newData)
          },
          onDelete: (edgeId: string) => {
            setEdges((eds) => eds.filter((e) => e.id !== edgeId))
            if (onDeleteEdge) onDeleteEdge(edgeId)
          },
        }
      }
      setEdges((eds) => addEdge(newEdge, eds))
    },
    [setEdges, onUpdateEdge, onDeleteEdge]
  )

  return (
    <div className="w-full h-full">
      <ReactFlow
        nodes={nodes}
        edges={edges}
        onNodesChange={handleNodesChange}
        onEdgesChange={handleEdgesChange}
        onConnect={onConnect}
        nodeTypes={nodeTypes}
        edgeTypes={edgeTypes}
        fitView
        attributionPosition="bottom-left"
      >
        <Controls />
        <MiniMap />
        <Background variant={BackgroundVariant.Dots} gap={12} size={1} />
      </ReactFlow>
    </div>
  )
}
