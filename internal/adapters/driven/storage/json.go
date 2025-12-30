package jsonstorage

import (
	"encoding/json"
	"fmt"
	"os"

	"chatbot-edteam/internal/core/domain"
	"chatbot-edteam/internal/core/ports"
)

// JSONCourseRepository es un adaptador para el almacenamiento de cursos en un archivo JSON.
type JSONCourseRepository struct {
	filePath string
	courses  []domain.Course // Cachear los cursos una vez cargados
}

// NewJSONCourseRepository inicializa un nuevo JSONCourseRepository.
func NewJSONCourseRepository(filePath string) (ports.CourseRepository, error) {
	repo := &JSONCourseRepository{
		filePath: filePath,
	}

	// Cargar los cursos una vez al inicializar
	err := repo.loadCoursesFromFile()
	if err != nil {
		return nil, fmt.Errorf("error al cargar cursos desde el archivo %s: %w", filePath, err)
	}

	return repo, nil
}

// loadCoursesFromFile lee los cursos desde el archivo JSON especificado y los almacena en caché.
func (r *JSONCourseRepository) loadCoursesFromFile() error {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return err
	}

	var courses []domain.Course
	if err := json.Unmarshal(data, &courses); err != nil {
		return err
	}
	r.courses = courses
	return nil
}

// GetCourses devuelve todos los cursos cargados.
func (r *JSONCourseRepository) GetCourses() ([]domain.Course, error) {
	// Devuelve los cursos de la caché.
	// Si se desea recargar en cada llamada, se puede llamar a loadCoursesFromFile aquí.
	return r.courses, nil
}