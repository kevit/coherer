package knowledge

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// AddEntry appends a new entry to the knowledge database file
func AddEntry(knowledgePath, filename string, isDir bool, description string) error {
	// Create a new entry
	entry := Entry{
		PathPatterns:     []string{filename},
		ExactName:        filename,
		DirectoryPattern: isDir,
		ContentPatterns:  []string{},
		Description:      description,
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal entry: %w", err)
	}

	// Append to knowledge file
	file, err := os.OpenFile(knowledgePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open knowledge file: %w", err)
	}
	defer file.Close()

	// Write with newline
	if _, err := file.Write(append(jsonData, '\n')); err != nil {
		return fmt.Errorf("failed to write entry: %w", err)
	}

	return nil
}

// EntryExists checks if an exact filename already exists in the database
func (db *Database) EntryExists(filename string, isDir bool) bool {
	if isDir {
		_, exists := db.DirectoryNames[filename]
		return exists
	}
	_, exists := db.ExactNames[filename]
	return exists
}

// GetKnowledgePath finds the knowledge.json file location
func GetKnowledgePath() string {
	locations := []string{
		"knowledge.json",                                    // Current directory
		filepath.Join(getExecutableDir(), "knowledge.json"), // Same dir as executable
	}

	for _, loc := range locations {
		if _, err := os.Stat(loc); err == nil {
			return loc
		}
	}

	return ""
}

// getExecutableDir returns the directory containing the executable
func getExecutableDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}
