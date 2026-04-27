package agent

import (
	"fmt"
	"time"

	"ml-agent/internal/llm"
	"ml-agent/internal/models"
	"ml-agent/internal/uml"
)

type Agent struct {
	generator *uml.Generator
}

func NewAgent() *Agent {
	client := llm.NewClient()
	generator := uml.NewGenerator(client)

	return &Agent{
		generator: generator,
	}
}

func (a *Agent) Process(
	spec models.ProjectSpec,
) (models.UMLResult, error) {

	result := models.UMLResult{}
	result.Files = make(map[string]string)

	// Dossier unique à chaque génération
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	projectSlug := cleanTitle(spec.Title)

	if projectSlug == "" {
		projectSlug = "projet"
	}

	outputDir := fmt.Sprintf(
		"output/%s_%s",
		timestamp,
		projectSlug,
	)

	fmt.Println("\n🤖 Agent UML démarré")
	fmt.Printf("📋 Projet : %s\n", spec.Title)
	fmt.Printf("📁 Dossier : %s\n", outputDir)
	fmt.Println("─────────────────────────────────")

	// ================================================
	// ÉTAPE 1 : Diagramme de classes
	// ================================================
	fmt.Println("\n📊 ÉTAPE 1/3 : Diagramme de classes")

	classCode, err := a.generator.GenerateClassDiagram(spec)
	if err != nil {
		fmt.Printf("⚠️ Classes échouées: %v\n", err)
		fmt.Println("   → fallback classes utilisé")
		classCode = defaultClassDiagram(spec.Title)
	}

	result.ClassDiagram = classCode

	classPath := outputDir + "/class_diagram.png"

	if err := uml.RenderToImage(classCode, classPath); err != nil {
		fmt.Printf("⚠️ Erreur PNG classes: %v\n", err)
	} else {
		result.Files["class"] = classPath
		fmt.Println("✅ Classes : OK")
	}

	// ================================================
	// ÉTAPE 2 : Diagramme de séquence
	// ================================================
	fmt.Println("\n📊 ÉTAPE 2/3 : Diagramme de séquence")

	seqCode, err := a.generator.GenerateSequenceDiagram(spec)
	if err != nil {
		fmt.Printf("⚠️ Séquence échouée: %v\n", err)
		fmt.Println("   → fallback séquence utilisé")
		seqCode = defaultSequenceDiagram()
	}

	result.SequenceDiagram = seqCode

	seqPath := outputDir + "/sequence_diagram.png"

	if err := uml.RenderToImage(seqCode, seqPath); err != nil {
		fmt.Printf("⚠️ Erreur PNG séquence: %v\n", err)
	} else {
		result.Files["sequence"] = seqPath
		fmt.Println("✅ Séquence : OK")
	}

	// ================================================
	// ÉTAPE 3 : Cas d'utilisation
	// ================================================
	fmt.Println("\n📊 ÉTAPE 3/3 : Cas d'utilisation")

	usecaseCode, err := a.generator.GenerateUseCaseDiagram(spec)
	if err != nil {
		fmt.Printf("⚠️ UseCase échoué: %v\n", err)
		fmt.Println("   → fallback usecase utilisé")
		usecaseCode = defaultUseCaseDiagram(spec.Title)
	}

	result.UseCaseDiagram = usecaseCode

	usecasePath := outputDir + "/usecase_diagram.png"

	if err := uml.RenderToImage(usecaseCode, usecasePath); err != nil {
		fmt.Printf("⚠️ Erreur PNG usecase: %v\n", err)
	} else {
		result.Files["usecase"] = usecasePath
		fmt.Println("✅ UseCase : OK")
	}

	// ================================================
	// RÉSULTAT FINAL
	// ================================================
	fmt.Println("\n─────────────────────────────────")

	if len(result.Files) == 0 {
		return result, fmt.Errorf(
			"aucun diagramme généré avec succès",
		)
	}

	fmt.Printf("🎉 %d/3 diagrammes générés !\n", len(result.Files))
	fmt.Printf("📁 Dossier : %s\n", outputDir)

	for diagType, filePath := range result.Files {
		fmt.Printf("   ✅ %s → %s\n", diagType, filePath)
	}

	return result, nil
}

// =====================================================
// FALLBACKS — utilisés si l'IA échoue
// =====================================================

func defaultClassDiagram(title string) string {
	if title == "" {
		title = "System"
	}

	return fmt.Sprintf(`@startuml
class "%s" {
  +id : int
  +name : string
  +createdAt : datetime
}
@enduml`, title)
}

func defaultSequenceDiagram() string {
	return `@startuml
actor User
participant System

User -> System : Send request
activate System

System --> User : Response

deactivate System
@enduml`
}

func defaultUseCaseDiagram(title string) string {
	if title == "" {
		title = "System"
	}

	return fmt.Sprintf(`@startuml
left to right direction

actor User

rectangle "%s" {
  User -- (Use system)
}
@enduml`, title)
}

// =====================================================
// Nettoyer le titre pour créer un dossier valide
// =====================================================

func cleanTitle(title string) string {
	result := ""

	for _, char := range title {
		switch {
		case char >= 'a' && char <= 'z':
			result += string(char)

		case char >= 'A' && char <= 'Z':
			result += string(char + 32)

		case char >= '0' && char <= '9':
			result += string(char)

		case char == ' ':
			result += "-"
		}
	}

	if len(result) > 30 {
		result = result[:30]
	}

	return result
}