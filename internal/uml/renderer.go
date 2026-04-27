package uml

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func RenderToImage(
	plantUMLCode string,
	outputPath string,
) error {
	fmt.Printf("   🖼️  Génération PNG : %s\n", outputPath)

	encoded, err := encodePlantUML(plantUMLCode)
	if err != nil {
		return fmt.Errorf("erreur encodage: %w", err)
	}

	// ~1 = préfixe obligatoire pour zlib
	url := fmt.Sprintf(
		"https://www.plantuml.com/plantuml/png/~1%s",
		encoded,
	)

	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("erreur téléchargement: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf(
			"erreur PlantUML (%d): %s",
			resp.StatusCode,
			string(body),
		)
	}

	imageData, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("erreur lecture: %w", err)
	}

	// Créer le dossier si nécessaire
	if idx := strings.LastIndex(outputPath, "/"); idx != -1 {
		os.MkdirAll(outputPath[:idx], 0o755)
	}

	if err := os.WriteFile(outputPath, imageData, 0o644); err != nil {
		return fmt.Errorf("erreur sauvegarde: %w", err)
	}

	fmt.Printf("   ✅ PNG sauvegardé : %s\n", outputPath)
	return nil
}

// ================================================
// ENCODAGE PLANTUML CORRECT
// ================================================
func encodePlantUML(code string) (string, error) {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	if _, err := w.Write([]byte(code)); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	return encode64(buf.Bytes()), nil
}

func encode64(data []byte) string {
	var result strings.Builder
	i := 0
	for i < len(data) {
		b1 := int(data[i])
		i++
		b2 := 0
		if i < len(data) {
			b2 = int(data[i])
			i++
		}
		b3 := 0
		if i < len(data) {
			b3 = int(data[i])
			i++
		}
		result.WriteByte(encode6bit(b1 >> 2))
		result.WriteByte(encode6bit(((b1 & 0x3) << 4) | (b2 >> 4)))
		result.WriteByte(encode6bit(((b2 & 0xF) << 2) | (b3 >> 6)))
		result.WriteByte(encode6bit(b3 & 0x3F))
	}
	return result.String()
}

func encode6bit(b int) byte {
	b = b & 0x3F
	if b < 10 {
		return byte('0' + b)
	}
	b -= 10
	if b < 26 {
		return byte('A' + b)
	}
	b -= 26
	if b < 26 {
		return byte('a' + b)
	}
	b -= 26
	if b == 0 {
		return '-'
	}
	if b == 1 {
		return '_'
	}
	return '?'
}