package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	defaultOllamaURL = "http://localhost:11434/api/generate"
	defaultModel     = "llama3.2"
	maxContentSample = 500 // Maximum characters of file content to send to LLM
)

// OllamaRequest represents the request to Ollama API
type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

// OllamaResponse represents the response from Ollama API
type OllamaResponse struct {
	Model     string `json:"model"`
	Response  string `json:"response"`
	Done      bool   `json:"done"`
	CreatedAt string `json:"created_at"`
}

// InferSemanticMeaning calls Ollama to infer the semantic meaning of a file
// Returns a short description suitable for the knowledge database
func InferSemanticMeaning(filePath string) (string, error) {
	// Get model from environment variable or use default
	model := os.Getenv("OLLAMA_MODEL")
	if model == "" {
		model = defaultModel
	}

	// Read file info
	info, err := os.Stat(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to stat file: %w", err)
	}

	basename := filepath.Base(filePath)
	var contentSample string

	// For text files, read a sample of content
	if !info.IsDir() && info.Size() > 0 {
		content, err := readContentSample(filePath, maxContentSample)
		if err == nil && isTextContent(content) {
			contentSample = content
		}
	}

	// Build prompt
	prompt := buildPrompt(basename, info.IsDir(), contentSample)

	// Call Ollama API
	description, err := callOllamaAPI(model, prompt)
	if err != nil {
		return "", fmt.Errorf("ollama API call failed: %w", err)
	}

	// Clean up the description
	description = strings.TrimSpace(description)
	description = strings.Trim(description, "\"'")
	
	// Ensure it's a single line
	lines := strings.Split(description, "\n")
	if len(lines) > 0 {
		description = strings.TrimSpace(lines[0])
	}

	return description, nil
}

// buildPrompt creates a prompt for the LLM
func buildPrompt(filename string, isDir bool, contentSample string) string {
	fileType := "file"
	if isDir {
		fileType = "directory"
	}

	prompt := fmt.Sprintf(`You are analyzing a %s named "%s" to determine its semantic purpose in a software project.

`, fileType, filename)

	if contentSample != "" {
		prompt += fmt.Sprintf(`Here is a sample of the content:
---
%s
---

`, contentSample)
	}

	prompt += `Provide a SINGLE, CONCISE sentence (max 15 words) describing the semantic purpose of this file/directory.
Focus on WHAT it does or represents in a project, not HOW it works.

Examples of good descriptions:
- "Git ignore rules - specifies files/patterns to exclude from version control"
- "Docker image definition - instructions to build a containerized application"
- "Node.js package manifest - dependencies and scripts for npm/yarn projects"

Respond with ONLY the description, no additional explanation or formatting.

Description:`

	return prompt
}

// callOllamaAPI sends a request to the Ollama API
func callOllamaAPI(model, prompt string) (string, error) {
	url := os.Getenv("OLLAMA_URL")
	if url == "" {
		url = defaultOllamaURL
	}

	reqBody := OllamaRequest{
		Model:  model,
		Prompt: prompt,
		Stream: false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request with timeout
	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var ollamaResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return ollamaResp.Response, nil
}

// readContentSample reads up to maxChars from a file
func readContentSample(path string, maxChars int) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	buf := make([]byte, maxChars*4) // Allocate extra for multi-byte UTF-8 chars
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return "", err
	}

	buf = buf[:n]
	
	// Ensure it's valid UTF-8 and truncate to maxChars
	content := string(buf)
	if utf8.RuneCountInString(content) > maxChars {
		runes := []rune(content)
		content = string(runes[:maxChars])
	}

	return content, nil
}

// isTextContent attempts to determine if content is text (not binary)
func isTextContent(content string) bool {
	// Simple heuristic: check if it's valid UTF-8 and has low percentage of control chars
	if !utf8.ValidString(content) {
		return false
	}

	controlChars := 0
	totalChars := 0

	for _, r := range content {
		totalChars++
		if r < 32 && r != '\n' && r != '\r' && r != '\t' {
			controlChars++
		}
	}

	// If more than 10% control characters, probably binary
	if totalChars > 0 && float64(controlChars)/float64(totalChars) > 0.1 {
		return false
	}

	return true
}
