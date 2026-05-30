CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE alignment_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    sequence_count INTEGER NOT NULL DEFAULT 0,
    sequences_json TEXT,
    similarity_matrix TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_alignment_tasks_status ON alignment_tasks (status);

CREATE TABLE sequences (
    id BIGSERIAL PRIMARY KEY,
    task_id UUID NOT NULL REFERENCES alignment_tasks(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    length INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_sequences_task_id ON sequences (task_id);
CREATE INDEX idx_sequences_deleted_at ON sequences (deleted_at);

CREATE TABLE alignment_results (
    id BIGSERIAL PRIMARY KEY,
    task_id UUID NOT NULL REFERENCES alignment_tasks(id) ON DELETE CASCADE,
    pair_index INTEGER NOT NULL DEFAULT 0,
    seq_a_name VARCHAR(255) NOT NULL,
    seq_b_name VARCHAR(255) NOT NULL,
    score DOUBLE PRECISION NOT NULL,
    identity DOUBLE PRECISION NOT NULL,
    similarity DOUBLE PRECISION NOT NULL,
    gap_openings INTEGER NOT NULL,
    alignment_a TEXT NOT NULL,
    alignment_b TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_alignment_results_task_id ON alignment_results (task_id);
CREATE INDEX idx_alignment_results_deleted_at ON alignment_results (deleted_at);

CREATE TABLE worker_nodes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    host_name VARCHAR(255) NOT NULL,
    ip_address VARCHAR(45) NOT NULL,
    port INTEGER NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'idle',
    last_heartbeat TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    registered_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    task_count INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX idx_worker_nodes_status ON worker_nodes (status);
