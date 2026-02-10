export type WorkflowType = 'state_machine' | 'workflow'

export type PlaceType = 'initial' | 'intermediate' | 'final'

export type GuardType = 'expression' | 'role' | 'webhook'

export interface Workflow {
  id: string
  code: string
  name: string
  description?: string
  type: WorkflowType
  version: string
  initialPlace: string
  metadata?: Record<string, any>
  isActive: boolean
  createdAt: string
  updatedAt: string
  places?: Place[]
  transitions?: Transition[]
}

export interface Place {
  id: string
  definitionId: string
  code: string
  name: string
  description?: string
  type: PlaceType
  metadata?: Record<string, any>
  createdAt: string
}

export interface Transition {
  id: string
  definitionId: string
  code: string
  name: string
  description?: string
  fromPlaces: string[]
  toPlace: string
  priority: number
  metadata?: Record<string, any>
  isEnabled: boolean
  createdAt: string
  guards?: Guard[]
}

export interface Guard {
  id: string
  transitionId: string
  name: string
  type: GuardType
  expression: string
  errorMessage?: string
  priority: number
  isEnabled: boolean
  createdAt: string
}

export interface Marking {
  id: string
  definitionId: string
  subjectType: string
  subjectId: string
  currentPlaces: string[]
  context?: Record<string, any>
  createdAt: string
  updatedAt: string
}

export interface TransitionLog {
  id: string
  markingId: string
  transitionId: string
  fromPlaces: string[]
  toPlace: string
  executedBy?: string
  userContext?: Record<string, any>
  metadata?: Record<string, any>
  executedAt: string
}

export interface CreateWorkflowRequest {
  code: string
  name: string
  description?: string
  type: WorkflowType
  initialPlace: string
  metadata?: Record<string, any>
}

export interface CreatePlaceRequest {
  workflowCode: string
  code: string
  name: string
  description?: string
  type: PlaceType
  metadata?: Record<string, any>
}

export interface CreateTransitionRequest {
  workflowCode: string
  code: string
  name: string
  description?: string
  fromPlaces: string[]
  toPlace: string
  priority?: number
  metadata?: Record<string, any>
}

export interface CreateGuardRequest {
  workflowCode: string
  transitionCode: string
  name: string
  type: GuardType
  expression: string
  errorMessage?: string
  priority?: number
}

export interface ApplyTransitionRequest {
  workflowCode: string
  subjectType: string
  subjectId: string
  transitionCode: string
  executedBy?: string
  context?: Record<string, any>
  userContext?: Record<string, any>
}

export interface GetEnabledTransitionsRequest {
  workflowCode: string
  subjectType: string
  subjectId: string
  context?: Record<string, any>
  userContext?: Record<string, any>
}

export interface EnabledTransition {
  code: string
  name: string
  toPlace: string
}
