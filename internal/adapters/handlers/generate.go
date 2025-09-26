package handlers

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"log"
	"math/big"

	"github.com/aws/aws-lambda-go/events"
	"github.com/elyseeMB/urlShortener/internal/core/domain"
	"github.com/elyseeMB/urlShortener/internal/core/services"
)

type RequestBody struct {
	Long string `json:"long"`
}

type ResponseBody struct {
	Message   string `json:"message"`
	ID        string `json:"id"`
	ShortCode string `json:"short_code"`
	Original  string `json:"original"`
}

type GenerateLinkFunctionHandler struct {
	LinkService *services.LinkServie
}

func NewGenerateLinkFunctionHandler(l *services.LinkServie) *GenerateLinkFunctionHandler {
	return &GenerateLinkFunctionHandler{
		LinkService: l,
	}
}

func (h *GenerateLinkFunctionHandler) CreateShortLink(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	log.Printf("Handler called with: %+v", req)

	longURL := req.QueryStringParameters["long"]
	log.Printf("Long URL received: %s", longURL)

	if longURL == "" {
		log.Println("No long URL provided")
		return events.APIGatewayProxyResponse{
			StatusCode: 400,
			Body:       `{"error": "Parameter 'long' is required"}`,
			Headers: map[string]string{
				"Content-Type": "application/json",
			},
		}, nil
	}

	link := domain.Link{
		Id:         GenerateShortURLID(8),
		OrginalURL: longURL,
		ShortCode:  GenerateShortURLID(6),
	}

	if err := h.LinkService.Create(ctx, link); err != nil {
		log.Printf("Error creating short link: %v", err)
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       `{"error": "Internal server error"}`,
			Headers: map[string]string{
				"Content-Type": "application/json",
			},
		}, err
	}

	response := ResponseBody{
		Message:   "Lien créé avec succès",
		ID:        link.Id,
		ShortCode: link.ShortCode,
		Original:  link.OrginalURL,
	}

	responseBody, err := json.Marshal(response)
	if err != nil {
		log.Printf("Error marshaling response: %v", err)
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       `{"error": "Internal server error"}`,
			Headers: map[string]string{
				"Content-Type": "application/json",
			},
		}, err
	}

	log.Printf("Returning response: %s", responseBody)

	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Body:       string(responseBody),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}

func GenerateShortURLID(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := 0; i < length; i++ {
		charIndex, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		result[i] = charset[charIndex.Int64()]
	}
	return string(result)
}
