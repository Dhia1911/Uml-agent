package uml

import (
    "fmt"
    "regexp"
    "strings"
    "time"
)

var nonAlnum = regexp.MustCompile(`[^a-z0-9_]+`)

// GenerateUniqueFilename returns a base path without extension.
// Example: output/todo_list_class_20260415_143050
func GenerateUniqueFilename(projectTitle, diagramType string) string {
    cleanTitle := strings.ToLower(strings.TrimSpace(projectTitle))
    cleanTitle = strings.ReplaceAll(cleanTitle, " ", "_")
    cleanTitle = nonAlnum.ReplaceAllString(cleanTitle, "")
    cleanTitle = strings.Trim(cleanTitle, "_")
    if cleanTitle == "" {
        cleanTitle = "project"
    }

    timestamp := time.Now().Format("20060102_150405")
    return fmt.Sprintf("output/%s_%s_%s", cleanTitle, diagramType, timestamp)
}