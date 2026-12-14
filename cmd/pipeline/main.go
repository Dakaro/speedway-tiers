package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Dakaro/speedway-tiers/internal/ingestion"
)

const (
	targetURL      = "https://ekstraliga.pl/se/lista-klasyfikacyjna/pgee/2026"
	requestTimeout = 15 * time.Second
	maxResponseSz  = 10 * 1024 * 1024 // 10 MB
	outFilePath    = "tmp/sample.html"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	fetcher := ingestion.NewFetcher(
		requestTimeout,
		"Mozilla/5.0 (compatible; speedway-tiers/0.1)",
		maxResponseSz,
	)

	body, err := fetcher.Fetch(ctx, targetURL)
	if err != nil {
		return fmt.Errorf("fetch page: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(outFilePath), 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	if err := os.WriteFile(outFilePath, body, 0o644); err != nil {
		return fmt.Errorf("write sample file: %w", err)
	}

	fmt.Printf("fetched %d bytes -> %s\n", len(body), outFilePath)
	return nil
}