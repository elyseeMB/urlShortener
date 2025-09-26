package services

import (
	"context"
	"fmt"

	"github.com/elyseeMB/urlShortener/internal/core/domain"
	"github.com/elyseeMB/urlShortener/internal/core/ports"
)

type LinkServie struct {
	port ports.LinkPort
}

func NewLinkService(p ports.LinkPort) *LinkServie {
	return &LinkServie{
		port: p,
	}
}

// func (service *LinkServie) GetAll(ctx context.Context) ([]domain.Link, error) {
// 	links, err := service.port.All(ctx)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to get all links: %w", err)
// 	}
// 	return links, nil
// }

func (service *LinkServie) Create(ctx context.Context, link domain.Link) error {

	if err := service.port.Create(ctx, link); err != nil {
		return fmt.Errorf("failed to create short URL: %w", err)
	}
	return nil
}
