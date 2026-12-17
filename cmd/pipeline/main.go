package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"time"

	"github.com/Dakaro/speedway-tiers/internal/domain"
	"github.com/Dakaro/speedway-tiers/internal/ingestion"
	"github.com/Dakaro/speedway-tiers/internal/storage"
)

const (
	targetURL      = "https://ekstraliga.pl/se/lista-klasyfikacyjna/pgee/2026"
	outputCSVPath  = "data/pgee_2026_classification.csv"
	siteDirPath    = "docs"
	requestTimeout = 15 * time.Second
	maxResponseSz  = 10 * 1024 * 1024
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	if _, err := os.Stat(siteDirPath); err != nil {
		return fmt.Errorf("check frontend directory %q: %w", siteDirPath, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	fetcher := ingestion.NewFetcher(
		requestTimeout,
		"Mozilla/5.0 (compatible; speedway-tiers/0.1)",
		maxResponseSz,
	)

	body, err := fetcher.Fetch(ctx, targetURL)
	if err != nil {
		return fmt.Errorf("fetch classification page: %w", err)
	}

	rawRiders, err := ingestion.ParseClassification(bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("parse classification: %w", err)
	}

	ranked, err := domain.RankRiders(rawRiders, domain.DefaultWeights())
	if err != nil {
		return fmt.Errorf("rank riders: %w", err)
	}

	if err := storage.WriteRankedCSV(outputCSVPath, ranked); err != nil {
		return fmt.Errorf("write ranking csv: %w", err)
	}

	fmt.Printf("saved %d ranked riders -> %s (site dir: %s)\n", len(ranked), outputCSVPath, siteDirPath)
	return nil
}