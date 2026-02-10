package handler

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/workflow-service/internal/domain"
	"github.com/workflow-service/internal/engine"
	"github.com/workflow-service/internal/repository"
	workflowv1 "github.com/workflow-service/pkg/proto/workflow/v1"
)

type Handler struct {
	workflowv1.UnimplementedWorkflowServiceServer
	workflowRepo repository.WorkflowRepository
	markingRepo  repository.MarkingRepository
	engine       *engine.Engine
}

func NewHandler(workflowRepo repository.WorkflowRepository, markingRepo repository.MarkingRepository, eng *engine.Engine) *Handler {
	return &Handler{
		workflowRepo: workflowRepo,
		markingRepo:  markingRepo,
		engine:       eng,
	}
}

// CreateWorkflow creates a new workflow definition
func (h *Handler) CreateWorkflow(ctx context.Context, req *workflowv1.CreateWorkflowRequest) (*workflowv1.CreateWorkflowResponse, error) {
	if req.Code == "" || req.Name == "" || req.Type == "" || req.InitialPlace == "" {
		return nil, status.Error(codes.InvalidArgument, "code, name, type, and initial_place are required")
	}

	workflow := &domain.Workflow{
		Code:         req.Code,
		Name:         req.Name,
		Description:  req.Description,
		Type:         domain.WorkflowType(req.Type),
		Version:      "1.0",
		InitialPlace: req.InitialPlace,
		Metadata:     req.Metadata,
		IsActive:     true,
	}

	if err := h.workflowRepo.Create(ctx, workflow); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create workflow: %v", err)
	}

	return &workflowv1.CreateWorkflowResponse{
		WorkflowId: workflow.ID.String(),
		Version:    workflow.Version,
	}, nil
}

// GetWorkflow retrieves a workflow by code
func (h *Handler) GetWorkflow(ctx context.Context, req *workflowv1.GetWorkflowRequest) (*workflowv1.GetWorkflowResponse, error) {
	if req.WorkflowCode == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code is required")
	}

	workflow, err := h.workflowRepo.GetByCode(ctx, req.WorkflowCode)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "workflow not found: %v", err)
	}

	places := make([]*workflowv1.Place, len(workflow.Places))
	for i, p := range workflow.Places {
		places[i] = &workflowv1.Place{
			Code:        p.Code,
			Name:        p.Name,
			Description: p.Description,
			Type:        string(p.Type),
			Metadata:    p.Metadata,
		}
	}

	transitions := make([]*workflowv1.Transition, len(workflow.Transitions))
	for i, t := range workflow.Transitions {
		guards := make([]*workflowv1.Guard, len(t.Guards))
		for j, g := range t.Guards {
			guards[j] = &workflowv1.Guard{
				GuardId:      g.ID.String(),
				Name:         g.Name,
				Type:         string(g.Type),
				Expression:   g.Expression,
				ErrorMessage: g.ErrorMessage,
				Priority:     int32(g.Priority),
				IsEnabled:    g.IsEnabled,
			}
		}

		transitions[i] = &workflowv1.Transition{
			Code:        t.Code,
			Name:        t.Name,
			Description: t.Description,
			FromPlaces:  t.FromPlaces,
			ToPlace:     t.ToPlace,
			Guards:      guards,
			Priority:    int32(t.Priority),
			IsEnabled:   t.IsEnabled,
		}
	}

	return &workflowv1.GetWorkflowResponse{
		WorkflowId:   workflow.ID.String(),
		Code:         workflow.Code,
		Name:         workflow.Name,
		Description:  workflow.Description,
		Type:         string(workflow.Type),
		Version:      workflow.Version,
		InitialPlace: workflow.InitialPlace,
		Places:       places,
		Transitions:  transitions,
		Metadata:     workflow.Metadata,
		IsActive:     workflow.IsActive,
	}, nil
}

// ListWorkflows lists all workflows
func (h *Handler) ListWorkflows(ctx context.Context, req *workflowv1.ListWorkflowsRequest) (*workflowv1.ListWorkflowsResponse, error) {
	page := int(req.Page)
	if page < 1 {
		page = 1
	}
	pageSize := int(req.PageSize)
	if pageSize < 1 {
		pageSize = 10
	}

	workflows, total, err := h.workflowRepo.List(ctx, page, pageSize, req.ActiveOnly)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list workflows: %v", err)
	}

	summaries := make([]*workflowv1.WorkflowSummary, len(workflows))
	for i, w := range workflows {
		// Load full workflow with places and transitions
		fullWorkflow, err := h.workflowRepo.GetByCode(ctx, w.Code)
		var protoplaces []*workflowv1.Place
		var protoTransitions []*workflowv1.Transition

		if err == nil && fullWorkflow != nil {
			// Convert places to proto
			protoplaces = make([]*workflowv1.Place, len(fullWorkflow.Places))
			for j, p := range fullWorkflow.Places {
				protoplaces[j] = &workflowv1.Place{
					Code: p.Code,
					Name: p.Name,
					Type: string(p.Type),
				}
			}

			// Convert transitions to proto
			protoTransitions = make([]*workflowv1.Transition, len(fullWorkflow.Transitions))
			for j, t := range fullWorkflow.Transitions {
				protoTransitions[j] = &workflowv1.Transition{
					Code:       t.Code,
					Name:       t.Name,
					FromPlaces: t.FromPlaces,
					ToPlace:    t.ToPlace,
					IsEnabled:  t.IsEnabled,
				}
			}
		}

		summaries[i] = &workflowv1.WorkflowSummary{
			WorkflowId:  w.ID.String(),
			Code:        w.Code,
			Name:        w.Name,
			Description: w.Description,
			Type:        string(w.Type),
			Version:     w.Version,
			IsActive:    w.IsActive,
			CreatedAt:   w.CreatedAt.Format("2006-01-02T15:04:05Z"),
			Places:      protoplaces,
			Transitions: protoTransitions,
		}
	}

	return &workflowv1.ListWorkflowsResponse{
		Workflows:  summaries,
		TotalCount: int32(total),
	}, nil
}

// UpdateWorkflow updates a workflow
func (h *Handler) UpdateWorkflow(ctx context.Context, req *workflowv1.UpdateWorkflowRequest) (*workflowv1.UpdateWorkflowResponse, error) {
	if req.WorkflowCode == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code is required")
	}

	workflow, err := h.workflowRepo.GetByCode(ctx, req.WorkflowCode)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "workflow not found: %v", err)
	}

	workflow.Name = req.Name
	workflow.Description = req.Description
	workflow.Metadata = req.Metadata

	if err := h.workflowRepo.Update(ctx, workflow); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update workflow: %v", err)
	}

	return &workflowv1.UpdateWorkflowResponse{Success: true}, nil
}

// DeleteWorkflow deletes a workflow
func (h *Handler) DeleteWorkflow(ctx context.Context, req *workflowv1.DeleteWorkflowRequest) (*workflowv1.DeleteWorkflowResponse, error) {
	if req.WorkflowCode == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code is required")
	}

	version := req.Version
	if version == "" {
		version = "1.0"
	}

	if err := h.workflowRepo.Delete(ctx, req.WorkflowCode, version); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete workflow: %v", err)
	}

	return &workflowv1.DeleteWorkflowResponse{Success: true}, nil
}

// AddPlace adds a place to a workflow
func (h *Handler) AddPlace(ctx context.Context, req *workflowv1.AddPlaceRequest) (*workflowv1.AddPlaceResponse, error) {
	if req.WorkflowCode == "" || req.Code == "" || req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code, code, and name are required")
	}

	workflow, err := h.workflowRepo.GetByCode(ctx, req.WorkflowCode)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "workflow not found: %v", err)
	}

	place := &domain.Place{
		DefinitionID: workflow.ID,
		Code:         req.Code,
		Name:         req.Name,
		Description:  req.Description,
		Type:         domain.PlaceType(req.Type),
		Metadata:     req.Metadata,
	}

	if err := h.workflowRepo.AddPlace(ctx, place); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to add place: %v", err)
	}

	return &workflowv1.AddPlaceResponse{PlaceId: place.ID.String()}, nil
}

// UpdatePlace updates a place
func (h *Handler) UpdatePlace(ctx context.Context, req *workflowv1.UpdatePlaceRequest) (*workflowv1.UpdatePlaceResponse, error) {
	if req.WorkflowCode == "" || req.PlaceCode == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code and place_code are required")
	}

	workflow, err := h.workflowRepo.GetByCode(ctx, req.WorkflowCode)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "workflow not found: %v", err)
	}

	place := workflow.GetPlace(req.PlaceCode)
	if place == nil {
		return nil, status.Error(codes.NotFound, "place not found")
	}

	place.Name = req.Name
	place.Description = req.Description
	place.Metadata = req.Metadata

	if err := h.workflowRepo.UpdatePlace(ctx, place); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update place: %v", err)
	}

	return &workflowv1.UpdatePlaceResponse{Success: true}, nil
}

// DeletePlace deletes a place
func (h *Handler) DeletePlace(ctx context.Context, req *workflowv1.DeletePlaceRequest) (*workflowv1.DeletePlaceResponse, error) {
	if req.WorkflowCode == "" || req.PlaceCode == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code and place_code are required")
	}

	workflow, err := h.workflowRepo.GetByCode(ctx, req.WorkflowCode)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "workflow not found: %v", err)
	}

	if err := h.workflowRepo.DeletePlace(ctx, workflow.ID, req.PlaceCode); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete place: %v", err)
	}

	return &workflowv1.DeletePlaceResponse{Success: true}, nil
}

// AddTransition adds a transition to a workflow
func (h *Handler) AddTransition(ctx context.Context, req *workflowv1.AddTransitionRequest) (*workflowv1.AddTransitionResponse, error) {
	if req.WorkflowCode == "" || req.Code == "" || req.Name == "" || len(req.FromPlaces) == 0 || req.ToPlace == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code, code, name, from_places, and to_place are required")
	}

	workflow, err := h.workflowRepo.GetByCode(ctx, req.WorkflowCode)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "workflow not found: %v", err)
	}

	transition := &domain.Transition{
		DefinitionID: workflow.ID,
		Code:         req.Code,
		Name:         req.Name,
		Description:  req.Description,
		FromPlaces:   req.FromPlaces,
		ToPlace:      req.ToPlace,
		Priority:     int(req.Priority),
		Metadata:     req.Metadata,
		IsEnabled:    true,
	}

	if err := h.workflowRepo.AddTransition(ctx, transition); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to add transition: %v", err)
	}

	return &workflowv1.AddTransitionResponse{TransitionId: transition.ID.String()}, nil
}

// UpdateTransition updates a transition
func (h *Handler) UpdateTransition(ctx context.Context, req *workflowv1.UpdateTransitionRequest) (*workflowv1.UpdateTransitionResponse, error) {
	if req.WorkflowCode == "" || req.TransitionCode == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code and transition_code are required")
	}

	workflow, err := h.workflowRepo.GetByCode(ctx, req.WorkflowCode)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "workflow not found: %v", err)
	}

	transition := workflow.GetTransition(req.TransitionCode)
	if transition == nil {
		return nil, status.Error(codes.NotFound, "transition not found")
	}

	transition.Name = req.Name
	transition.Description = req.Description
	transition.FromPlaces = req.FromPlaces
	transition.ToPlace = req.ToPlace
	transition.Priority = int(req.Priority)
	transition.IsEnabled = req.IsEnabled
	transition.Metadata = req.Metadata

	if err := h.workflowRepo.UpdateTransition(ctx, transition); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update transition: %v", err)
	}

	return &workflowv1.UpdateTransitionResponse{Success: true}, nil
}

// DeleteTransition deletes a transition
func (h *Handler) DeleteTransition(ctx context.Context, req *workflowv1.DeleteTransitionRequest) (*workflowv1.DeleteTransitionResponse, error) {
	if req.WorkflowCode == "" || req.TransitionCode == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code and transition_code are required")
	}

	workflow, err := h.workflowRepo.GetByCode(ctx, req.WorkflowCode)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "workflow not found: %v", err)
	}

	if err := h.workflowRepo.DeleteTransition(ctx, workflow.ID, req.TransitionCode); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete transition: %v", err)
	}

	return &workflowv1.DeleteTransitionResponse{Success: true}, nil
}

// AddGuard adds a guard to a transition
func (h *Handler) AddGuard(ctx context.Context, req *workflowv1.AddGuardRequest) (*workflowv1.AddGuardResponse, error) {
	if req.WorkflowCode == "" || req.TransitionCode == "" || req.Name == "" || req.Type == "" || req.Expression == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code, transition_code, name, type, and expression are required")
	}

	workflow, err := h.workflowRepo.GetByCode(ctx, req.WorkflowCode)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "workflow not found: %v", err)
	}

	transition := workflow.GetTransition(req.TransitionCode)
	if transition == nil {
		return nil, status.Error(codes.NotFound, "transition not found")
	}

	guard := &domain.Guard{
		TransitionID: transition.ID,
		Name:         req.Name,
		Type:         domain.GuardType(req.Type),
		Expression:   req.Expression,
		ErrorMessage: req.ErrorMessage,
		Priority:     int(req.Priority),
		IsEnabled:    true,
	}

	if err := h.workflowRepo.AddGuard(ctx, guard); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to add guard: %v", err)
	}

	return &workflowv1.AddGuardResponse{GuardId: guard.ID.String()}, nil
}

// UpdateGuard updates a guard
func (h *Handler) UpdateGuard(ctx context.Context, req *workflowv1.UpdateGuardRequest) (*workflowv1.UpdateGuardResponse, error) {
	if req.GuardId == "" {
		return nil, status.Error(codes.InvalidArgument, "guard_id is required")
	}

	guardID, err := uuid.Parse(req.GuardId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid guard_id")
	}

	guard := &domain.Guard{
		ID:           guardID,
		Name:         req.Name,
		Expression:   req.Expression,
		ErrorMessage: req.ErrorMessage,
		Priority:     int(req.Priority),
		IsEnabled:    req.IsEnabled,
	}

	if err := h.workflowRepo.UpdateGuard(ctx, guard); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update guard: %v", err)
	}

	return &workflowv1.UpdateGuardResponse{Success: true}, nil
}

// DeleteGuard deletes a guard
func (h *Handler) DeleteGuard(ctx context.Context, req *workflowv1.DeleteGuardRequest) (*workflowv1.DeleteGuardResponse, error) {
	if req.GuardId == "" {
		return nil, status.Error(codes.InvalidArgument, "guard_id is required")
	}

	guardID, err := uuid.Parse(req.GuardId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid guard_id")
	}

	if err := h.workflowRepo.DeleteGuard(ctx, guardID); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete guard: %v", err)
	}

	return &workflowv1.DeleteGuardResponse{Success: true}, nil
}

// ApplyTransition executes a transition
func (h *Handler) ApplyTransition(ctx context.Context, req *workflowv1.ApplyTransitionRequest) (*workflowv1.ApplyTransitionResponse, error) {
	if req.WorkflowCode == "" || req.SubjectType == "" || req.SubjectId == "" || req.TransitionCode == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code, subject_type, subject_id, and transition_code are required")
	}

	result, err := h.engine.Apply(ctx, &engine.ApplyRequest{
		WorkflowCode:   req.WorkflowCode,
		SubjectType:    req.SubjectType,
		SubjectID:      req.SubjectId,
		TransitionCode: req.TransitionCode,
		Context:        req.Context,
		ExecutedBy:     req.ExecutedBy,
		UserContext:    req.UserContext,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to apply transition: %v", err)
	}

	return &workflowv1.ApplyTransitionResponse{
		Success:      result.Success,
		NewPlaces:    result.NewPlaces,
		ErrorMessage: result.ErrorMessage,
		ExecutionId:  result.ExecutionID.String(),
	}, nil
}

// CanTransition checks if a transition can be executed
func (h *Handler) CanTransition(ctx context.Context, req *workflowv1.CanTransitionRequest) (*workflowv1.CanTransitionResponse, error) {
	if req.WorkflowCode == "" || req.SubjectType == "" || req.SubjectId == "" || req.TransitionCode == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code, subject_type, subject_id, and transition_code are required")
	}

	result, err := h.engine.Can(ctx, &engine.CanRequest{
		WorkflowCode:   req.WorkflowCode,
		SubjectType:    req.SubjectType,
		SubjectID:      req.SubjectId,
		TransitionCode: req.TransitionCode,
		Context:        req.Context,
		UserContext:    req.UserContext,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to check transition: %v", err)
	}

	guardResults := make([]*workflowv1.GuardResult, len(result.GuardResults))
	for i, gr := range result.GuardResults {
		guardResults[i] = &workflowv1.GuardResult{
			GuardName: gr.GuardName,
			Passed:    gr.Passed,
			Message:   gr.Message,
		}
	}

	return &workflowv1.CanTransitionResponse{
		Can:          result.Can,
		Reason:       result.Reason,
		GuardResults: guardResults,
	}, nil
}

// GetMarking retrieves the current marking for a subject
func (h *Handler) GetMarking(ctx context.Context, req *workflowv1.GetMarkingRequest) (*workflowv1.GetMarkingResponse, error) {
	if req.WorkflowCode == "" || req.SubjectType == "" || req.SubjectId == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code, subject_type, and subject_id are required")
	}

	workflow, err := h.workflowRepo.GetByCode(ctx, req.WorkflowCode)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "workflow not found: %v", err)
	}

	marking, err := h.markingRepo.Get(ctx, workflow.ID, req.SubjectType, req.SubjectId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "marking not found: %v", err)
	}

	return &workflowv1.GetMarkingResponse{
		CurrentPlaces: marking.CurrentPlaces,
		Context:       marking.Context,
		CreatedAt:     marking.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:     marking.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

// GetEnabledTransitions retrieves all enabled transitions for a subject
func (h *Handler) GetEnabledTransitions(ctx context.Context, req *workflowv1.GetEnabledTransitionsRequest) (*workflowv1.GetEnabledTransitionsResponse, error) {
	if req.WorkflowCode == "" || req.SubjectType == "" || req.SubjectId == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_code, subject_type, and subject_id are required")
	}

	transitions, err := h.engine.GetEnabledTransitions(ctx, &engine.GetEnabledTransitionsRequest{
		WorkflowCode: req.WorkflowCode,
		SubjectType:  req.SubjectType,
		SubjectID:    req.SubjectId,
		Context:      req.Context,
		UserContext:  req.UserContext,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get enabled transitions: %v", err)
	}

	enabled := make([]*workflowv1.EnabledTransition, len(transitions))
	for i, t := range transitions {
		enabled[i] = &workflowv1.EnabledTransition{
			Code:        t.Code,
			Name:        t.Name,
			Description: t.Description,
			ToPlace:     t.ToPlace,
			Warnings:    t.Warnings,
		}
	}

	return &workflowv1.GetEnabledTransitionsResponse{
		Transitions: enabled,
	}, nil
}
