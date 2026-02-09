package knowledge

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Entry represents a single knowledge database entry
type Entry struct {
	PathPatterns     []string `json:"pathPatterns"`
	ExactName        string   `json:"exactName"`
	DirectoryPattern bool     `json:"directoryPattern"`
	ContentPatterns  []string `json:"contentPatterns"`
	Description      string   `json:"description"`
	ReferenceUrl     string   `json:"referenceUrl,omitempty"` // Optional external documentation URL
}

// Database holds all knowledge entries organized for fast lookup
type Database struct {
	ExactNames      map[string]*Entry   // exact filename -> entry
	DirectoryNames  map[string]*Entry   // directory name -> entry
	PathPatterns    []*Entry            // entries with wildcard patterns
	ContentPatterns []*Entry            // entries with content patterns
}

// Load reads the knowledge database from an NDJSON file (one JSON object per line)
func Load(path string) (*Database, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open knowledge database: %w", err)
	}
	defer file.Close()

	db := &Database{
		ExactNames:      make(map[string]*Entry),
		DirectoryNames:  make(map[string]*Entry),
		PathPatterns:    make([]*Entry, 0),
		ContentPatterns: make([]*Entry, 0),
	}

	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue // Skip empty lines and comments
		}

		var entry Entry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			return nil, fmt.Errorf("failed to parse line %d: %w", lineNum, err)
		}

		indexEntry(db, &entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return db, nil
}

// indexEntry adds an entry to the appropriate indexes in the database
func indexEntry(db *Database, entry *Entry) {
	// Index entry based on its type
	if entry.ExactName != "" {
		if entry.DirectoryPattern {
			db.DirectoryNames[entry.ExactName] = entry
		} else {
			db.ExactNames[entry.ExactName] = entry
		}
	}

	// Add to path patterns if it has wildcard patterns
	for _, pattern := range entry.PathPatterns {
		if strings.Contains(pattern, "*") {
			db.PathPatterns = append(db.PathPatterns, entry)
			break
		}
	}

	// Add to content patterns if it has any
	if len(entry.ContentPatterns) > 0 {
		db.ContentPatterns = append(db.ContentPatterns, entry)
	}
}

// Lookup searches for a matching entry based on the file path and content
// Priority: exact filename > wildcard filename > directory pattern > path pattern > content pattern
func (db *Database) Lookup(filePath string, isDir bool, content []byte) (*Entry, error) {
	basename := filepath.Base(filePath)

	// 1. Try exact filename match (no wildcards)
	if !isDir {
		if entry, found := db.ExactNames[basename]; found {
			return entry, nil
		}
		
		// 1.5 Try wildcard filename match (e.g., *.tmp matches pre.tmp, post.tmp)
		for exactName, entry := range db.ExactNames {
			if strings.Contains(exactName, "*") && matchPattern(exactName, basename) {
				return entry, nil
			}
		}
	}

	// 2. Try directory pattern match
	if isDir {
		if entry, found := db.DirectoryNames[basename]; found {
			return entry, nil
		}
	}

	// 3. Try path pattern matching
	for _, entry := range db.PathPatterns {
		for _, pattern := range entry.PathPatterns {
			if matchPattern(pattern, filePath) {
				return entry, nil
			}
		}
	}

	// 4. Try content pattern matching (only for files with content)
	if !isDir && len(content) > 0 {
		contentStr := string(content)
		for _, entry := range db.ContentPatterns {
			for _, pattern := range entry.ContentPatterns {
				if strings.Contains(contentStr, pattern) {
					return entry, nil
				}
			}
		}
	}

	return nil, nil // No match found
}

// matchPattern performs simple wildcard matching
// Supports * as a wildcard for any characters
func matchPattern(pattern, path string) bool {
	// Simple wildcard matching
	parts := strings.Split(pattern, "*")
	
	if len(parts) == 1 {
		// No wildcards, exact match
		return pattern == path
	}

	// Check if path starts with first part
	if !strings.HasPrefix(path, parts[0]) {
		return false
	}

	// Check if path ends with last part
	if !strings.HasSuffix(path, parts[len(parts)-1]) {
		return false
	}

	// Check if all middle parts exist in order
	currentPos := len(parts[0])
	for i := 1; i < len(parts)-1; i++ {
		idx := strings.Index(path[currentPos:], parts[i])
		if idx == -1 {
			return false
		}
		currentPos += idx + len(parts[i])
	}

	return true
}
