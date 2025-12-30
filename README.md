# Chatbot test de Cursos EDteam

Este proyecto implementa un chatbot test conversacional para la plataforma EDteam, diseñado para ayudar a los usuarios a consultar información sobre cursos y guiarles en el proceso de compra. Está construido utilizando Go, el framework web Fiber para la API, y el modelo Gemini de Google para un servicio de Generación Aumentada por Recuperación (RAG).

## Características

*   **API RESTful:** Backend desarrollado con Go y Fiber.
*   **Servicio RAG:** Utiliza Google Gemini (`gemini-2.5-flash` y `text-embedding-004`) para generar respuestas informadas basadas en un corpus de cursos predefinido.
*   **Chatbot CLI:** Interfaz de línea de comandos para interactuar con el chatbot.
*   **Gestión de Contexto:** El chatbot mantiene el historial de la conversación para proporcionar respuestas más coherentes.
*   **Consulta de Cursos:** Permite a los usuarios preguntar sobre la duración, precio, descripción y disponibilidad de cursos.
*   **Guía de Ventas:** Ofrece información y pasos generales sobre cómo adquirir cursos.

## Prerrequisitos

Antes de ejecutar el proyecto, asegúrate de tener instalado lo siguiente:

*   **Go:** Versión 1.21 o superior. Puedes descargarlo desde [golang.org](https://golang.org/dl/).
*   **Clave de API de Google Gemini:** Necesitarás una clave de API válida para acceder a los modelos de Gemini. Puedes obtenerla desde [Google AI Studio](https://aistudio.google.com/app/apikey). Asegúrate de que tu proyecto de Google Cloud asociado tenga la facturación habilitada y la "Generative Language API" activada, ya que algunos modelos pueden tener límites de cuota (especialmente con límite 0) si no es así.

## Configuración

1.  **Clonar el Repositorio:**
    ```bash
    git clone https://github.com/tu-usuario/chat-bot-edteam.git
    cd chat-bot-edteam
    ```

2.  **Configurar Variables de Entorno:**
    *   Crea un archivo llamado `.env` en la raíz del proyecto. Puedes copiar el ejemplo provisto:
        ```bash
        cp .env.example .env
        ```
    *   Edita el archivo `.env` y reemplaza `"TU_API_KEY_AQUI"` con tu clave de API de Google Gemini real:
        ```dotenv
        # Clave de API de Google Gemini
        GEMINI_API_KEY="TU_API_KEY_AQUI"

        # URL base de la API del chatbot
        API_URL="http://localhost:3000"
        ```

3.  **Instalar Dependencias:**
    *   Asegúrate de que todas las dependencias de Go estén instaladas y el módulo esté limpio:
        ```bash
        go mod tidy
        ```

## Ejecución

El proyecto consta de dos partes principales: la API (el backend del chatbot) y el CLI (la interfaz de usuario). Ambas deben ejecutarse en terminales separadas.

### 1. Iniciar el Servidor API

Abre una terminal en la raíz del proyecto y ejecuta:

```bash
go run cmd/api/main.go
```

La API se iniciará y estará escuchando en `http://localhost:3000`. Mantén esta terminal abierta.

### 2. Iniciar el Chatbot CLI

Abre *otra* terminal diferente en la raíz del proyecto y ejecuta:

```bash
go run cmd/cli/main.go
```

El chatbot CLI se conectará automáticamente a la API en ejecución. Ahora puedes empezar a interactuar con él escribiendo tus consultas.

## Estructura del Proyecto

*   `cmd/`: Contiene los puntos de entrada de las aplicaciones.
    *   `cmd/api/`: Servidor API Fiber.
    *   `cmd/cli/`: Aplicación de línea de comandos del chatbot.
*   `internal/`: Código privado de la aplicación y la lógica de negocio.
    *   `internal/rag/`: Implementación del servicio RAG (Generación Aumentada por Recuperación).
    *   `internal/storage/`: Lógica para cargar datos de cursos desde el archivo JSON.
*   `data/`: Almacena el archivo `courses.json` con los datos de los cursos.
*   `.env.example`: Archivo de ejemplo para las variables de entorno.
*   `go.mod`, `go.sum`: Archivos de gestión de módulos de Go.

## Notas Importantes

*   Asegúrate de que tu `GEMINI_API_KEY` esté configurada correctamente y que tu cuenta de Google Cloud no tenga restricciones de cuota para los modelos `gemini-2.5-flash` y `text-embedding-004`.
*   El historial de conversación del chatbot se mantiene en memoria. Si reinicias la API, el historial se perderá.
*   La búsqueda de cursos se realiza en un archivo JSON en memoria. Para proyectos a gran escala, se recomendaría una base de datos vectorial dedicada.
