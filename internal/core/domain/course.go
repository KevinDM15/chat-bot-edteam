package domain

// Course representa la estructura de un curso.
type Course struct {
	Nombre      string  `json:"nombre"`
	Duracion    string  `json:"duracion"`
	Descripcion string  `json:"descripcion"`
	Precio      float64 `json:"precio"`
	Embedding   []float32 // Será poblado por el servicio RAG
}
