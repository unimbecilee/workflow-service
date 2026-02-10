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

type WorkflowRepository interface {
	Create(ctx context.Context, w *domain.Workflow) error
	GetByCode(ctx context.Context, code string) (*domain.Workflow, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Workflow, error)
	List(ctx context.Context, page, pageSize int, activeOnly bool) ([]*domain.Workflow, int, error)
	Update(ctx context.Context, w *domain.Workflow) error
	Delete(ctx context.Context, code, version string) error

	AddPlace(ctx context.Context, p *domain.Place) error
	UpdatePlace(ctx context.Context, p *domain.Place) error
	DeletePlace(ctx context.Context, definitionID uuid.UUID, code string) error

	AddTransition(ctx context.Context, t *domain.Transition) error
	UpdateTransition(ctx context.Context, t *domain.Transition) error
	DeleteTransition(ctx context.Context, definitionID uuid.UUID, code string) error

	AddGuard(ctx context.Context, g *domain.Guard) error
	UpdateGuard(ctx context.Context, g *domain.Guard) error
	DeleteGuard(ctx context.Context, guardID uuid.UUID) error
}

type workflowRepository struct {
	db *database.DB
}

func NewWorkflowRepository(db *database.DB) WorkflowRepository {
	return &workflowRepository{db: db}
}

func (r *workflowRepository) Create(ctx context.Context, w *domain.Workflow) error {
	query := `
		INSERT INTO workflow.definition (code, name, description, type, version, initial_place, metadata, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`

	metadata, err := json.Marshal(w.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	err = r.db.QueryRowContext(ctx, query,
		w.Code, w.Name, w.Description, w.Type, w.Version, w.InitialPlace, metadata, w.IsActive,
	).Scan(&w.ID, &w.CreatedAt, &w.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create workflow: %w", err)
	}

	return nil
}

func (r *workflowRepository) GetByCode(ctx context.Context, code string) (*domain.Workflow, error) {
	query := `
		SELECT id, code, name, description, type, version, initial_place, metadata, is_active, created_at, updated_at
		FROM workflow.definition
		WHERE code = $1 AND is_active = true
		LIMIT 1
	`

	var w domain.Workflow
	var metadataJSON []byte

	err := r.db.QueryRowContext(ctx, query, code).Scan(
		&w.ID, &w.Code, &w.Name, &w.Description, &w.Type, &w.Version,
		&w.InitialPlace, &metadataJSON, &w.IsActive, &w.CreatedAt, &w.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("workflow not found: %s", code)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow: %w", err)
	}

	if err := json.Unmarshal(metadataJSON, &w.Metadata); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	// Load places
	places, err := r.loadPlaces(ctx, w.ID)
	if err != nil {
		return nil, err
	}
	w.Places = places

	// Load transitions with guards
	transitions, err := r.loadTransitions(ctx, w.ID)
	if err != nil {
		return nil, err
	}
	w.Transitions = transitions

	return &w, nil
}

func (r *workflowRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Workflow, error) {
	query := `
		SELECT id, code, name, description, type, version, initial_place, metadata, is_active, created_at, updated_at
		FROM workflow.definition
		WHERE id = $1
		LIMIT 1
	`

	var w domain.Workflow
	var metadataJSON []byte

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&w.ID, &w.Code, &w.Name, &w.Description, &w.Type, &w.Version,
		&w.InitialPlace, &metadataJSON, &w.IsActive, &w.CreatedAt, &w.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("workflow not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow: %w", err)
	}

	if err := json.Unmarshal(metadataJSON, &w.Metadata); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	places, err := r.loadPlaces(ctx, w.ID)
	if err != nil {
		return nil, err
	}
	w.Places = places

	transitions, err := r.loadTransitions(ctx, w.ID)
	if err != nil {
		return nil, err
	}
	w.Transitions = transitions

	return &w, nil
}

func (r *workflowRepository) List(ctx context.Context, page, pageSize int, activeOnly bool) ([]*domain.Workflow, int, error) {
	offset := (page - 1) * pageSize

	whereClause := ""
	if activeOnly {
		whereClause = "WHERE is_active = true"
	}

	query := fmt.Sprintf(`
		SELECT id, code, name, description, type, version, initial_place, metadata, is_active, created_at, updated_at
		FROM workflow.definition
		%s
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, whereClause)

	rows, err := r.db.QueryContext(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list workflows: %w", err)
	}
	defer rows.Close()

	workflows := make([]*domain.Workflow, 0)
	for rows.Next() {
		var w domain.Workflow
		var metadataJSON []byte

		err := rows.Scan(
			&w.ID, &w.Code, &w.Name, &w.Description, &w.Type, &w.Version,
			&w.InitialPlace, &metadataJSON, &w.IsActive, &w.CreatedAt, &w.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan workflow: %w", err)
		}

		if err := json.Unmarshal(metadataJSON, &w.Metadata); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}

		workflows = append(workflows, &w)
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM workflow.definition %s", whereClause)
	var total int
	err = r.db.QueryRowContext(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count workflows: %w", err)
	}

	return workflows, total, nil
}

func (r *workflowRepository) Update(ctx context.Context, w *domain.Workflow) error {
	query := `
		UPDATE workflow.definition
		SET name = $1, description = $2, metadata = $3, updated_at = NOW()
		WHERE code = $4 AND version = $5
	`

	metadata, err := json.Marshal(w.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query, w.Name, w.Description, metadata, w.Code, w.Version)
	if err != nil {
		return fmt.Errorf("failed to update workflow: %w", err)
	}

	return nil
}

func (r *workflowRepository) Delete(ctx context.Context, code, version string) error {
	query := `DELETE FROM workflow.definition WHERE code = $1 AND version = $2`
	_, err := r.db.ExecContext(ctx, query, code, version)
	if err != nil {
		return fmt.Errorf("failed to delete workflow: %w", err)
	}
	return nil
}

func (r *workflowRepository) AddPlace(ctx context.Context, p *domain.Place) error {
	query := `
		INSERT INTO workflow.place (definition_id, code, name, description, type, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	metadata, err := json.Marshal(p.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	err = r.db.QueryRowContext(ctx, query,
		p.DefinitionID, p.Code, p.Name, p.Description, p.Type, metadata,
	).Scan(&p.ID, &p.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to add place: %w", err)
	}

	return nil
}

func (r *workflowRepository) UpdatePlace(ctx context.Context, p *domain.Place) error {
	query := `
		UPDATE workflow.place
		SET name = $1, description = $2, metadata = $3
		WHERE definition_id = $4 AND code = $5
	`

	metadata, err := json.Marshal(p.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query, p.Name, p.Description, metadata, p.DefinitionID, p.Code)
	if err != nil {
		return fmt.Errorf("failed to update place: %w", err)
	}

	return nil
}

func (r *workflowRepository) DeletePlace(ctx context.Context, definitionID uuid.UUID, code string) error {
	query := `DELETE FROM workflow.place WHERE definition_id = $1 AND code = $2`
	_, err := r.db.ExecContext(ctx, query, definitionID, code)
	if err != nil {
		return fmt.Errorf("failed to delete place: %w", err)
	}
	return nil
}

func (r *workflowRepository) AddTransition(ctx context.Context, t *domain.Transition) error {
	query := `
		INSERT INTO workflow.transition (definition_id, code, name, description, from_places, to_place, priority, metadata, is_enabled)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at
	`

	fromPlaces, err := json.Marshal(t.FromPlaces)
	if err != nil {
		return fmt.Errorf("failed to marshal from_places: %w", err)
	}

	metadata, err := json.Marshal(t.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	err = r.db.QueryRowContext(ctx, query,
		t.DefinitionID, t.Code, t.Name, t.Description, fromPlaces, t.ToPlace, t.Priority, metadata, t.IsEnabled,
	).Scan(&t.ID, &t.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to add transition: %w", err)
	}

	return nil
}

func (r *workflowRepository) UpdateTransition(ctx context.Context, t *domain.Transition) error {
	query := `
		UPDATE workflow.transition
		SET name = $1, description = $2, from_places = $3, to_place = $4, priority = $5, metadata = $6, is_enabled = $7
		WHERE definition_id = $8 AND code = $9
	`

	fromPlaces, err := json.Marshal(t.FromPlaces)
	if err != nil {
		return fmt.Errorf("failed to marshal from_places: %w", err)
	}

	metadata, err := json.Marshal(t.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query,
		t.Name, t.Description, fromPlaces, t.ToPlace, t.Priority, metadata, t.IsEnabled, t.DefinitionID, t.Code,
	)
	if err != nil {
		return fmt.Errorf("failed to update transition: %w", err)
	}

	return nil
}

func (r *workflowRepository) DeleteTransition(ctx context.Context, definitionID uuid.UUID, code string) error {
	query := `DELETE FROM workflow.transition WHERE definition_id = $1 AND code = $2`
	_, err := r.db.ExecContext(ctx, query, definitionID, code)
	if err != nil {
		return fmt.Errorf("failed to delete transition: %w", err)
	}
	return nil
}

func (r *workflowRepository) AddGuard(ctx context.Context, g *domain.Guard) error {
	query := `
		INSERT INTO workflow.guard (transition_id, name, type, expression, error_message, priority, is_enabled)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(ctx, query,
		g.TransitionID, g.Name, g.Type, g.Expression, g.ErrorMessage, g.Priority, g.IsEnabled,
	).Scan(&g.ID, &g.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to add guard: %w", err)
	}

	return nil
}

func (r *workflowRepository) UpdateGuard(ctx context.Context, g *domain.Guard) error {
	query := `
		UPDATE workflow.guard
		SET name = $1, expression = $2, error_message = $3, priority = $4, is_enabled = $5
		WHERE id = $6
	`

	_, err := r.db.ExecContext(ctx, query, g.Name, g.Expression, g.ErrorMessage, g.Priority, g.IsEnabled, g.ID)
	if err != nil {
		return fmt.Errorf("failed to update guard: %w", err)
	}

	return nil
}

func (r *workflowRepository) DeleteGuard(ctx context.Context, guardID uuid.UUID) error {
	query := `DELETE FROM workflow.guard WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, guardID)
	if err != nil {
		return fmt.Errorf("failed to delete guard: %w", err)
	}
	return nil
}

func (r *workflowRepository) loadPlaces(ctx context.Context, definitionID uuid.UUID) ([]domain.Place, error) {
	query := `
		SELECT id, definition_id, code, name, description, type, metadata, created_at
		FROM workflow.place
		WHERE definition_id = $1
		ORDER BY created_at
	`

	rows, err := r.db.QueryContext(ctx, query, definitionID)
	if err != nil {
		return nil, fmt.Errorf("failed to load places: %w", err)
	}
	defer rows.Close()

	places := make([]domain.Place, 0)
	for rows.Next() {
		var p domain.Place
		var metadataJSON []byte

		err := rows.Scan(&p.ID, &p.DefinitionID, &p.Code, &p.Name, &p.Description, &p.Type, &metadataJSON, &p.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan place: %w", err)
		}

		if err := json.Unmarshal(metadataJSON, &p.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}

		places = append(places, p)
	}

	return places, nil
}

func (r *workflowRepository) loadTransitions(ctx context.Context, definitionID uuid.UUID) ([]domain.Transition, error) {
	query := `
		SELECT id, definition_id, code, name, description, from_places, to_place, priority, metadata, is_enabled, created_at
		FROM workflow.transition
		WHERE definition_id = $1
		ORDER BY priority, created_at
	`

	rows, err := r.db.QueryContext(ctx, query, definitionID)
	if err != nil {
		return nil, fmt.Errorf("failed to load transitions: %w", err)
	}
	defer rows.Close()

	transitions := make([]domain.Transition, 0)
	for rows.Next() {
		var t domain.Transition
		var fromPlacesJSON, metadataJSON []byte

		err := rows.Scan(
			&t.ID, &t.DefinitionID, &t.Code, &t.Name, &t.Description,
			&fromPlacesJSON, &t.ToPlace, &t.Priority, &metadataJSON, &t.IsEnabled, &t.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transition: %w", err)
		}

		if err := json.Unmarshal(fromPlacesJSON, &t.FromPlaces); err != nil {
			return nil, fmt.Errorf("failed to unmarshal from_places: %w", err)
		}

		if err := json.Unmarshal(metadataJSON, &t.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}

		guards, err := r.loadGuards(ctx, t.ID)
		if err != nil {
			return nil, err
		}
		t.Guards = guards

		transitions = append(transitions, t)
	}

	return transitions, nil
}

func (r *workflowRepository) loadGuards(ctx context.Context, transitionID uuid.UUID) ([]domain.Guard, error) {
	query := `
		SELECT id, transition_id, name, type, expression, error_message, priority, is_enabled, created_at
		FROM workflow.guard
		WHERE transition_id = $1 AND is_enabled = true
		ORDER BY priority
	`

	rows, err := r.db.QueryContext(ctx, query, transitionID)
	if err != nil {
		return nil, fmt.Errorf("failed to load guards: %w", err)
	}
	defer rows.Close()

	guards := make([]domain.Guard, 0)
	for rows.Next() {
		var g domain.Guard

		err := rows.Scan(&g.ID, &g.TransitionID, &g.Name, &g.Type, &g.Expression, &g.ErrorMessage, &g.Priority, &g.IsEnabled, &g.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan guard: %w", err)
		}

		guards = append(guards, g)
	}

	return guards, nil
}
