package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Dakaro/speedway-tiers/internal/domain"
)

func TestWriteRankedCSV(t *testing.T) {
	t.Run("sorts deterministically for git diff and writes score column", func(t *testing.T) {
		tmpDir := t.TempDir()
		outPath := filepath.Join(tmpDir, "nested", "classification.csv")

		input := []domain.RankedRider{
			{
				RiderStats: domain.RiderStats{FullName: "Jan Kowalski", Starts: 50, Points: 100, Average: 2.000},
				Score:      62.0,
			},
			{
				RiderStats: domain.RiderStats{FullName: "Bartosz Zmarzlik", Starts: 100, Points: 250, Average: 2.500},
				Score:      100.0,
			},
			{
				RiderStats: domain.RiderStats{FullName: "Adam Nowak", Starts: 50, Points: 100, Average: 2.000},
				Score:      62.0,
			},
		}

		if err := WriteRankedCSV(outPath, input); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if input[0].FullName != "Jan Kowalski" {
			t.Errorf("input slice was mutated in place; got first element %q, want %q", input[0].FullName, "Jan Kowalski")
		}

		raw, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("failed to read output file: %v", err)
		}

		want := strings.Join([]string{
			"full_name,starts,points,average,score",
			"Bartosz Zmarzlik,100,250,2.500,100.00",
			"Adam Nowak,50,100,2.000,62.00",
			"Jan Kowalski,50,100,2.000,62.00",
		}, "\n") + "\n"

		if string(raw) != want {
			t.Errorf("CSV content mismatch:\ngot:\n%s\nwant:\n%s", string(raw), want)
		}
	})

	t.Run("breaks score tie using higher average before full name", func(t *testing.T) {
		tmpDir := t.TempDir()
		outPath := filepath.Join(tmpDir, "tie_avg.csv")

		input := []domain.RankedRider{
			{
				RiderStats: domain.RiderStats{FullName: "Zawodnik Z", Starts: 40, Points: 100, Average: 1.500},
				Score:      75.0,
			},
			{
				RiderStats: domain.RiderStats{FullName: "Zawodnik A", Starts: 40, Points: 50, Average: 2.125},
				Score:      75.0,
			},
		}

		if err := WriteRankedCSV(outPath, input); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		raw, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("failed to read output file: %v", err)
		}

		want := strings.Join([]string{
			"full_name,starts,points,average,score",
			"Zawodnik A,40,50,2.125,75.00",
			"Zawodnik Z,40,100,1.500,75.00",
		}, "\n") + "\n"

		if string(raw) != want {
			t.Errorf("CSV content mismatch:\ngot:\n%s\nwant:\n%s", string(raw), want)
		}
	})

	t.Run("returns error and does not create file when riders slice is empty", func(t *testing.T) {
		tmpDir := t.TempDir()
		outPath := filepath.Join(tmpDir, "empty.csv")

		err := WriteRankedCSV(outPath, nil)
		if err == nil {
			t.Fatal("expected error for empty riders slice, got nil")
		}

		if _, statErr := os.Stat(outPath); !os.IsNotExist(statErr) {
			t.Errorf("expected no file to be created, got stat err: %v", statErr)
		}
	})
}