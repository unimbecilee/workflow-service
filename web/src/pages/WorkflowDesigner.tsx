import { useState, useCallback, useEffect } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Node, Edge } from 'reactflow'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Save, Play, Plus } from 'lucide-react'
import { WorkflowCanvas } from '@/components/workflow/WorkflowCanvas'
import { workflowAPI } from '@/api/client'
import { useToast } from '@/hooks/use-toast'
import type { CreateWorkflowRequest } from '@/types/workflow'

export function WorkflowDesigner() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { toast } = useToast()
  const queryClient = useQueryClient()
  
  const [workflowCode, setWorkflowCode] = useState('')
  const [workflowName, setWorkflowName] = useState('')
  const [workflowType, setWorkflowType] = useState<'state_machine' | 'workflow'>('state_machine')
  const [initialPlace, setInitialPlace] = useState('draft')
  const [description, setDescription] = useState('')
  const [nodes, setNodes] = useState<Node[]>([])
  const [edges, setEdges] = useState<Edge[]>([])

  const { data: workflowData, isLoading } = useQuery({
    queryKey: ['workflow', id],
    queryFn: () => workflowAPI.getWorkflow(id!),
    enabled: !!id,
    refetchOnMount: 'always',
    refetchOnWindowFocus: true,
  })

  const createMutation = useMutation({
    mutationFn: (data: CreateWorkflowRequest) => workflowAPI.createWorkflow(data),
    onSuccess: () => {
      toast({
        title: 'Success',
        description: 'Workflow created successfully',
      })
      navigate('/workflows')
    },
    onError: (error: any) => {
      toast({
        title: 'Error',
        description: error.message || 'Failed to create workflow',
        variant: 'destructive',
      })
    },
  })

  const handleSave = useCallback(async () => {
    if (!workflowCode || !workflowName || !initialPlace) {
      toast({
        title: 'Validation Error',
        description: 'Please fill in all required fields',
        variant: 'destructive',
      })
      return
    }

    if (nodes.length === 0) {
      toast({
        title: 'Validation Error',
        description: 'Please add at least one state to the workflow',
        variant: 'destructive',
      })
      return
    }

    try {
      if (id) {
        // EDIT MODE: Update existing workflow
        console.log('📝 Updating workflow:', { id, workflowName, description })
        const result = await workflowAPI.updateWorkflow(id, {
          name: workflowName,
          description,
        })
        console.log('✅ Update response:', result)

        toast({
          title: 'Success',
          description: `Workflow "${workflowName}" updated successfully`,
        })

        // Force full page reload to ensure fresh data
        setTimeout(() => {
          console.log('🔄 Reloading page...')
          window.location.href = '/workflows'
        }, 1000)
      } else {
        // CREATE MODE: Create new workflow
        const workflow = await workflowAPI.createWorkflow({
          code: workflowCode,
          name: workflowName,
          type: workflowType,
          initialPlace,
          description,
        })

        // Add all places (states)
        console.log('📍 Nodes to save:', nodes)
        for (const node of nodes) {
          const placeCode = node.data.label.toLowerCase().replace(/\s+/g, '_')
          console.log('📌 Adding place:', { nodeId: node.id, label: node.data.label, code: placeCode })
          await workflowAPI.addPlace({
            workflowCode: workflow.code,
            code: placeCode,
            name: node.data.label,
            type: node.data.type || 'intermediate',
          })
          console.log('✅ Place added:', placeCode)
        }

        // Add all transitions
        console.log('📊 Edges to save:', edges)
        for (const edge of edges) {
          const sourceNode = nodes.find(n => n.id === edge.source)
          const targetNode = nodes.find(n => n.id === edge.target)
          
          console.log('🔗 Processing edge:', { 
            edgeId: edge.id, 
            source: edge.source, 
            target: edge.target,
            sourceNode: sourceNode?.data.label,
            targetNode: targetNode?.data.label
          })
          
          if (sourceNode && targetNode) {
            const transitionData = {
              workflowCode: workflow.code,
              code: edge.data?.label?.toLowerCase().replace(/\s+/g, '_') || `transition_${Date.now()}`,
              name: edge.data?.label || 'Transition',
              fromPlaces: [sourceNode.data.label.toLowerCase().replace(/\s+/g, '_')],
              toPlace: targetNode.data.label.toLowerCase().replace(/\s+/g, '_'),
            }
            console.log('📤 Sending transition:', transitionData)
            await workflowAPI.addTransition(transitionData)
            console.log('✅ Transition saved:', transitionData.code)
          } else {
            console.warn('⚠️ Missing nodes for edge:', edge.id)
          }
        }

        // Invalidate cache to refresh workflow list
        await queryClient.invalidateQueries({ queryKey: ['workflows'] })

        toast({
          title: 'Success',
          description: `Workflow "${workflowName}" created with ${nodes.length} states and ${edges.length} transitions`,
        })
      }

      navigate('/workflows')
    } catch (error: any) {
      toast({
        title: 'Error',
        description: error.message || 'Failed to save workflow',
        variant: 'destructive',
      })
    }
  }, [id, workflowCode, workflowName, workflowType, initialPlace, description, nodes, edges, toast, navigate])

  const handleUpdateNode = useCallback((nodeId: string, newData: any) => {
    setNodes((currentNodes) => 
      currentNodes.map(node => 
        node.id === nodeId ? { ...node, data: newData } : node
      )
    )
  }, [])

  const handleDeleteNode = useCallback((nodeId: string) => {
    setNodes((currentNodes) => currentNodes.filter(node => node.id !== nodeId))
    setEdges((currentEdges) => currentEdges.filter(edge => edge.source !== nodeId && edge.target !== nodeId))
  }, [])

  const handleUpdateEdge = useCallback((edgeId: string, newData: any) => {
    setEdges((currentEdges) => 
      currentEdges.map(edge => 
        edge.id === edgeId ? { ...edge, data: newData } : edge
      )
    )
  }, [])

  const handleDeleteEdge = useCallback((edgeId: string) => {
    setEdges((currentEdges) => currentEdges.filter(edge => edge.id !== edgeId))
  }, [])

  const handleAddPlace = useCallback(() => {
    setNodes((currentNodes) => {
      const newNode: Node = {
        id: `state-${Date.now()}`,
        type: 'place',
        position: { x: 250, y: 100 + currentNodes.length * 100 },
        data: { 
          label: `State ${currentNodes.length + 1}`,
          type: currentNodes.length === 0 ? 'initial' : 'intermediate',
          onUpdate: handleUpdateNode,
          onDelete: handleDeleteNode,
        },
      }
      return [...currentNodes, newNode]
    })
  }, [handleUpdateNode, handleDeleteNode])

  // Load workflow data when editing
  useEffect(() => {
    if (workflowData && id) {
      // Populate form fields
      setWorkflowCode(workflowData.code)
      setWorkflowName(workflowData.name)
      setWorkflowType(workflowData.type as 'state_machine' | 'workflow')
      setInitialPlace(workflowData.initialPlace || 'draft')
      setDescription(workflowData.description || '')
      
      // Convert places to React Flow nodes
      if (workflowData.places && workflowData.places.length > 0) {
        const flowNodes: Node[] = workflowData.places.map((place: any, index: number) => ({
          id: `place-${place.code}`,
          type: 'place',
          position: { x: 250, y: 100 + index * 150 },
          data: {
            label: place.name,
            type: place.type,
            onUpdate: handleUpdateNode,
            onDelete: handleDeleteNode,
          },
        }))
        setNodes(flowNodes)
      }
      
      // Convert transitions to React Flow edges
      if (workflowData.transitions && workflowData.transitions.length > 0) {
        const flowEdges: Edge[] = workflowData.transitions
          .filter((transition: any) => {
            const fromPlaces = transition.fromPlaces || transition.from_places
            const toPlace = transition.toPlace || transition.to_place
            return fromPlaces && fromPlaces.length > 0 && toPlace
          })
          .map((transition: any) => {
            const fromPlaces = transition.fromPlaces || transition.from_places
            const toPlace = transition.toPlace || transition.to_place
            return {
              id: `edge-${transition.code}`,
              source: `place-${fromPlaces[0]}`,
              target: `place-${toPlace}`,
              type: 'transition',
              animated: true,
              label: transition.name,
              data: {
                label: transition.name,
                onUpdate: handleUpdateEdge,
                onDelete: handleDeleteEdge,
              },
            }
          })
        setEdges(flowEdges)
      }
    }
  }, [workflowData, id, handleUpdateNode, handleDeleteNode, handleUpdateEdge, handleDeleteEdge])

  if (isLoading) {
    return <div className="flex items-center justify-center h-screen">Loading...</div>
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            {id ? 'Edit Workflow' : 'New Workflow'}
          </h1>
          <p className="text-muted-foreground">Design your workflow visually</p>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" onClick={handleAddPlace}>
            <Plus className="mr-2 h-4 w-4" />
            Add State
          </Button>
          <Button variant="outline">
            <Play className="mr-2 h-4 w-4" />
            Test
          </Button>
          <Button onClick={handleSave} disabled={createMutation.isPending}>
            <Save className="mr-2 h-4 w-4" />
            {createMutation.isPending ? 'Saving...' : 'Save'}
          </Button>
        </div>
      </div>

      <div className="grid gap-6 lg:grid-cols-4">
        <div className="lg:col-span-1 space-y-4">
          <Card>
            <CardHeader>
              <CardTitle>Workflow Properties</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label htmlFor="code">Code *</Label>
                <Input
                  id="code"
                  value={workflowCode}
                  onChange={(e) => setWorkflowCode(e.target.value)}
                  placeholder="e.g., order_fulfillment"
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="name">Name *</Label>
                <Input
                  id="name"
                  value={workflowName}
                  onChange={(e) => setWorkflowName(e.target.value)}
                  placeholder="Enter workflow name"
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="type">Type *</Label>
                <Select value={workflowType} onValueChange={(value: any) => setWorkflowType(value)}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="state_machine">State Machine</SelectItem>
                    <SelectItem value="workflow">Workflow</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-2">
                <Label htmlFor="initialPlace">Initial Place *</Label>
                <Input
                  id="initialPlace"
                  value={initialPlace}
                  onChange={(e) => setInitialPlace(e.target.value)}
                  placeholder="e.g., draft"
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="description">Description</Label>
                <Input
                  id="description"
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                  placeholder="Optional description"
                />
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Statistics</CardTitle>
            </CardHeader>
            <CardContent className="space-y-2">
              <div className="flex justify-between text-sm">
                <span className="text-muted-foreground">States:</span>
                <span className="font-medium">{nodes.length}</span>
              </div>
              <div className="flex justify-between text-sm">
                <span className="text-muted-foreground">Transitions:</span>
                <span className="font-medium">{edges.length}</span>
              </div>
            </CardContent>
          </Card>
        </div>

        <div className="lg:col-span-3">
          <Card className="h-[700px]">
            <CardContent className="h-full p-0">
              <WorkflowCanvas
                key={`canvas-${nodes.length}`}
                initialNodes={nodes}
                initialEdges={edges}
                onNodesChange={setNodes}
                onEdgesChange={setEdges}
                onUpdateNode={handleUpdateNode}
                onDeleteNode={handleDeleteNode}
                onUpdateEdge={handleUpdateEdge}
                onDeleteEdge={handleDeleteEdge}
              />
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  )
}
