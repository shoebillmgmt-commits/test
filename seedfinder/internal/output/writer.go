package output

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Writer saves found seed phrases to results files.
type Writer struct {
	dir       string
	seeds     *os.File
	seedsFull *os.File
	seen      map[string]struct{}
	mu        sync.Mutex
}

// NewWriter creates results directory and output files.
func NewWriter(dir string) (*Writer, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	seedsPath := filepath.Join(dir, "seeds.txt")
	fullPath := filepath.Join(dir, "seeds_full.txt")

	seeds, err := os.OpenFile(seedsPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open seeds.txt: %w", err)
	}
	full, err := os.OpenFile(fullPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		seeds.Close()
		return nil, fmt.Errorf("open seeds_full.txt: %w", err)
	}

	return &Writer{
		dir:       dir,
		seeds:     seeds,
		seedsFull: full,
		seen:      make(map[string]struct{}),
	}, nil
}

// Write saves a seed phrase: always logs to seeds_full.txt, deduplicates seeds.txt.
func (w *Writer) Write(phrase, filePath, language string, corrected bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	correctedTag := ""
	if corrected {
		correctedTag = " [corrected]"
	}
	line := fmt.Sprintf("%s | %s | lang=%s%s", phrase, filePath, language, correctedTag)
	if _, err := fmt.Fprintln(w.seedsFull, line); err != nil {
		return err
	}

	if _, exists := w.seen[phrase]; exists {
		return nil
	}
	w.seen[phrase] = struct{}{}

	_, err := fmt.Fprintln(w.seeds, phrase)
	return err
}

// Flush syncs files to disk.
func (w *Writer) Flush() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.seeds.Sync(); err != nil {
		return err
	}
	return w.seedsFull.Sync()
}

// Close closes output files.
func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	var err1, err2 error
	if w.seeds != nil {
		err1 = w.seeds.Close()
	}
	if w.seedsFull != nil {
		err2 = w.seedsFull.Close()
	}
	if err1 != nil {
		return err1
	}
	return err2
}

// Count returns number of unique seeds written.
func (w *Writer) Count() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.seen)
}
