package httpadapter

import (
	"context"
	"fmt"
	"log"

	"chatbot-edteam/internal/core/ports"

	"github.com/gofiber/fiber/v2"
)

// HTTPHandler maneja las solicitudes HTTP.
type HTTPHandler struct {
	chatService ports.ChatService
}

// NewHTTPHandler crea una nueva instancia de HTTPHandler.
func NewHTTPHandler(chatService ports.ChatService) *HTTPHandler {
	return &HTTPHandler{
		chatService: chatService,
	}
}

// HandleChat procesa las solicitudes de chat de los usuarios.
func (h *HTTPHandler) HandleChat(c *fiber.Ctx) error {
	var req struct {
		SessionID string `json:"sessionId"`
		Query     string `json:"query"`
	}

	if err := c.BodyParser(&req); err != nil {
		log.Printf("Error al parsear el cuerpo de la solicitud: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "No se puede procesar la solicitud JSON",
		})
	}

	if req.SessionID == "" || req.Query == "" {
		log.Println("sessionId y query son obligatorios en la solicitud de chat.")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "sessionId y query son obligatorios",
		})
	}

	ctx := context.Background()
	response, err := h.chatService.ProcessMessage(ctx, req.SessionID, req.Query)
	if err != nil {
		log.Printf("Error al procesar el mensaje en el servicio de chat: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Error al obtener la respuesta del chatbot: %v", err),
		})
	}

	return c.JSON(fiber.Map{
		"response": response,
	})
}
