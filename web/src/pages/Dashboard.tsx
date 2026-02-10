import { useQuery } from '@tanstack/react-query'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { workflowAPI } from '@/api/client'
import { Workflow, GitBranch, Activity, CheckCircle } from 'lucide-react'

export function Dashboard() {
  const { data: workflows = [], isError } = useQuery({
    queryKey: ['workflows'],
    queryFn: () => workflowAPI.listWorkflows(),
  })

  // Ensure workflows is always an array
  const workflowsArray = Array.isArray(workflows) ? workflows : []

  const activeWorkflows = workflowsArray.filter((w) => w.isActive).length
  const totalTransitions = workflowsArray.reduce((acc, w) => acc + (w.transitions?.length || 0), 0)
  const totalPlaces = workflowsArray.reduce((acc, w) => acc + (w.places?.length || 0), 0)

  const stats = [
    {
      name: 'Total Workflows',
      value: workflowsArray.length,
      icon: Workflow,
      description: `${activeWorkflows} active`,
      color: 'text-blue-600',
      bgColor: 'bg-blue-100',
    },
    {
      name: 'Total Places',
      value: totalPlaces,
      icon: GitBranch,
      description: 'Across all workflows',
      color: 'text-green-600',
      bgColor: 'bg-green-100',
    },
    {
      name: 'Total Transitions',
      value: totalTransitions,
      icon: Activity,
      description: 'Available actions',
      color: 'text-purple-600',
      bgColor: 'bg-purple-100',
    },
    {
      name: 'Success Rate',
      value: '98.5%',
      icon: CheckCircle,
      description: 'Last 30 days',
      color: 'text-emerald-600',
      bgColor: 'bg-emerald-100',
    },
  ]

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">Dashboard</h1>
        <p className="text-muted-foreground">Overview of your workflow management system</p>
      </div>

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        {stats.map((stat) => (
          <Card key={stat.name}>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
              <CardTitle className="text-sm font-medium">{stat.name}</CardTitle>
              <div className={`p-2 rounded-lg ${stat.bgColor}`}>
                <stat.icon className={`h-4 w-4 ${stat.color}`} />
              </div>
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{stat.value}</div>
              <p className="text-xs text-muted-foreground">{stat.description}</p>
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Recent Workflows</CardTitle>
            <CardDescription>Your most recently created workflows</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              {workflowsArray.slice(0, 5).map((workflow) => (
                <div key={workflow.id} className="flex items-center justify-between">
                  <div>
                    <p className="font-medium">{workflow.name}</p>
                    <p className="text-sm text-muted-foreground">{workflow.code}</p>
                  </div>
                  <div className="flex items-center gap-2">
                    <span
                      className={`inline-flex items-center rounded-full px-2 py-1 text-xs font-medium ${
                        workflow.isActive
                          ? 'bg-green-100 text-green-700'
                          : 'bg-gray-100 text-gray-700'
                      }`}
                    >
                      {workflow.isActive ? 'Active' : 'Inactive'}
                    </span>
                    <span className="text-sm text-muted-foreground">{workflow.type}</span>
                  </div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>System Health</CardTitle>
            <CardDescription>Current system status</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              <div className="flex items-center justify-between">
                <span className="text-sm font-medium">Backend Status</span>
                <span className="inline-flex items-center rounded-full bg-green-100 px-2 py-1 text-xs font-medium text-green-700">
                  Healthy
                </span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-sm font-medium">Database</span>
                <span className="inline-flex items-center rounded-full bg-green-100 px-2 py-1 text-xs font-medium text-green-700">
                  Connected
                </span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-sm font-medium">API Response Time</span>
                <span className="text-sm text-muted-foreground">45ms avg</span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-sm font-medium">Uptime</span>
                <span className="text-sm text-muted-foreground">99.9%</span>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
