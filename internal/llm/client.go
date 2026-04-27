package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Client struct {
	apiKey string
	model  string
}

func NewClient() *Client {
	apiKey := os.Getenv("GROQ_API_KEY")
	if apiKey == "" {
		panic("❌ GROQ_API_KEY manquante dans .env")
	}

	fmt.Println("✅ Client IA connecté (Groq)")

	return &Client{
		apiKey: apiKey,
		model:  "llama-3.3-70b-versatile",
	}
}

func (c *Client) Generate(prompt string) (string, error) {
	fmt.Println("🤖 Envoi prompt à l'IA...")

	reqBody := map[string]interface{}{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"temperature": 0.7,
		"max_tokens":  4096,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("erreur JSON: %w", err)
	}

	req, err := http.NewRequest("POST",
		"https://api.groq.com/openai/v1/chat/completions",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return "", fmt.Errorf("erreur requête: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	httpClient := &http.Client{}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("erreur HTTP: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("erreur lecture réponse: %w", err)
	}

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("erreur Groq %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("erreur parsing JSON: %w", err)
	}

	choices, ok := result["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return "", fmt.Errorf("réponse vide de Groq")
	}

	message := choices[0].(map[string]interface{})["message"].(map[string]interface{})
	content := message["content"].(string)

	fmt.Println("   ✅ Réponse IA reçue")
	return content, nil
}