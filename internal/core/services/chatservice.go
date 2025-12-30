package services

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"

	"chatbot-edteam/internal/core/domain"
	"chatbot-edteam/internal/core/ports"
)

const (
	topK = 3
)

// ChatService implements the ports.ChatService interface.
type ChatService struct {
	courseRepo   ports.CourseRepository
	generativeAI ports.GenerativeAI
	courses      []domain.Course
}

// NewChatService crea una nueva instancia de ChatService.
func NewChatService(courseRepo ports.CourseRepository, generativeAI ports.GenerativeAI) (ports.ChatService, error) {
	svc := &ChatService{
		courseRepo:   courseRepo,
		generativeAI: generativeAI,
	}

	// Cargar cursos y generar embeddings al iniciar el servicio
	err := svc.loadCoursesAndGenerateEmbeddings(context.Background()) // Usar un contexto adecuado
	if err != nil {
		return nil, fmt.Errorf("error al cargar cursos y generar embeddings: %w", err)
	}

	return svc, nil
}

// loadCoursesAndGenerateEmbeddings carga cursos del repositorio y genera embeddings.
func (s *ChatService) loadCoursesAndGenerateEmbeddings(ctx context.Context) error {
	var err error
	s.courses, err = s.courseRepo.GetCourses()
	if err != nil {
		return fmt.Errorf("error al obtener cursos del repositorio: %w", err)
	}

	// Generar embeddings para todas las descripciones de los cursos
	for i := range s.courses {
		embedding, err := s.generativeAI.GenerateEmbedding(ctx, s.courses[i].Descripcion)
		if err != nil {
			return fmt.Errorf("error al generar embedding para el curso '%s': %w", s.courses[i].Nombre, err)
		}
		s.courses[i].Embedding = embedding
	}
	return nil
}

// ProcessMessage procesa el mensaje de un usuario.
func (s *ChatService) ProcessMessage(ctx context.Context, sessionID, userQuery string) (string, error) {
	// Detección de intención para listar todos los cursos
	if s.isListAllCoursesIntent(userQuery) {
		return s.ListAllCourses(ctx)
	}

	// Lógica RAG normal
	queryEmbedding, err := s.generativeAI.GenerateEmbedding(ctx, userQuery)
	if err != nil {
		return "", fmt.Errorf("error al generar embedding para la consulta: %w", err)
	}

	relevantCourses := s.findRelevantCourses(queryEmbedding)
	augmentedPrompt := s.buildAugmentedPrompt(userQuery, relevantCourses)

	response, err := s.generativeAI.GenerateContent(ctx, sessionID, augmentedPrompt)
	if err != nil {
		return "", fmt.Errorf("error al generar contenido de IA: %w", err)
	}

	return response, nil
}

// ListAllCourses devuelve una lista formateada de todos los cursos.
func (s *ChatService) ListAllCourses(ctx context.Context) (string, error) {
	if len(s.courses) == 0 {
		return "No hay cursos disponibles en este momento.", nil
	}

	var sb strings.Builder
	sb.WriteString("Aquí tienes la lista completa de nuestros cursos:\n\n")
	for _, course := range s.courses {
		sb.WriteString(fmt.Sprintf("- **%s**\n", course.Nombre))
		sb.WriteString(fmt.Sprintf("  *Duración:* %s\n", course.Duracion))
		sb.WriteString(fmt.Sprintf("  *Precio:* $%.2f\n", course.Precio))
		sb.WriteString(fmt.Sprintf("  *Descripción:* %s\n\n", course.Descripcion))
	}
	return sb.String(), nil
}

// isListAllCoursesIntent detecta si el usuario quiere listar todos los cursos.
func (s *ChatService) isListAllCoursesIntent(query string) bool {
	lowerQuery := strings.ToLower(query)
	// Puedes añadir más palabras clave o usar un modelo ML para detección de intención
	return strings.Contains(lowerQuery, "todos los cursos") ||
		strings.Contains(lowerQuery, "lista de cursos") ||
		strings.Contains(lowerQuery, "cursos disponibles") ||
		strings.Contains(lowerQuery, "qué cursos")
}

// findRelevantCourses encuentra los cursos más relevantes usando similitud de coseno.
func (s *ChatService) findRelevantCourses(queryEmbedding []float32) []domain.Course {
	type courseScore struct {
		Course domain.Course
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

	var relevant []domain.Course
	for i := 0; i < topK && i < len(scores); i++ {
		relevant = append(relevant, scores[i].Course)
	}
	return relevant
}

// buildAugmentedPrompt construye el prompt aumentado para el modelo de IA.
func (s *ChatService) buildAugmentedPrompt(userQuery string, relevantCourses []domain.Course) string {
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

// cosineSimilarity calcula la similitud de coseno entre dos vectores.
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
