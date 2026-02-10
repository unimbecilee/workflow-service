import { useState } from 'react'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Play, History } from 'lucide-react'

export function WorkflowExecution() {
  const [subjectType, setSubjectType] = useState('')
  const [subjectId, setSubjectId] = useState('')

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">Workflow Execution</h1>
        <p className="text-muted-foreground">Execute transitions and monitor workflow instances</p>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Execute Transition</CardTitle>
            <CardDescription>Apply a transition to a subject</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div>
              <label className="text-sm font-medium">Workflow</label>
              <select className="w-full mt-1 rounded-md border border-input bg-background px-3 py-2 text-sm">
                <option value="">Select a workflow</option>
              </select>
            </div>
            <div>
              <label className="text-sm font-medium">Subject Type</label>
              <input
                type="text"
                value={subjectType}
                onChange={(e) => setSubjectType(e.target.value)}
                className="w-full mt-1 rounded-md border border-input bg-background px-3 py-2 text-sm"
                placeholder="e.g., order, application"
              />
            </div>
            <div>
              <label className="text-sm font-medium">Subject ID</label>
              <input
                type="text"
                value={subjectId}
                onChange={(e) => setSubjectId(e.target.value)}
                className="w-full mt-1 rounded-md border border-input bg-background px-3 py-2 text-sm"
                placeholder="e.g., 12345"
              />
            </div>
            <div>
              <label className="text-sm font-medium">Transition</label>
              <select className="w-full mt-1 rounded-md border border-input bg-background px-3 py-2 text-sm">
                <option value="">Select a transition</option>
              </select>
            </div>
            <Button className="w-full">
              <Play className="mr-2 h-4 w-4" />
              Execute Transition
            </Button>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Current State</CardTitle>
            <CardDescription>View the current marking of a subject</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="text-center py-8 text-muted-foreground">
              <p>Enter subject details to view current state</p>
            </div>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>
            <div className="flex items-center">
              <History className="mr-2 h-5 w-5" />
              Transition History
            </div>
          </CardTitle>
          <CardDescription>View the history of transitions for a subject</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="text-center py-8 text-muted-foreground">
            <p>No history to display</p>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
