package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/seedfinder/seedfinder/internal/extract"
	"github.com/seedfinder/seedfinder/internal/mnemonic"
	"github.com/seedfinder/seedfinder/internal/output"
)

// Config holds scanner runtime options.
type Config struct {
	RootPath   string
	Workers    int
	MaxFileMB  int64
	Fuzzy      bool
	MaxDist    int
	Verbose    bool
	ResultsDir string
}

// Stats tracks scan progress.
type Stats struct {
	FilesScanned atomic.Int64
	FilesSkipped atomic.Int64
	SeedsFound   atomic.Int64
	Errors       atomic.Int64
}

// Scanner walks directories and searches for seed phrases.
type Scanner struct {
	cfg       Config
	validator *mnemonic.Validator
	writer    *output.Writer
	stats     Stats
}

// New creates a scanner instance.
func New(cfg Config) (*Scanner, error) {
	if cfg.RootPath == "" {
		return nil, fmt.Errorf("root path is required")
	}
	if cfg.Workers <= 0 {
		cfg.Workers = runtime.NumCPU()
	}
	if cfg.MaxFileMB <= 0 {
		cfg.MaxFileMB = 100
	}
	if cfg.ResultsDir == "" {
		cfg.ResultsDir = "results"
	}

	writer, err := output.NewWriter(cfg.ResultsDir)
	if err != nil {
		return nil, err
	}

	reg := mnemonic.NewRegistry()
	validator := mnemonic.NewValidator(reg, cfg.Fuzzy, cfg.MaxDist)

	return &Scanner{
		cfg:       cfg,
		validator: validator,
		writer:    writer,
	}, nil
}

// Run starts recursive scan without depth limit.
func (s *Scanner) Run() error {
	root, err := filepath.Abs(s.cfg.RootPath)
	if err != nil {
		return err
	}
	info, err := os.Stat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return s.scanFile(root)
	}

	jobs := make(chan string, s.cfg.Workers*2)
	var wg sync.WaitGroup

	for i := 0; i < s.cfg.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range jobs {
				if err := s.scanFile(path); err != nil && s.cfg.Verbose {
					fmt.Fprintf(os.Stderr, "error: %s: %v\n", path, err)
				}
			}
		}()
	}

	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			s.stats.Errors.Add(1)
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "node_modules" || name == "results" {
				return filepath.SkipDir
			}
			return nil
		}
		if !extract.ShouldScan(path) {
			s.stats.FilesSkipped.Add(1)
			return nil
		}
		jobs <- path
		return nil
	})

	close(jobs)
	wg.Wait()

	if err := s.writer.Flush(); err != nil {
		return err
	}
	return walkErr
}

func (s *Scanner) scanFile(path string) error {
	maxBytes := s.cfg.MaxFileMB * 1024 * 1024
	text, err := extract.Extract(path, maxBytes)
	if err != nil {
		s.stats.FilesSkipped.Add(1)
		return nil
	}
	s.stats.FilesScanned.Add(1)

	matches := FindCandidates(text, s.validator)
	for _, m := range matches {
		if err := s.writer.Write(m.Phrase, path, string(m.Language), m.Corrected); err != nil {
			return err
		}
		s.stats.SeedsFound.Add(1)
	}
	return nil
}

// Stats returns current scan statistics.
func (s *Scanner) Stats() Stats {
	return s.stats
}

// Close closes output files.
func (s *Scanner) Close() error {
	return s.writer.Close()
}
