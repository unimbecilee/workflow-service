import { memo, useState, useEffect } from 'react'
import { EdgeProps, getBezierPath, EdgeLabelRenderer, BaseEdge } from 'reactflow'
import { Edit2, Trash2, Check, X } from 'lucide-react'

export const TransitionEdge = memo(({
  id,
  sourceX,
  sourceY,
  targetX,
  targetY,
  sourcePosition,
  targetPosition,
  data,
  markerEnd,
  selected,
}: EdgeProps) => {
  const [isEditing, setIsEditing] = useState(false)
  const [label, setLabel] = useState(data?.label || 'transition')

  // Sync local state with props when data.label changes
  useEffect(() => {
    setLabel(data?.label || 'transition')
  }, [data?.label])

  const [edgePath, labelX, labelY] = getBezierPath({
    sourceX,
    sourceY,
    sourcePosition,
    targetX,
    targetY,
    targetPosition,
  })

  const handleSave = () => {
    if (data?.onUpdate && label.trim()) {
      data.onUpdate(id, { ...data, label: label.trim() })
    }
    setIsEditing(false)
  }

  const handleDelete = () => {
    if (data?.onDelete && window.confirm(`Delete transition "${data?.label || 'transition'}"?`)) {
      data.onDelete(id)
    }
  }

  return (
    <>
      <BaseEdge 
        id={id} 
        path={edgePath} 
        markerEnd={markerEnd}
        style={{
          strokeWidth: selected ? 3 : 2,
          stroke: selected ? '#3b82f6' : '#b1b1b7',
        }}
      />
      <EdgeLabelRenderer>
        <div
          style={{
            position: 'absolute',
            transform: `translate(-50%, -50%) translate(${labelX}px,${labelY}px)`,
            pointerEvents: 'all',
          }}
          className="nodrag nopan"
        >
          {isEditing ? (
            <div className="bg-white px-2 py-2 rounded border-2 border-primary shadow-lg">
              <div className="flex flex-col gap-2 min-w-[150px]">
                <input
                  type="text"
                  value={label}
                  onChange={(e) => setLabel(e.target.value)}
                  className="px-2 py-1 text-xs border rounded"
                  placeholder="Transition name"
                  autoFocus
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') handleSave()
                    if (e.key === 'Escape') setIsEditing(false)
                  }}
                />
                <div className="flex gap-1">
                  <button
                    onClick={handleSave}
                    className="flex-1 px-2 py-1 bg-green-500 text-white rounded text-xs hover:bg-green-600"
                  >
                    <Check className="w-3 h-3 mx-auto" />
                  </button>
                  <button
                    onClick={() => setIsEditing(false)}
                    className="flex-1 px-2 py-1 bg-gray-300 rounded text-xs hover:bg-gray-400"
                  >
                    <X className="w-3 h-3 mx-auto" />
                  </button>
                </div>
              </div>
            </div>
          ) : (
            <div className="bg-white px-2 py-1 rounded border border-gray-300 text-xs font-medium shadow-sm group relative">
              <span>{data?.label || 'transition'}</span>
              <div className="absolute -top-1 -right-1 flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                <button
                  onClick={() => setIsEditing(true)}
                  className="p-1 bg-white hover:bg-gray-200 rounded border border-gray-300 shadow-sm"
                  title="Edit transition"
                >
                  <Edit2 className="w-3 h-3" />
                </button>
                <button
                  onClick={handleDelete}
                  className="p-1 bg-white hover:bg-red-100 rounded border border-gray-300 shadow-sm"
                  title="Delete transition"
                >
                  <Trash2 className="w-3 h-3 text-red-600" />
                </button>
              </div>
            </div>
          )}
        </div>
      </EdgeLabelRenderer>
    </>
  )
})

TransitionEdge.displayName = 'TransitionEdge'
