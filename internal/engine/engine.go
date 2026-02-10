package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/workflow-service/internal/domain"
	"github.com/workflow-service/internal/repository"
)

type CanRequest struct {
	WorkflowCode   string
	SubjectType    string
	SubjectID      string
	TransitionCode string
	Context        map[string]string
	UserContext    map[string]string
}

type CanResult struct {
	Can          bool
	Reason       string
	GuardResults []GuardResult
}

type ApplyRequest struct {
	WorkflowCode   string
	SubjectType    string
	SubjectID      string
	TransitionCode string
	Context        map[string]string
	ExecutedBy     string
	UserContext    map[string]string
}

type ApplyResult struct {
	Success      bool
	NewPlaces    []string
	ErrorMessage string
	ExecutionID  uuid.UUID
}

type GetEnabledTransitionsRequest struct {
	WorkflowCode string
	SubjectType  string
	SubjectID    string
	Context      map[string]string
	UserContext  map[string]string
}

type EnabledTransition struct {
	Code        string
	Name        string
	Description string
	ToPlace     string
	Warnings    []string
}

type Engine struct {
	workflowRepo repository.WorkflowRepository
	markingRepo  repository.MarkingRepository
	evaluator    *Evaluator
}

func NewEngine(workflowRepo repository.WorkflowRepository, markingRepo repository.MarkingRepository) *Engine {
	return &Engine{
		workflowRepo: workflowRepo,
		markingRepo:  markingRepo,
		evaluator:    NewEvaluator(),
	}
}

func (e *Engine) Can(ctx context.Context, req *CanRequest) (*CanResult, error) {
	workflow, err := e.workflowRepo.GetByCode(ctx, req.WorkflowCode)
	if err != nil {
		return nil, fmt.Errorf("workflow not found: %w", err)
	}

	marking, err := e.markingRepo.Get(ctx, workflow.ID, req.SubjectType, req.SubjectID)
	if err != nil {
		return &CanResult{Can: false, Reason: fmt.Sprintf("marking not found: %v", err)}, nil
	}

	transition := workflow.GetTransition(req.TransitionCode)
	if transition == nil {
		return &CanResult{Can: false, Reason: "transition not found"}, nil
	}

	if !transition.IsEnabled {
		return &CanResult{Can: false, Reason: "transition is disabled"}, nil
	}

	if !e.isValidFromPlaces(marking.CurrentPlaces, transition.FromPlaces) {
		return &CanResult{
			Can:    false,
			Reason: fmt.Sprintf("current places %v do not match transition from_places %v", marking.CurrentPlaces, transition.FromPlaces),
		}, nil
	}

	guardResults := make([]GuardResult, 0)
	for _, guard := range transition.Guards {
		if !guard.IsEnabled {
			continue
		}
		result := e.evaluator.Evaluate(ctx, &guard, req.Context, req.UserContext)
		guardResults = append(guardResults, result)
		if !result.Passed {
			return &CanResult{
				Can:          false,
				Reason:       fmt.Sprintf("guard '%s' failed: %s", guard.Name, result.Message),
				GuardResults: guardResults,
			}, nil
		}
	}

	return &CanResult{
		Can:          true,
		GuardResults: guardResults,
	}, nil
}

func (e *Engine) Apply(ctx context.Context, req *ApplyRequest) (*ApplyResult, error) {
	canResult, err := e.Can(ctx, &CanRequest{
		WorkflowCode:   req.WorkflowCode,
		SubjectType:    req.SubjectType,
		SubjectID:      req.SubjectID,
		TransitionCode: req.TransitionCode,
		Context:        req.Context,
		UserContext:    req.UserContext,
	})
	if err != nil {
		return nil, err
	}
	if !canResult.Can {
		return &ApplyResult{Success: false, ErrorMessage: canResult.Reason}, nil
	}

	workflow, _ := e.workflowRepo.GetByCode(ctx, req.WorkflowCode)
	marking, err := e.markingRepo.Get(ctx, workflow.ID, req.SubjectType, req.SubjectID)
	if err != nil {
		marking = &domain.Marking{
			DefinitionID:  workflow.ID,
			SubjectType:   req.SubjectType,
			SubjectID:     req.SubjectID,
			CurrentPlaces: []string{workflow.InitialPlace},
			Context:       req.Context,
		}
		if err := e.markingRepo.Create(ctx, marking); err != nil {
			return nil, fmt.Errorf("failed to create marking: %w", err)
		}
	}

	transition := workflow.GetTransition(req.TransitionCode)

	oldPlaces := marking.CurrentPlaces
	newPlaces := e.computeNewPlaces(workflow, marking.CurrentPlaces, transition)
	marking.CurrentPlaces = newPlaces
	marking.UpdatedAt = time.Now()

	if err := e.markingRepo.Update(ctx, marking); err != nil {
		return nil, fmt.Errorf("failed to update marking: %w", err)
	}

	log := &domain.TransitionLog{
		MarkingID:    marking.ID,
		TransitionID: transition.ID,
		FromPlaces:   oldPlaces,
		ToPlace:      transition.ToPlace,
		ExecutedBy:   req.ExecutedBy,
		UserContext:  req.UserContext,
		Metadata:     req.Context,
		ExecutedAt:   time.Now(),
	}

	if err := e.markingRepo.LogTransition(ctx, log); err != nil {
		return nil, fmt.Errorf("failed to log transition: %w", err)
	}

	return &ApplyResult{
		Success:     true,
		NewPlaces:   newPlaces,
		ExecutionID: log.ID,
	}, nil
}

func (e *Engine) GetEnabledTransitions(ctx context.Context, req *GetEnabledTransitionsRequest) ([]EnabledTransition, error) {
	workflow, err := e.workflowRepo.GetByCode(ctx, req.WorkflowCode)
	if err != nil {
		return nil, fmt.Errorf("workflow not found: %w", err)
	}

	marking, err := e.markingRepo.Get(ctx, workflow.ID, req.SubjectType, req.SubjectID)
	if err != nil {
		return []EnabledTransition{}, nil
	}

	enabled := make([]EnabledTransition, 0)
	for _, transition := range workflow.Transitions {
		if !transition.IsEnabled {
			continue
		}

		if !e.isValidFromPlaces(marking.CurrentPlaces, transition.FromPlaces) {
			continue
		}

		allGuardsPassed := true
		warnings := make([]string, 0)
		for _, guard := range transition.Guards {
			if !guard.IsEnabled {
				continue
			}
			result := e.evaluator.Evaluate(ctx, &guard, req.Context, req.UserContext)
			if !result.Passed {
				allGuardsPassed = false
				warnings = append(warnings, result.Message)
			}
		}

		if allGuardsPassed {
			enabled = append(enabled, EnabledTransition{
				Code:        transition.Code,
				Name:        transition.Name,
				Description: transition.Description,
				ToPlace:     transition.ToPlace,
				Warnings:    warnings,
			})
		}
	}

	return enabled, nil
}

func (e *Engine) isValidFromPlaces(currentPlaces []string, fromPlaces []string) bool {
	for _, fp := range fromPlaces {
		for _, cp := range currentPlaces {
			if cp == fp {
				return true
			}
		}
	}
	return false
}

func (e *Engine) computeNewPlaces(workflow *domain.Workflow, currentPlaces []string, transition *domain.Transition) []string {
	if workflow.IsStateMachine() {
		return []string{transition.ToPlace}
	}

	newPlaces := make([]string, 0)
	for _, cp := range currentPlaces {
		isFromPlace := false
		for _, fp := range transition.FromPlaces {
			if cp == fp {
				isFromPlace = true
				break
			}
		}
		if !isFromPlace {
			newPlaces = append(newPlaces, cp)
		}
	}
	newPlaces = append(newPlaces, transition.ToPlace)
	return newPlaces
}
