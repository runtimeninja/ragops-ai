package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/incidentiq/backend/internal/models"
)

// CreateDocument inserts a document and returns the populated row (incl. id, timestamps).
// Chunks are inserted later by the consumer after embedding.
func (s *Store) CreateDocument(ctx context.Context, d *models.Document) (*models.Document, error) {
	if len(d.Metadata) == 0 {
		d.Metadata = json.RawMessage(`{}`)
	}
	const q = `
		INSERT INTO documents (tenant_id, title, source_type, source_url, content, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, tenant_id, title, source_type, source_url, content, metadata, created_at, updated_at
	`
	var out models.Document
	err := s.Pool.QueryRow(ctx, q,
		d.TenantID, d.Title, d.SourceType, d.SourceURL, d.Content, d.Metadata,
	).Scan(
		&out.ID, &out.TenantID, &out.Title, &out.SourceType, &out.SourceURL,
		&out.Content, &out.Metadata, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert document: %w", err)
	}
	return &out, nil
}

// ListDocuments returns documents for a tenant, newest first.
// Pagination is offset-based; for large tenants we'd switch to keyset.
func (s *Store) ListDocuments(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]models.Document, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	const q = `
		SELECT id, tenant_id, title, source_type, source_url, content, metadata, created_at, updated_at
		FROM documents
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := s.Pool.Query(ctx, q, tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	defer rows.Close()

	var out []models.Document
	for rows.Next() {
		var d models.Document
		if err := rows.Scan(
			&d.ID, &d.TenantID, &d.Title, &d.SourceType, &d.SourceURL,
			&d.Content, &d.Metadata, &d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan document: %w", err)
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate documents: %w", err)
	}
	return out, nil
}

// GetDocument fetches a single document, scoped by tenant for safety.
func (s *Store) GetDocument(ctx context.Context, tenantID, id uuid.UUID) (*models.Document, error) {
	const q = `
		SELECT id, tenant_id, title, source_type, source_url, content, metadata, created_at, updated_at
		FROM documents WHERE id = $1 AND tenant_id = $2
	`
	var d models.Document
	err := s.Pool.QueryRow(ctx, q, id, tenantID).Scan(
		&d.ID, &d.TenantID, &d.Title, &d.SourceType, &d.SourceURL,
		&d.Content, &d.Metadata, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get document: %w", err)
	}
	return &d, nil
}

// DeleteDocument removes a document (chunks cascade via FK).
// Returns ErrNotFound if no row matched.
func (s *Store) DeleteDocument(ctx context.Context, tenantID, id uuid.UUID) error {
	const q = `DELETE FROM documents WHERE id = $1 AND tenant_id = $2`
	tag, err := s.Pool.Exec(ctx, q, id, tenantID)
	if err != nil {
		return fmt.Errorf("delete document: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
