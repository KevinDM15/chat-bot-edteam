package cliadapter

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"chatbot-edteam/internal/core/ports"

	"github.com/google/uuid"
)

// CLIHandler maneja la interaccin con la lnea de comandos.
type CLIHandler struct {
	chatService ports.ChatService
}

// NewCLIHandler crea una nueva instancia de CLIHandler.
func NewCLIHandler(chatService ports.ChatService) *CLIHandler {
	return &CLIHandler{
		chatService: chatService,
	}
}

// StartChat inicia el bucle interactivo del chatbot en la CLI.
func (h *CLIHandler) StartChat() {
	sessionID := uuid.New().String()

	fmt.Println("🤖 Bienvenido al Chatbot de EDteam!")
	fmt.Println("-------------------------------------")
	fmt.Println("Soy tu asistente virtual para ayudarte con los cursos de EDteam.")
	fmt.Println("Puedes preguntarme sobre:")
	fmt.Println("- Detalles de cursos (nombre, duracin, precio, descripcin)")
	fmt.Println("- Recomendaciones de cursos")
	fmt.Println("- Informacin sobre ventas o inscripcin (ej. 'u0003Cmo comprar un curso?', 'Formas de pago')")
	fmt.Println("Ejemplos: 'u0003Qu cursos de programacin tienen?', 'u0003Cunto cuesta el curso de Go?', 'u0003Cmo puedo comprar un curso?'")
	fmt.Println("Escribe tu consulta o 'salir' para terminar.")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("T: ")
		if !scanner.Scan() {
			break
		}
		userInput := scanner.Text()

		if strings.ToLower(userInput) == "salir" {
			fmt.Println("u0003u0003Hasta luego!")
			break
		}

		// Procesa el mensaje usando el servicio de chat
		botResponse, err := h.chatService.ProcessMessage(context.Background(), sessionID, userInput)
		if err != nil {
			log.Printf("Error al procesar el mensaje con el servicio de chat: %v", err)
			fmt.Println("🤖 Lo siento, tuve un problema para procesar tu solicitud.")
			continue
		}

		fmt.Printf("🤖 EDteam Bot: %s\n", botResponse)
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error al leer la entrada del usuario: %v", err)
	}
}
