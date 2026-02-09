package detector

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kevit/coherer/internal/knowledge"
)

func TestDetector(t *testing.T) {
	// Create a test knowledge database
	db := &knowledge.Database{
		ExactNames:      make(map[string]*knowledge.Entry),
		DirectoryNames:  make(map[string]*knowledge.Entry),
		PathPatterns:    make([]*knowledge.Entry, 0),
		ContentPatterns: make([]*knowledge.Entry, 0),
	}

	// Add test entries
	gitignoreEntry := &knowledge.Entry{
		PathPatterns:     []string{".gitignore"},
		ExactName:        ".gitignore",
		DirectoryPattern: false,
		ContentPatterns:  []string{},
		Description:      "Git ignore file",
	}
	db.ExactNames[".gitignore"] = gitignoreEntry

	dockerfileEntry := &knowledge.Entry{
		PathPatterns:     []string{"Dockerfile"},
		ExactName:        "Dockerfile",
		DirectoryPattern: false,
		ContentPatterns:  []string{"FROM "},
		Description:      "Docker image definition",
	}
	db.ExactNames["Dockerfile"] = dockerfileEntry
	db.ContentPatterns = append(db.ContentPatterns, dockerfileEntry)

	det := New(db)

	// Create temporary test files
	tmpDir := t.TempDir()

	t.Run("analyze gitignore", func(t *testing.T) {
		gitignorePath := filepath.Join(tmpDir, ".gitignore")
		if err := os.WriteFile(gitignorePath, []byte("*.log\n"), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}

		desc, err := det.Analyze(gitignorePath)
		if err != nil {
			t.Fatalf("Analyze failed: %v", err)
		}

		if desc != "Git ignore file" {
			t.Errorf("Expected 'Git ignore file', got '%s'", desc)
		}
	})

	t.Run("analyze dockerfile", func(t *testing.T) {
		dockerfilePath := filepath.Join(tmpDir, "Dockerfile")
		if err := os.WriteFile(dockerfilePath, []byte("FROM ubuntu:20.04\n"), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}

		desc, err := det.Analyze(dockerfilePath)
		if err != nil {
			t.Fatalf("Analyze failed: %v", err)
		}

		if desc != "Docker image definition" {
			t.Errorf("Expected 'Docker image definition', got '%s'", desc)
		}
	})

	t.Run("analyze unknown file", func(t *testing.T) {
		unknownPath := filepath.Join(tmpDir, "unknown.xyz")
		if err := os.WriteFile(unknownPath, []byte("random content\n"), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}

		desc, err := det.Analyze(unknownPath)
		if err != nil {
			t.Fatalf("Analyze failed: %v", err)
		}

		if desc != "" {
			t.Errorf("Expected empty string for unknown file, got '%s'", desc)
		}
	})

	t.Run("analyze nonexistent file", func(t *testing.T) {
		_, err := det.Analyze("/nonexistent/file")
		if err == nil {
			t.Error("Expected error for nonexistent file")
		}
	})
}
