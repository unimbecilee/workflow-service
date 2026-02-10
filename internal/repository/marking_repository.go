package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/workflow-service/internal/database"
	"github.com/workflow-service/internal/domain"
)

type MarkingRepository interface {
	Get(ctx context.Context, definitionID uuid.UUID, subjectType, subjectID string) (*domain.Marking, error)
	Create(ctx context.Context, m *domain.Marking) error
	Update(ctx context.Context, m *domain.Marking) error
	LogTransition(ctx context.Context, log *domain.TransitionLog) error
	GetHistory(ctx context.Context, markingID uuid.UUID, limit int) ([]*domain.TransitionLog, error)
}

type markingRepository struct {
	db *database.DB
}

func NewMarkingRepository(db *database.DB) MarkingRepository {
	return &markingRepository{db: db}
}

func (r *markingRepository) Get(ctx context.Context, definitionID uuid.UUID, subjectType, subjectID string) (*domain.Marking, error) {
	query := `
		SELECT id, definition_id, subject_type, subject_id, current_places, context, created_at, updated_at
		FROM workflow.marking
		WHERE definition_id = $1 AND subject_type = $2 AND subject_id = $3
		LIMIT 1
	`

	var m domain.Marking
	var currentPlacesJSON, contextJSON []byte

	err := r.db.QueryRowContext(ctx, query, definitionID, subjectType, subjectID).Scan(
		&m.ID, &m.DefinitionID, &m.SubjectType, &m.SubjectID,
		&currentPlacesJSON, &contextJSON, &m.CreatedAt, &m.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("marking not found for %s/%s", subjectType, subjectID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get marking: %w", err)
	}

	if err := json.Unmarshal(currentPlacesJSON, &m.CurrentPlaces); err != nil {
		return nil, fmt.Errorf("failed to unmarshal current_places: %w", err)
	}

	if err := json.Unmarshal(contextJSON, &m.Context); err != nil {
		return nil, fmt.Errorf("failed to unmarshal context: %w", err)
	}

	return &m, nil
}

func (r *markingRepository) Create(ctx context.Context, m *domain.Marking) error {
	query := `
		INSERT INTO workflow.marking (definition_id, subject_type, subject_id, current_places, context)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	currentPlaces, err := json.Marshal(m.CurrentPlaces)
	if err != nil {
		return fmt.Errorf("failed to marshal current_places: %w", err)
	}

	contextJSON, err := json.Marshal(m.Context)
	if err != nil {
		return fmt.Errorf("failed to marshal context: %w", err)
	}

	err = r.db.QueryRowContext(ctx, query,
		m.DefinitionID, m.SubjectType, m.SubjectID, currentPlaces, contextJSON,
	).Scan(&m.ID, &m.CreatedAt, &m.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create marking: %w", err)
	}

	return nil
}

func (r *markingRepository) Update(ctx context.Context, m *domain.Marking) error {
	query := `
		UPDATE workflow.marking
		SET current_places = $1, context = $2, updated_at = NOW()
		WHERE id = $3
	`

	currentPlaces, err := json.Marshal(m.CurrentPlaces)
	if err != nil {
		return fmt.Errorf("failed to marshal current_places: %w", err)
	}

	contextJSON, err := json.Marshal(m.Context)
	if err != nil {
		return fmt.Errorf("failed to marshal context: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query, currentPlaces, contextJSON, m.ID)
	if err != nil {
		return fmt.Errorf("failed to update marking: %w", err)
	}

	return nil
}

func (r *markingRepository) LogTransition(ctx context.Context, log *domain.TransitionLog) error {
	query := `
		INSERT INTO workflow.transition_log (marking_id, transition_id, from_places, to_place, executed_by, user_context, metadata, executed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`

	fromPlaces, err := json.Marshal(log.FromPlaces)
	if err != nil {
		return fmt.Errorf("failed to marshal from_places: %w", err)
	}

	userContext, err := json.Marshal(log.UserContext)
	if err != nil {
		return fmt.Errorf("failed to marshal user_context: %w", err)
	}

	metadata, err := json.Marshal(log.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	err = r.db.QueryRowContext(ctx, query,
		log.MarkingID, log.TransitionID, fromPlaces, log.ToPlace,
		log.ExecutedBy, userContext, metadata, log.ExecutedAt,
	).Scan(&log.ID)

	if err != nil {
		return fmt.Errorf("failed to log transition: %w", err)
	}

	return nil
}

func (r *markingRepository) GetHistory(ctx context.Context, markingID uuid.UUID, limit int) ([]*domain.TransitionLog, error) {
	query := `
		SELECT id, marking_id, transition_id, from_places, to_place, executed_by, user_context, metadata, executed_at
		FROM workflow.transition_log
		WHERE marking_id = $1
		ORDER BY executed_at DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, query, markingID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get history: %w", err)
	}
	defer rows.Close()

	logs := make([]*domain.TransitionLog, 0)
	for rows.Next() {
		var log domain.TransitionLog
		var fromPlacesJSON, userContextJSON, metadataJSON []byte

		err := rows.Scan(
			&log.ID, &log.MarkingID, &log.TransitionID, &fromPlacesJSON,
			&log.ToPlace, &log.ExecutedBy, &userContextJSON, &metadataJSON, &log.ExecutedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transition log: %w", err)
		}

		if err := json.Unmarshal(fromPlacesJSON, &log.FromPlaces); err != nil {
			return nil, fmt.Errorf("failed to unmarshal from_places: %w", err)
		}

		if err := json.Unmarshal(userContextJSON, &log.UserContext); err != nil {
			return nil, fmt.Errorf("failed to unmarshal user_context: %w", err)
		}

		if err := json.Unmarshal(metadataJSON, &log.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}

		logs = append(logs, &log)
	}

	return logs, nil
}
