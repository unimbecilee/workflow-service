package domain

import (
	"time"

	"github.com/google/uuid"
)

type WorkflowType string

const (
	WorkflowTypeStateMachine WorkflowType = "state_machine"
	WorkflowTypeWorkflow     WorkflowType = "workflow"
)

type Workflow struct {
	ID           uuid.UUID         `json:"id"`
	Code         string            `json:"code"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	Type         WorkflowType      `json:"type"`
	Version      string            `json:"version"`
	InitialPlace string            `json:"initial_place"`
	Metadata     map[string]string `json:"metadata"`
	IsActive     bool              `json:"is_active"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
	Places       []Place           `json:"places,omitempty"`
	Transitions  []Transition      `json:"transitions,omitempty"`
}

func (w *Workflow) GetPlace(code string) *Place {
	for i := range w.Places {
		if w.Places[i].Code == code {
			return &w.Places[i]
		}
	}
	return nil
}

func (w *Workflow) GetTransition(code string) *Transition {
	for i := range w.Transitions {
		if w.Transitions[i].Code == code {
			return &w.Transitions[i]
		}
	}
	return nil
}

func (w *Workflow) IsStateMachine() bool {
	return w.Type == WorkflowTypeStateMachine
}
