package storage

import (
	"encoding/json"
	"os"
)

// Course represents the structure of a course in the JSON file.
type Course struct {
	Nombre      string  `json:"nombre"`
	Duracion    string  `json:"duracion"`
	Descripcion string  `json:"descripcion"`
	Precio      float64 `json:"precio"`
	Embedding   []float32 // Will be populated by the RAG service
}

// LoadCourses reads the courses from the specified JSON file.
func LoadCourses(filePath string) ([]Course, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var courses []Course
	if err := json.Unmarshal(data, &courses); err != nil {
		return nil, err
	}

	return courses, nil
}
