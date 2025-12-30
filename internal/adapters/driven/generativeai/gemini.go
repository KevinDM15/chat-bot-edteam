package geminiadapter

import (
	"context"
	"fmt"
	"log"
	"strings"

	"chatbot-edteam/internal/core/ports"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

const (
	geminiEmbeddingModel  = "text-embedding-004"
	geminiGenerativeModel = "gemini-2.5-flash"
)

// GeminiAdapter es un adaptador para el servicio GenerativeAI de Google Gemini.
type GeminiAdapter struct {
	embedClient *genai.EmbeddingModel
	genClient   *genai.GenerativeModel
	// Las sesiones de chat se gestionarán aquí temporalmente, idealmente en el servicio principal.
	conversations map[string]*genai.ChatSession
}

// NewGeminiAdapter inicializa un nuevo GeminiAdapter.
func NewGeminiAdapter(geminiAPIKey string) (ports.GenerativeAI, error) {
	ctx := context.Background()

	client, err := genai.NewClient(ctx, option.WithAPIKey(geminiAPIKey))
	if err != nil {
		return nil, fmt.Errorf("error al crear el cliente de genai: %w", err)
	}

	embedClient := client.EmbeddingModel(geminiEmbeddingModel)
	genClient := client.GenerativeModel(geminiGenerativeModel)
	genClient.SystemInstruction = &genai.Content{
		Parts: []genai.Part{
			genai.Text("Eres un chatbot experto de EDteam. Tu objetivo es ayudar a los usuarios a encontrar cursos, proporcionar detalles sobre ellos (duración, precio, descripción), guiarles en el proceso de inscripción y **especialmente en cómo comprar un curso, incluyendo los pasos generales para realizar una compra en línea**."),
		},
	}

	return &GeminiAdapter{
		embedClient:   embedClient,
		genClient:     genClient,
		conversations: make(map[string]*genai.ChatSession),
	}, nil
}

// GenerateEmbedding genera un embedding para el texto dado.
func (a *GeminiAdapter) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	res, err := a.embedClient.EmbedContent(ctx, genai.Text(text))
	if err != nil {
		return nil, fmt.Errorf("error al generar el embedding: %w", err)
	}
	if res == nil || res.Embedding == nil {
		return nil, fmt.Errorf("embedding vacío o nulo devuelto para el texto: %s", text)
	}
	return res.Embedding.Values, nil
}

// GenerateContent genera contenido usando el modelo generativo.
func (a *GeminiAdapter) GenerateContent(ctx context.Context, sessionID string, prompt string) (string, error) {
	chatSession, ok := a.conversations[sessionID]
	if !ok {
		chatSession = a.genClient.StartChat()
		a.conversations[sessionID] = chatSession
		log.Printf("Nueva sesión de chat iniciada para el ID: %s", sessionID)
	}

	resp, err := chatSession.SendMessage(ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("error al generar contenido de Gemini: %w", err)
	}

	if len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil || len(resp.Candidates[0].Content.Parts) == 0 {
		return "Lo siento, no pude generar una respuesta. Por favor, intenta de nuevo.", nil
	}

	var sb strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		if text, ok := part.(genai.Text); ok {
			sb.WriteString(string(text))
		}
	}

	return sb.String(), nil
}