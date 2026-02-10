package domain

import (
	"time"

	"github.com/google/uuid"
)

type Marking struct {
	ID            uuid.UUID         `json:"id"`
	DefinitionID  uuid.UUID         `json:"definition_id"`
	SubjectType   string            `json:"subject_type"`
	SubjectID     string            `json:"subject_id"`
	CurrentPlaces []string          `json:"current_places"`
	Context       map[string]string `json:"context"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

type TransitionLog struct {
	ID           uuid.UUID         `json:"id"`
	MarkingID    uuid.UUID         `json:"marking_id"`
	TransitionID uuid.UUID         `json:"transition_id"`
	FromPlaces   []string          `json:"from_places"`
	ToPlace      string            `json:"to_place"`
	ExecutedBy   string            `json:"executed_by"`
	UserContext  map[string]string `json:"user_context"`
	Metadata     map[string]string `json:"metadata"`
	ExecutedAt   time.Time         `json:"executed_at"`
}
