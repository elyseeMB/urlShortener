package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/elyseeMB/urlShortener/internal/config"
	"github.com/elyseeMB/urlShortener/internal/core/domain"
)

type LinkRepository struct {
	client    *sql.DB
	tableName string
}

func NewLinkRepository(ctx context.Context, cfg *config.AppConfig) *LinkRepository {
	db := cfg.InitDatabase()
	return &LinkRepository{
		client:    db,
		tableName: cfg.DatabaseTable,
	}

}

func (r *LinkRepository) Create(ctx context.Context, link domain.Link) error {

	query := fmt.Sprintf("INSERT INTO %s (id, orignal_url, short_code, created_at) VALUES (?, ?, ?, ?)", r.tableName)

	_, err := r.client.ExecContext(
		ctx,
		query,
		link.Id,
		link.OrginalURL,
		link.ShortCode,
		link.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to insert: %w", err)
	}

	return nil

}
