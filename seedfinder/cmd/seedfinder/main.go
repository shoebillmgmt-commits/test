package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/seedfinder/seedfinder/internal/scanner"
)

func main() {
	path := flag.String("path", "", "Root directory or file to scan (required)")
	workers := flag.Int("workers", 0, "Number of parallel workers (default: CPU count)")
	maxFileMB := flag.Int64("max-file-mb", 100, "Skip files larger than this size in MB")
	fuzzy := flag.Bool("fuzzy", true, "Enable fuzzy word matching (typo correction)")
	maxDist := flag.Int("max-dist", 2, "Maximum Levenshtein distance for fuzzy matching")
	verbose := flag.Bool("verbose", false, "Print progress and errors to stderr")
	results := flag.String("results", "results", "Output directory for seeds.txt and seeds_full.txt")
	flag.Parse()

	if *path == "" {
		fmt.Fprintln(os.Stderr, "Error: -path is required")
		flag.Usage()
		os.Exit(1)
	}

	cfg := scanner.Config{
		RootPath:   *path,
		Workers:    *workers,
		MaxFileMB:  *maxFileMB,
		Fuzzy:      *fuzzy,
		MaxDist:    *maxDist,
		Verbose:    *verbose,
		ResultsDir: *results,
	}

	s, err := scanner.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "init error: %v\n", err)
		os.Exit(1)
	}
	defer s.Close()

	start := time.Now()
	if *verbose {
		fmt.Fprintf(os.Stderr, "Scanning: %s\n", *path)
		w := cfg.Workers
		if w <= 0 {
			w = runtime.NumCPU()
		}
		fmt.Fprintf(os.Stderr, "Workers: %d | Fuzzy: %v | Max distance: %d\n", w, cfg.Fuzzy, cfg.MaxDist)
	}

	if err := s.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
		os.Exit(1)
	}

	elapsed := time.Since(start)
	stats := s.Stats()
	fmt.Printf("Done in %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("Files scanned: %d | Skipped: %d | Seeds found: %d | Errors: %d\n",
		stats.FilesScanned.Load(),
		stats.FilesSkipped.Load(),
		stats.SeedsFound.Load(),
		stats.Errors.Load(),
	)
	fmt.Printf("Results saved to: %s/seeds.txt and %s/seeds_full.txt\n", *results, *results)
}
