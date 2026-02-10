package domain

import (
	"time"

	"github.com/google/uuid"
)

type PlaceType string

const (
	PlaceTypeInitial      PlaceType = "initial"
	PlaceTypeIntermediate PlaceType = "intermediate"
	PlaceTypeFinal        PlaceType = "final"
)

type Place struct {
	ID           uuid.UUID         `json:"id"`
	DefinitionID uuid.UUID         `json:"definition_id"`
	Code         string            `json:"code"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	Type         PlaceType         `json:"type"`
	Metadata     map[string]string `json:"metadata"`
	CreatedAt    time.Time         `json:"created_at"`
}
