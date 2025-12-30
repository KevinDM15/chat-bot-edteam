package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"chatbot-edteam/internal/rag"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv" // Import godotenv
)

func main() {
	// Cargar variables de entorno desde el archivo .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Advertencia: No se pudo cargar el archivo .env. Asegúrate de que las variables de entorno estén configuradas.")
	}

	// Cargar la clave de API de Gemini desde la variable de entorno
	geminiAPIKey := os.Getenv("GEMINI_API_KEY")
	if geminiAPIKey == "" {
		log.Fatal("La variable de entorno GEMINI_API_KEY no está configurada.")
	}

	// Inicializar el Servicio RAG
	ragService, err := rag.NewRAGService(geminiAPIKey, "data/courses.json")
	if err != nil {
		log.Fatalf("Error al inicializar el servicio RAG: %v", err)
	}

	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "🤖 ¡Hola! Soy el chatbot de EDteam. ¿En qué puedo ayudarte hoy?",
		})
	})

	// Definir la estructura de la solicitud para el endpoint de chat
	type ChatRequest struct {
		SessionID string `json:"sessionId"`
		Query     string `json:"query"`
	}

	app.Post("/api/chat", func(c *fiber.Ctx) error {
		var req ChatRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "No se puede procesar la solicitud JSON",
			})
		}

		if req.SessionID == "" || req.Query == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "sessionId y query son obligatorios",
			})
		}

		ctx := context.Background()
		response, err := ragService.Query(ctx, req.SessionID, req.Query)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": fmt.Sprintf("Error al obtener la respuesta del RAG: %v", err),
			})
		}

		return c.JSON(fiber.Map{
			"response": response,
		})
	})

	log.Fatal(app.Listen(":3000"))
}
