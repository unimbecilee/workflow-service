package domain

import (
	"time"

	"github.com/google/uuid"
)

type GuardType string

const (
	GuardTypeExpression GuardType = "expression"
	GuardTypeRole       GuardType = "role"
)

type Guard struct {
	ID           uuid.UUID `json:"id"`
	TransitionID uuid.UUID `json:"transition_id"`
	Name         string    `json:"name"`
	Type         GuardType `json:"type"`
	Expression   string    `json:"expression"`
	ErrorMessage string    `json:"error_message"`
	Priority     int       `json:"priority"`
	IsEnabled    bool      `json:"is_enabled"`
	CreatedAt    time.Time `json:"created_at"`
}
