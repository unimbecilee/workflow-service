import { memo, useState, useEffect } from 'react'
import { Handle, Position, NodeProps } from 'reactflow'
import { Edit2, Trash2, Check, X } from 'lucide-react'
import { cn } from '@/lib/utils'

export const PlaceNode = memo(({ data, selected, id }: NodeProps) => {
  const [isEditing, setIsEditing] = useState(false)
  const [label, setLabel] = useState(data.label || '')
  const isInitial = data.type === 'initial'
  const isFinal = data.type === 'final'

  // Sync local state with props when data.label changes
  useEffect(() => {
    setLabel(data.label || '')
  }, [data.label])

  const handleSave = () => {
    if (data.onUpdate && label.trim()) {
      data.onUpdate(id, { ...data, label: label.trim() })
    }
    setIsEditing(false)
  }

  const handleDelete = () => {
    if (data.onDelete && window.confirm(`Delete state "${data.label}"?`)) {
      data.onDelete(id)
    }
  }

  return (
    <div
      className={cn(
        'px-4 py-2 shadow-md rounded-lg border-2 bg-white min-w-[150px] relative group',
        selected ? 'border-primary' : 'border-gray-300',
        isInitial && 'border-green-500 bg-green-50',
        isFinal && 'border-red-500 bg-red-50'
      )}
    >
      <Handle
        type="target"
        position={Position.Top}
        className="w-3 h-3 !bg-gray-400"
      />
      
      <div className="flex flex-col">
        <div className="flex items-center justify-between mb-1">
          <span className="text-xs font-semibold text-gray-500 uppercase">
            {isInitial ? 'Initial' : isFinal ? 'Final' : 'State'}
          </span>
          {!isEditing && (
            <div className="flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
              <button
                onClick={() => setIsEditing(true)}
                className="p-1 hover:bg-gray-200 rounded"
                title="Edit state"
              >
                <Edit2 className="w-3 h-3" />
              </button>
              <button
                onClick={handleDelete}
                className="p-1 hover:bg-red-100 rounded"
                title="Delete state"
              >
                <Trash2 className="w-3 h-3 text-red-600" />
              </button>
            </div>
          )}
        </div>
        
        {isEditing ? (
          <div className="flex flex-col gap-2">
            <input
              type="text"
              value={label}
              onChange={(e) => setLabel(e.target.value)}
              className="px-2 py-1 text-sm border rounded"
              placeholder="State name"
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
        ) : (
          <>
            <div className="font-bold text-sm">{data.label}</div>
            {data.description && (
              <div className="text-xs text-gray-500 mt-1">{data.description}</div>
            )}
          </>
        )}
      </div>

      <Handle
        type="source"
        position={Position.Bottom}
        className="w-3 h-3 !bg-gray-400"
      />
    </div>
  )
})

PlaceNode.displayName = 'PlaceNode'
