-- Create workflow schema
CREATE SCHEMA IF NOT EXISTS workflow;

-- Table: Workflow Definition
CREATE TABLE workflow.definition (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(100) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    type VARCHAR(20) NOT NULL CHECK (type IN ('state_machine', 'workflow')),
    version VARCHAR(20) NOT NULL DEFAULT '1.0',
    initial_place VARCHAR(100) NOT NULL,
    metadata JSONB DEFAULT '{}',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(code, version)
);

-- Table: Places
CREATE TABLE workflow.place (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    definition_id UUID NOT NULL REFERENCES workflow.definition(id) ON DELETE CASCADE,
    code VARCHAR(100) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    type VARCHAR(20) DEFAULT 'intermediate' CHECK (type IN ('initial', 'intermediate', 'final')),
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(definition_id, code)
);

-- Table: Transitions
CREATE TABLE workflow.transition (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    definition_id UUID NOT NULL REFERENCES workflow.definition(id) ON DELETE CASCADE,
    code VARCHAR(100) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    from_places JSONB NOT NULL,
    to_place VARCHAR(100) NOT NULL,
    priority INT DEFAULT 0,
    metadata JSONB DEFAULT '{}',
    is_enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(definition_id, code)
);

-- Table: Guards
CREATE TABLE workflow.guard (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transition_id UUID NOT NULL REFERENCES workflow.transition(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL CHECK (type IN ('expression', 'role')),
    expression TEXT NOT NULL,
    error_message TEXT,
    priority INT DEFAULT 0,
    is_enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Table: Marking Store
CREATE TABLE workflow.marking (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    definition_id UUID NOT NULL REFERENCES workflow.definition(id),
    subject_type VARCHAR(100) NOT NULL,
    subject_id VARCHAR(255) NOT NULL,
    current_places JSONB NOT NULL,
    context JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(definition_id, subject_type, subject_id)
);

-- Table: Transition Log
CREATE TABLE workflow.transition_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    marking_id UUID NOT NULL REFERENCES workflow.marking(id),
    transition_id UUID NOT NULL REFERENCES workflow.transition(id),
    from_places JSONB NOT NULL,
    to_place VARCHAR(100) NOT NULL,
    executed_by VARCHAR(255),
    user_context JSONB DEFAULT '{}',
    metadata JSONB DEFAULT '{}',
    executed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_definition_code ON workflow.definition(code);
CREATE INDEX idx_definition_active ON workflow.definition(is_active);
CREATE INDEX idx_place_definition ON workflow.place(definition_id);
CREATE INDEX idx_transition_definition ON workflow.transition(definition_id);
CREATE INDEX idx_guard_transition ON workflow.guard(transition_id);
CREATE INDEX idx_marking_subject ON workflow.marking(subject_type, subject_id);
CREATE INDEX idx_marking_definition ON workflow.marking(definition_id);
CREATE INDEX idx_transition_log_marking ON workflow.transition_log(marking_id);
CREATE INDEX idx_transition_log_executed_at ON workflow.transition_log(executed_at DESC);
