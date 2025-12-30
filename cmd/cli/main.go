package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

func main() {
	// Cargar variables de entorno desde el archivo .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Advertencia: No se pudo cargar el archivo .env. Asegúrate de que las variables de entorno estén configuradas.")
	}

	apiURL := os.Getenv("API_URL")
	if apiURL == "" {
		log.Fatal("La variable de entorno API_URL no está configurada.")
	}

	// Generar un ID de sesión único para esta conversación
	sessionID := uuid.New().String()

	fmt.Println("🤖 ¡Bienvenido al Chatbot de EDteam!")
	fmt.Println("-------------------------------------")
	fmt.Println("Soy tu asistente virtual para ayudarte con los cursos de EDteam.")
	fmt.Println("Puedes preguntarme sobre:")
	fmt.Println("- Detalles de cursos (nombre, duración, precio, descripción)")
	fmt.Println("- Recomendaciones de cursos")
	fmt.Println("- Información sobre ventas o inscripción (ej. '¿Cómo comprar un curso?', 'Formas de pago')")
	fmt.Println("Ejemplos: '¿Qué cursos de programación tienen?', '¿Cuánto cuesta el curso de Go?', '¿Cómo puedo comprar un curso?'")
	fmt.Println("Escribe tu consulta o 'salir' para terminar.")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Tú: ")
		if !scanner.Scan() {
			break
		}
		userInput := scanner.Text()

		if strings.ToLower(userInput) == "salir" {
			fmt.Println("¡Hasta luego!")
			break
		}

		// Enviar la consulta a la API del chatbot
		botResponse, err := sendQueryToAPI(apiURL, sessionID, userInput)
		if err != nil {
			log.Printf("Error al contactar la API: %v", err)
			fmt.Println("🤖 Lo siento, tuve un problema para procesar tu solicitud.")
			continue
		}

		fmt.Printf("🤖 EDteam Bot: %s\n", botResponse)
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error al leer la entrada del usuario: %v", err)
	}
}

// sendQueryToAPI envía la consulta del usuario al endpoint /api/chat
func sendQueryToAPI(baseURL, sessionID, query string) (string, error) {
	// Estructura de la solicitud para la API
	requestBody, err := json.Marshal(map[string]string{
		"sessionId": sessionID,
		"query":     query,
	})
	if err != nil {
		return "", fmt.Errorf("error al crear el cuerpo de la solicitud JSON: %w", err)
	}

	// Realizar la solicitud POST a la API
	resp, err := http.Post(baseURL+"/api/chat", "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		return "", fmt.Errorf("error al realizar la solicitud a la API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("la API devolvió un estado no exitoso: %s, cuerpo: %s", resp.Status, string(bodyBytes))
	}

	// Estructura de la respuesta de la API
	var apiResponse struct {
		Response string `json:"response"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return "", fmt.Errorf("error al decodificar la respuesta JSON de la API: %w", err)
	}

	return apiResponse.Response, nil
}