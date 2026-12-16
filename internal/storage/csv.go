package storage

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/Dakaro/speedway-tiers/internal/domain"
)

func WriteRankedCSV(filePath string, riders []domain.RankedRider) error {
	if len(riders) == 0 {
		return fmt.Errorf("cannot write empty ranked riders slice to %s", filePath)
	}

	sorted := make([]domain.RankedRider, len(riders))
	copy(sorted, riders)

	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Score != sorted[j].Score {
			return sorted[i].Score > sorted[j].Score
		}
		if sorted[i].Average != sorted[j].Average {
			return sorted[i].Average > sorted[j].Average
		}
		return sorted[i].FullName < sorted[j].FullName
	})

	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}

	tmpFile, err := os.CreateTemp(dir, ".ranking-*.csv.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer func() {
		_ = os.Remove(tmpPath)
	}()

	writer := csv.NewWriter(tmpFile)

	header := []string{"full_name", "starts", "points", "average", "score"}
	if err := writer.Write(header); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("write csv header: %w", err)
	}

	for _, r := range sorted {
		record := []string{
			r.FullName,
			strconv.Itoa(r.Starts),
			strconv.Itoa(r.Points),
			strconv.FormatFloat(r.Average, 'f', 3, 64),
			strconv.FormatFloat(r.Score, 'f', 2, 64),
		}
		if err := writer.Write(record); err != nil {
			_ = tmpFile.Close()
			return fmt.Errorf("write csv row for %s: %w", r.FullName, err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("flush csv writer: %w", err)
	}

	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}

	if err := os.Rename(tmpPath, filePath); err != nil {
		return fmt.Errorf("rename %s to %s: %w", tmpPath, filePath, err)
	}

	return nil
}