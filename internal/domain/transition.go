package domain

import (
	"time"

	"github.com/google/uuid"
)

type Transition struct {
	ID           uuid.UUID         `json:"id"`
	DefinitionID uuid.UUID         `json:"definition_id"`
	Code         string            `json:"code"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	FromPlaces   []string          `json:"from_places"`
	ToPlace      string            `json:"to_place"`
	Priority     int               `json:"priority"`
	Metadata     map[string]string `json:"metadata"`
	IsEnabled    bool              `json:"is_enabled"`
	CreatedAt    time.Time         `json:"created_at"`
	Guards       []Guard           `json:"guards,omitempty"`
}

func (t *Transition) HasFromPlace(place string) bool {
	for _, fp := range t.FromPlaces {
		if fp == place {
			return true
		}
	}
	return false
}
