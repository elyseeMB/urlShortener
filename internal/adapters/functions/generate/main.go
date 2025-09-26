package main

import (
	"context"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/elyseeMB/urlShortener/internal/adapters/handlers"
	"github.com/elyseeMB/urlShortener/internal/adapters/repository"
	"github.com/elyseeMB/urlShortener/internal/config"
	"github.com/elyseeMB/urlShortener/internal/core/services"
)

func main() {
	appConfig := config.NewConfig()

	// repositories
	linkRepo := repository.NewLinkRepository(context.TODO(), appConfig)

	// Services
	linkService := services.NewLinkService(linkRepo)

	// handlers
	handler := handlers.NewGenerateLinkFunctionHandler(linkService)

	lambda.Start(handler.CreateShortLink)
}
