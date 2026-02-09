package detector

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/kevit/coherer/internal/knowledge"
)

// Detector analyzes files to determine their semantic meaning
type Detector struct {
	db *knowledge.Database
}

// New creates a new Detector with the provided knowledge database
func New(db *knowledge.Database) *Detector {
	return &Detector{db: db}
}

// Analyze examines a file or directory and returns its semantic description
func (d *Detector) Analyze(path string) (string, error) {
	// Get file info
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("failed to stat file: %w", err)
	}

	isDir := info.IsDir()
	var content []byte

	// Read file content for non-directories (limited to first 8KB for performance)
	if !isDir && info.Size() > 0 {
		file, err := os.Open(path)
		if err != nil {
			return "", fmt.Errorf("failed to open file: %w", err)
		}
		defer file.Close()

		// Read up to 8KB for pattern matching
		maxRead := int64(8192)
		if info.Size() < maxRead {
			maxRead = info.Size()
		}

		content = make([]byte, maxRead)
		n, err := io.ReadFull(file, content)
		if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
			return "", fmt.Errorf("failed to read file: %w", err)
		}
		content = content[:n]
	}

	// Clean up the path for matching
	cleanPath := filepath.Clean(path)

	// Lookup in knowledge database
	entry, err := d.db.Lookup(cleanPath, isDir, content)
	if err != nil {
		return "", fmt.Errorf("lookup failed: %w", err)
	}

	if entry != nil {
		return entry.Description, nil
	}

	return "", nil // No match found
}
