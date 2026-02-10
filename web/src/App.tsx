import { Routes, Route, Navigate } from 'react-router-dom'
import { Layout } from './components/layout/Layout'
import { WorkflowList } from './pages/WorkflowList'
import { WorkflowDesigner } from './pages/WorkflowDesigner'
import { WorkflowExecution } from './pages/WorkflowExecution'
import { Dashboard } from './pages/Dashboard'
import { Toaster } from './components/ui/toaster'

function App() {
  return (
    <>
      <Layout>
        <Routes>
          <Route path="/" element={<Navigate to="/dashboard" replace />} />
          <Route path="/dashboard" element={<Dashboard />} />
          <Route path="/workflows" element={<WorkflowList />} />
          <Route path="/workflows/new" element={<WorkflowDesigner />} />
          <Route path="/workflows/:id" element={<WorkflowDesigner />} />
          <Route path="/execution" element={<WorkflowExecution />} />
        </Routes>
      </Layout>
      <Toaster />
    </>
  )
}

export default App
