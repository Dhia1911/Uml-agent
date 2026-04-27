package uml

import (
    "fmt"
    "strings"

    "ml-agent/internal/llm"
    "ml-agent/internal/models"
)

type Generator struct {
    llmClient *llm.Client
}

func NewGenerator(client *llm.Client) *Generator {
    return &Generator{llmClient: client}
}

// ================================================
// DIAGRAMME DE CLASSES
// ================================================
func (g *Generator) GenerateClassDiagram(
    spec models.ProjectSpec,
) (string, error) {

    fmt.Println("   🔷 Génération diagramme de classes...")

    prompt := fmt.Sprintf(`Génère un diagramme de classes PlantUML pour ce projet.

IMPORTANT - FORMAT STRICT :
- La première ligne doit être EXACTEMENT : @startuml
- La dernière ligne doit être EXACTEMENT : @enduml
- N'ajoute AUCUN texte avant @startuml
- N'ajoute AUCUN texte après @enduml
- N'utilise PAS de backticks
- N'utilise PAS de markdown

Projet : %s
Description : %s

Réponds uniquement avec le code PlantUML :`,
        spec.Title,
        spec.Description,
    )

    result, err := g.llmClient.Generate(prompt)
    if err != nil {
        return "", fmt.Errorf("erreur classes: %w", err)
    }

    cleaned := cleanPlantUML(result)
    if !isValidPlantUML(cleaned) {
        return "", fmt.Errorf("code classes invalide")
    }

    fmt.Println("   ✅ Diagramme de classes prêt")
    return cleaned, nil
}

// ================================================
// DIAGRAMME DE SÉQUENCE
// ================================================
func (g *Generator) GenerateSequenceDiagram(
    spec models.ProjectSpec,
) (string, error) {

    fmt.Println("   🔷 Génération diagramme de séquence...")

    prompt := fmt.Sprintf(`Génère un diagramme de séquence PlantUML pour ce projet.

IMPORTANT - FORMAT STRICT :
- La première ligne doit être EXACTEMENT : @startuml
- La dernière ligne doit être EXACTEMENT : @enduml
- N'ajoute AUCUN texte avant @startuml
- N'ajoute AUCUN texte après @enduml
- N'utilise PAS de backticks
- N'utilise PAS de markdown

Projet : %s
Description : %s

Réponds uniquement avec le code PlantUML :`,
        spec.Title,
        spec.Description,
    )

    result, err := g.llmClient.Generate(prompt)
    if err != nil {
        return "", fmt.Errorf("erreur séquence: %w", err)
    }

    cleaned := cleanPlantUML(result)
    if !isValidPlantUML(cleaned) {
        return "", fmt.Errorf("code séquence invalide")
    }

    fmt.Println("   ✅ Diagramme de séquence prêt")
    return cleaned, nil
}

// ================================================
// DIAGRAMME DE CAS D'UTILISATION (AVEC RETRY)
// ================================================
func (g *Generator) GenerateUseCaseDiagram(
    spec models.ProjectSpec,
) (string, error) {

    fmt.Println("   🔷 Génération cas d'utilisation...")

    // On essaie jusqu'à 3 fois
    maxRetries := 3

    for attempt := 1; attempt <= maxRetries; attempt++ {
        fmt.Printf("   Tentative %d/%d...\n", attempt, maxRetries)

        prompt := fmt.Sprintf(`Génère un diagramme de cas d'utilisation PlantUML.

FORMAT OBLIGATOIRE - première ligne = @startuml, dernière ligne = @enduml :

@startuml
actor Utilisateur
actor Admin

rectangle "%s" {
  Utilisateur --> (Action1)
  Utilisateur --> (Action2)
  Admin --> (ActionAdmin)
}
@enduml

Maintenant génère le vrai diagramme pour ce projet.
Projet : %s
Description : %s

Réponds UNIQUEMENT avec le code PlantUML commençant par @startuml :`,
            spec.Title,
            spec.Title,
            spec.Description,
        )

        result, err := g.llmClient.Generate(prompt)
        if err != nil {
            fmt.Printf("   ⚠️ Tentative %d échouée: %v\n", attempt, err)
            continue
        }

        cleaned := cleanPlantUML(result)

        if isValidPlantUML(cleaned) {
            fmt.Println("   ✅ Cas d'utilisation prêt")
            return cleaned, nil
        }

        fmt.Printf("   ⚠️ Code invalide tentative %d\n", attempt)
        fmt.Printf("   📄 Reçu: %s\n", truncate(cleaned, 80))
    }

    // Si toutes les tentatives échouent → générer un usecase basique de secours
    fmt.Println("   ⚠️ Génération usecase de secours...")
    fallback := fmt.Sprintf(`@startuml
actor Utilisateur
actor Admin

rectangle "%s" {
  Utilisateur --> (Utiliser le système)
  Utilisateur --> (Gérer son compte)
  Admin --> (Administrer)
  Admin --> (Superviser)
}
@enduml`, spec.Title)

    return fallback, nil
}

// ================================================
// FONCTIONS UTILITAIRES — VERSION ULTRA ROBUSTE
// ================================================

func cleanPlantUML(raw string) string {
    result := raw

    // Supprimer TOUT type de formatage markdown
    result = strings.ReplaceAll(result, "```plantuml", "")
    result = strings.ReplaceAll(result, "```uml", "")
    result = strings.ReplaceAll(result, "```", "")
    result = strings.ReplaceAll(result, "`", "")

    // Nettoyer les espaces
    result = strings.TrimSpace(result)

    // Trouver @startuml et @enduml
    startIdx := strings.Index(result, "@startuml")
    endIdx := strings.LastIndex(result, "@enduml")

    // Si trouvés → extraire uniquement cette partie
    if startIdx != -1 && endIdx != -1 && endIdx > startIdx {
        endPos := endIdx + 8
        if endPos > len(result) {
            endPos = len(result)
        }
        return strings.TrimSpace(result[startIdx:endPos])
    }

    // Si @startuml manque mais le contenu existe
    if startIdx == -1 && len(result) > 10 {
        result = "@startuml\n" + result
    }

    // Si @enduml manque
    if !strings.Contains(result, "@enduml") {
        result = result + "\n@enduml"
    }

    return strings.TrimSpace(result)
}

func isValidPlantUML(code string) bool {
    // Vérifications de base
    if len(code) < 20 {
        fmt.Printf("   ⚠️ Code trop court: %d caractères\n", len(code))
        return false
    }

    if !strings.Contains(code, "@startuml") {
        fmt.Println("   ⚠️ @startuml manquant")
        fmt.Printf("   📄 Code reçu (100 premiers chars): %s\n",
            truncate(code, 100))
        return false
    }

    if !strings.Contains(code, "@enduml") {
        fmt.Println("   ⚠️ @enduml manquant")
        return false
    }

    return true
}

// Tronquer un string pour l'affichage debug
func truncate(s string, n int) string {
    if len(s) <= n {
        return s
    }
    return s[:n] + "..."
}