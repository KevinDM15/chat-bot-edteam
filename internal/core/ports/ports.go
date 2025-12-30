package ports

import (
	"context"

	"chatbot-edteam/internal/core/domain"
)

// CourseRepository defines the interface for accessing course data.
type CourseRepository interface {
	GetCourses() ([]domain.Course, error)
}

// GenerativeAI defines the interface for interacting with a generative AI model.
type GenerativeAI interface {
	GenerateEmbedding(ctx context.Context, text string) ([]float32, error)
	GenerateContent(ctx context.Context, sessionID string, prompt string) (string, error)
}

// ChatService defines the interface for the core chatbot application logic.
type ChatService interface {
	ProcessMessage(ctx context.Context, sessionID, userQuery string) (string, error)
	ListAllCourses(ctx context.Context) (string, error)
}
