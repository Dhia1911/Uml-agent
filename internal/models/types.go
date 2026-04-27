package models

// Ce que l'utilisateur envoie
type ProjectSpec struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Résultat simple de l'agent
type UMLResult struct {
	ClassDiagram    string `json:"class_diagram"`
	SequenceDiagram string `json:"sequence_diagram"`
	UseCaseDiagram  string `json:"usecase_diagram"`

	// Les fichiers PNG générés
	Files map[string]string `json:"files"`
}