package rag

import (
	"context"
	"fmt"
	"log"
	"math"
	"sort"
	"strings"

	"chatbot-edteam/internal/storage"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

const (
	geminiEmbeddingModel  = "text-embedding-004"
	geminiGenerativeModel = "gemini-2.5-flash"
	topK                  = 3
)

// RAGService maneja la generación aumentada por recuperación para consultas de cursos.
type RAGService struct {
	embedClient *genai.EmbeddingModel
	genClient   *genai.GenerativeModel
	courses     []storage.Course
	// Almacena el contexto de la conversación para cada usuario
	conversations map[string]*genai.ChatSession
}

// NewRAGService inicializa un nuevo RAGService.
func NewRAGService(geminiAPIKey string, coursesJSONPath string) (*RAGService, error) {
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

	courses, err := storage.LoadCourses(coursesJSONPath)
	if err != nil {
		return nil, fmt.Errorf("error al cargar los cursos: %w", err)
	}

	service := &RAGService{
		embedClient:   embedClient,
		genClient:     genClient,
		courses:       courses,
		conversations: make(map[string]*genai.ChatSession),
	}

	if err := service.generateCourseEmbeddings(ctx); err != nil {
		return nil, fmt.Errorf("error al generar los embeddings de los cursos: %w", err)
	}

	return service, nil
}

func (s *RAGService) generateCourseEmbeddings(ctx context.Context) error {
	log.Println("Generando embeddings para las descripciones de los cursos...")
	
	var texts []string
	for _, course := range s.courses {
		texts = append(texts, course.Descripcion)
	}
	
	batch := s.embedClient.NewBatch()
    for _, text := range texts {
        batch.AddContent(genai.Text(text))
    }

	res, err := s.embedClient.BatchEmbedContents(ctx, batch)
	if err != nil {
		return fmt.Errorf("error al generar embeddings por lotes: %w", err)
	}
	
	if len(res.Embeddings) != len(s.courses) {
		return fmt.Errorf("el número de cursos y embeddings devueltos no coincide")
	}

	for i, emb := range res.Embeddings {
		s.courses[i].Embedding = emb.Values
	}

	log.Println("Se han terminado de generar los embeddings.")
	return nil
}

func (s *RAGService) Query(ctx context.Context, sessionID, userQuery string) (string, error) {
	res, err := s.embedClient.EmbedContent(ctx, genai.Text(userQuery))
	if err != nil {
		return "", fmt.Errorf("error al generar el embedding de la consulta: %w", err)
	}
	queryEmbedding := res.Embedding.Values

	relevantCourses := s.findRelevantCourses(queryEmbedding)
	augmentedPrompt := s.buildAugmentedPrompt(userQuery, relevantCourses)

	chatSession, ok := s.conversations[sessionID]
	if !ok {
		chatSession = s.genClient.StartChat()
		s.conversations[sessionID] = chatSession
	}

	resp, err := chatSession.SendMessage(ctx, genai.Text(augmentedPrompt))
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

func (s *RAGService) findRelevantCourses(queryEmbedding []float32) []storage.Course {
	type courseScore struct {
		Course storage.Course
		Score  float64
	}

	var scores []courseScore
	for _, course := range s.courses {
		if len(course.Embedding) > 0 {
			score := cosineSimilarity(queryEmbedding, course.Embedding)
			scores = append(scores, courseScore{Course: course, Score: score})
		}
	}

	sort.Slice(scores, func(i, j int) bool {
		return scores[i].Score > scores[j].Score
	})

	var relevant []storage.Course
	for i := 0; i < topK && i < len(scores); i++ {
		relevant = append(relevant, scores[i].Course)
	}
	return relevant
}

func (s *RAGService) buildAugmentedPrompt(userQuery string, relevantCourses []storage.Course) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Consulta del usuario: '%s'\n\n", userQuery))

	if len(relevantCourses) > 0 {
		sb.WriteString("Basado en la consulta del usuario, aquí hay un contexto relevante de la base de conocimientos de cursos:\n")
		for _, course := range relevantCourses {
			sb.WriteString(fmt.Sprintf("- Curso: %s\n  - Descripción: %s\n  - Duración: %s\n  - Precio: $%.2f\n",
				course.Nombre, course.Descripcion, course.Duracion, course.Precio))
		}
		sb.WriteString("\nPor favor, responde la consulta del usuario usando este contexto. Si el contexto no es suficiente, dilo.\n")
	} else {
		sb.WriteString("No se encontraron cursos relevantes en la base de conocimientos para responder a esta consulta.\n")
	}

	return sb.String()
}

func cosineSimilarity(vec1, vec2 []float32) float64 {
	dotProduct := float64(0)
	norm1 := float64(0)
	norm2 := float64(0)

	for i := 0; i < len(vec1); i++ {
		dotProduct += float64(vec1[i] * vec2[i])
		norm1 += float64(vec1[i] * vec1[i])
		norm2 += float64(vec2[i] * vec2[i])
	}

	if norm1 == 0 || norm2 == 0 {
		return 0.0
	}

	return dotProduct / (math.Sqrt(norm1) * math.Sqrt(norm2))
}
