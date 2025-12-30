package main

import (
	"log"
	"os"

	"chatbot-edteam/internal/adapters/driven/generativeai"
	"chatbot-edteam/internal/adapters/driven/storage"
	httpadapter "chatbot-edteam/internal/adapters/driving/http" // Renombrar para evitar conflicto
	"chatbot-edteam/internal/core/services"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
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

	// 1. Inicializar Adapters Driven (secundarios)
	courseRepo, err := jsonstorage.NewJSONCourseRepository("data/courses.json")
	if err != nil {
		log.Fatalf("Error al inicializar el repositorio de cursos JSON: %v", err)
	}

	generativeAIAdapter, err := geminiadapter.NewGeminiAdapter(geminiAPIKey)
	if err != nil {
		log.Fatalf("Error al inicializar el adaptador de Gemini AI: %v", err)
	}

	// 2. Inicializar el Servicio Core (lógica de negocio)
	chatService, err := services.NewChatService(courseRepo, generativeAIAdapter)
	if err != nil {
		log.Fatalf("Error al inicializar el servicio de chat: %v", err)
	}

	// 3. Inicializar Adapters Driving (primarios)
	httpHandler := httpadapter.NewHTTPHandler(chatService)

	// Configurar la aplicación Fiber
	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "🤖 ¡Hola! Soy el chatbot de EDteam. ¡La API está funcionando correctamente!",
		})
	})

	app.Post("/api/chat", httpHandler.HandleChat)

	log.Fatal(app.Listen(":3000"))
}