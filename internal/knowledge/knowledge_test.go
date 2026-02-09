package knowledge

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	// Create a temporary knowledge file
	tmpDir := t.TempDir()
	knowledgePath := filepath.Join(tmpDir, "test_knowledge.json")

	content := `{"pathPatterns":[".gitignore"],"exactName":".gitignore","directoryPattern":false,"contentPatterns":[],"description":"Test git ignore"}
{"pathPatterns":[".git"],"exactName":".git","directoryPattern":true,"contentPatterns":[],"description":"Test git directory"}
`
	if err := os.WriteFile(knowledgePath, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test knowledge file: %v", err)
	}

	// Load the database
	db, err := Load(knowledgePath)
	if err != nil {
		t.Fatalf("Failed to load knowledge database: %v", err)
	}

	// Verify entries were loaded correctly
	if len(db.ExactNames) != 1 {
		t.Errorf("Expected 1 exact name entry, got %d", len(db.ExactNames))
	}

	if len(db.DirectoryNames) != 1 {
		t.Errorf("Expected 1 directory name entry, got %d", len(db.DirectoryNames))
	}

	// Check specific entries
	if entry, found := db.ExactNames[".gitignore"]; !found {
		t.Error("Expected .gitignore entry not found")
	} else if entry.Description != "Test git ignore" {
		t.Errorf("Expected description 'Test git ignore', got '%s'", entry.Description)
	}

	if entry, found := db.DirectoryNames[".git"]; !found {
		t.Error("Expected .git entry not found")
	} else if entry.Description != "Test git directory" {
		t.Errorf("Expected description 'Test git directory', got '%s'", entry.Description)
	}
}

func TestLookup(t *testing.T) {
	// Create a simple in-memory database
	db := &Database{
		ExactNames:      make(map[string]*Entry),
		DirectoryNames:  make(map[string]*Entry),
		PathPatterns:    make([]*Entry, 0),
		ContentPatterns: make([]*Entry, 0),
	}

	// Add test entries
	gitignoreEntry := &Entry{
		PathPatterns:     []string{".gitignore"},
		ExactName:        ".gitignore",
		DirectoryPattern: false,
		ContentPatterns:  []string{},
		Description:      "Git ignore file",
	}
	db.ExactNames[".gitignore"] = gitignoreEntry

	dockerfileEntry := &Entry{
		PathPatterns:     []string{"Dockerfile", "*/Dockerfile"},
		ExactName:        "Dockerfile",
		DirectoryPattern: false,
		ContentPatterns:  []string{"FROM "},
		Description:      "Docker image definition",
	}
	db.ExactNames["Dockerfile"] = dockerfileEntry
	db.PathPatterns = append(db.PathPatterns, dockerfileEntry)
	db.ContentPatterns = append(db.ContentPatterns, dockerfileEntry)

	tests := []struct {
		name        string
		path        string
		isDir       bool
		content     []byte
		wantDesc    string
		shouldMatch bool
	}{
		{
			name:        "exact match .gitignore",
			path:        "/project/.gitignore",
			isDir:       false,
			content:     nil,
			wantDesc:    "Git ignore file",
			shouldMatch: true,
		},
		{
			name:        "exact match Dockerfile",
			path:        "/project/Dockerfile",
			isDir:       false,
			content:     []byte("FROM ubuntu:20.04\n"),
			wantDesc:    "Docker image definition",
			shouldMatch: true,
		},
		{
			name:        "path pattern match",
			path:        "/project/docker/Dockerfile",
			isDir:       false,
			content:     nil,
			wantDesc:    "Docker image definition",
			shouldMatch: true,
		},
		{
			name:        "content pattern match",
			path:        "/project/myfile",
			isDir:       false,
			content:     []byte("FROM alpine:latest\n"),
			wantDesc:    "Docker image definition",
			shouldMatch: true,
		},
		{
			name:        "no match",
			path:        "/project/unknown.txt",
			isDir:       false,
			content:     []byte("random content"),
			wantDesc:    "",
			shouldMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := db.Lookup(tt.path, tt.isDir, tt.content)
			if err != nil {
				t.Fatalf("Lookup failed: %v", err)
			}

			if tt.shouldMatch {
				if entry == nil {
					t.Error("Expected match but got nil")
				} else if entry.Description != tt.wantDesc {
					t.Errorf("Expected description '%s', got '%s'", tt.wantDesc, entry.Description)
				}
			} else {
				if entry != nil {
					t.Errorf("Expected no match but got: %s", entry.Description)
				}
			}
		})
	}
}

func TestMatchPattern(t *testing.T) {
	tests := []struct {
		pattern string
		path    string
		want    bool
	}{
		{"*.txt", "file.txt", true},
		{"*.txt", "/path/to/file.txt", true},
		{"*/Dockerfile", "/project/Dockerfile", true},
		{"*/Dockerfile", "/path/to/Dockerfile", true},
		{"*/.github/workflows/*", "/repo/.github/workflows/ci.yml", true},
		{".gitignore", ".gitignore", true},
		{".gitignore", "/path/.gitignore", false}, // exact match only
		{"*.go", "main.go", true},
		{"*.go", "main.py", false},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.path, func(t *testing.T) {
			got := matchPattern(tt.pattern, tt.path)
			if got != tt.want {
				t.Errorf("matchPattern(%q, %q) = %v, want %v", tt.pattern, tt.path, got, tt.want)
			}
		})
	}
}
