import axios, { AxiosInstance } from 'axios'
import type {
  Workflow,
  Place,
  Transition,
  Guard,
  Marking,
  TransitionLog,
  CreateWorkflowRequest,
  CreatePlaceRequest,
  CreateTransitionRequest,
  CreateGuardRequest,
  ApplyTransitionRequest,
  GetEnabledTransitionsRequest,
  EnabledTransition,
} from '../types/workflow'

class WorkflowAPIClient {
  private client: AxiosInstance

  constructor(baseURL: string = 'http://localhost:8081') {
    this.client = axios.create({
      baseURL,
      headers: {
        'Content-Type': 'application/json',
      },
    })
    
    // Add response interceptor to handle errors
    this.client.interceptors.response.use(
      (response) => response,
      (error) => {
        if (error.response) {
          // Server responded with error status
          const message = error.response.data?.error || error.response.data?.message || error.message
          throw new Error(message)
        }
        throw error
      }
    )
  }

  // Workflow Management
  async createWorkflow(data: CreateWorkflowRequest): Promise<Workflow> {
    const response = await this.client.post('/api/workflows', data)
    return response.data
  }

  async getWorkflow(code: string): Promise<Workflow> {
    const response = await this.client.get(`/api/workflows/${code}`)
    return response.data
  }

  async listWorkflows(): Promise<Workflow[]> {
    const response = await this.client.get('/api/workflows')
    return response.data
  }

  async updateWorkflow(code: string, data: Partial<CreateWorkflowRequest>): Promise<Workflow> {
    const response = await this.client.put(`/api/workflows/${code}`, data)
    return response.data
  }

  async deleteWorkflow(code: string): Promise<void> {
    await this.client.delete(`/api/workflows/${code}`)
  }

  // Place Management
  async addPlace(data: CreatePlaceRequest): Promise<Place> {
    const response = await this.client.post('/api/places', data)
    return response.data
  }

  async updatePlace(workflowCode: string, placeCode: string, data: Partial<CreatePlaceRequest>): Promise<Place> {
    const response = await this.client.put(`/api/workflows/${workflowCode}/places/${placeCode}`, data)
    return response.data
  }

  async deletePlace(workflowCode: string, placeCode: string): Promise<void> {
    await this.client.delete(`/api/workflows/${workflowCode}/places/${placeCode}`)
  }

  // Transition Management
  async addTransition(data: CreateTransitionRequest): Promise<Transition> {
    const response = await this.client.post('/api/transitions', data)
    return response.data
  }

  async updateTransition(
    workflowCode: string,
    transitionCode: string,
    data: Partial<CreateTransitionRequest>
  ): Promise<Transition> {
    const response = await this.client.put(`/api/workflows/${workflowCode}/transitions/${transitionCode}`, data)
    return response.data
  }

  async deleteTransition(workflowCode: string, transitionCode: string): Promise<void> {
    await this.client.delete(`/api/workflows/${workflowCode}/transitions/${transitionCode}`)
  }

  // Guard Management
  async addGuard(data: CreateGuardRequest): Promise<Guard> {
    const response = await this.client.post('/api/guards', data)
    return response.data
  }

  async deleteGuard(workflowCode: string, transitionCode: string, guardId: string): Promise<void> {
    await this.client.delete(`/api/workflows/${workflowCode}/transitions/${transitionCode}/guards/${guardId}`)
  }

  // Runtime Execution
  async applyTransition(data: ApplyTransitionRequest): Promise<Marking> {
    const response = await this.client.post('/api/execution/apply', data)
    return response.data
  }

  async canTransition(data: ApplyTransitionRequest): Promise<{ allowed: boolean; reason?: string }> {
    const response = await this.client.post('/api/execution/can', data)
    return response.data
  }

  async getMarking(workflowCode: string, subjectType: string, subjectId: string): Promise<Marking> {
    const response = await this.client.get(`/api/execution/marking`, {
      params: { workflowCode, subjectType, subjectId },
    })
    return response.data
  }

  async getEnabledTransitions(data: GetEnabledTransitionsRequest): Promise<EnabledTransition[]> {
    const response = await this.client.post('/api/execution/enabled-transitions', data)
    return response.data
  }

  async getTransitionHistory(workflowCode: string, subjectType: string, subjectId: string): Promise<TransitionLog[]> {
    const response = await this.client.get(`/api/execution/history`, {
      params: { workflowCode, subjectType, subjectId },
    })
    return response.data
  }
}

export const workflowAPI = new WorkflowAPIClient()
