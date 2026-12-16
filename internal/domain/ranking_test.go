package domain

import (
	"math"
	"testing"
)

func TestRankRiders(t *testing.T) {
	const eps = 1e-6

	t.Run("calculates Max-Ratio score and sorts deterministically with tie-breakers", func(t *testing.T) {
		riders := []RiderStats{
			{FullName: "Jan Kowalski", Starts: 50, Points: 100, Average: 2.000},
			{FullName: "Adam Nowak", Starts: 50, Points: 100, Average: 2.000},
			{FullName: "Bartosz Zmarzlik", Starts: 100, Points: 250, Average: 2.500},
		}

		// For Zmarzlik:
		// normAvg = 2.5/2.5 = 1.0, normPts = 250/250 = 1.0, normSt = 100/100 = 1.0 -> Score = 100.0
		// For Adam Nowak and Jan Kowalski:
		// normAvg = 2.0/2.5 = 0.8, normPts = 100/250 = 0.4, normSt = 50/100 = 0.5
		// Score = (0.50*0.8 + 0.30*0.4 + 0.20*0.5) * 100 = (0.40 + 0.12 + 0.10) * 100 = 62.0
		got, err := RankRiders(riders, DefaultWeights())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(got) != 3 {
			t.Fatalf("got %d riders, want 3", len(got))
		}

		wantOrder := []struct {
			name  string
			score float64
		}{
			{name: "Bartosz Zmarzlik", score: 100.0},
			{name: "Adam Nowak", score: 62.0},
			{name: "Jan Kowalski", score: 62.0},
		}

		for i, want := range wantOrder {
			if got[i].FullName != want.name {
				t.Errorf("index %d: got rider %q, want %q", i, got[i].FullName, want.name)
			}
			if math.Abs(got[i].Score-want.score) > eps {
				t.Errorf("index %d (%s): got score %.6f, want %.6f", i, got[i].FullName, got[i].Score, want.score)
			}
		}
	})

	t.Run("breaks score tie using higher average before name", func(t *testing.T) {
		weights := Weights{Average: 0.5, Points: 0.5, Starts: 0.0}
		riders := []RiderStats{
			// normAvg = 1.0/2.0 = 0.5, normPts = 100/100 = 1.0 -> Score = (0.25 + 0.50) * 100 = 75.0
			{FullName: "Zawodnik A", Starts: 40, Points: 100, Average: 1.000},
			// normAvg = 2.0/2.0 = 1.0, normPts = 50/100 = 0.5 -> Score = (0.50 + 0.25) * 100 = 75.0
			{FullName: "Zawodnik B", Starts: 40, Points: 50, Average: 2.000},
		}

		got, err := RankRiders(riders, weights)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(got) != 2 {
			t.Fatalf("got %d riders, want 2", len(got))
		}

		if got[0].FullName != "Zawodnik B" {
			t.Errorf("expected higher average rider Zawodnik B first, got %q", got[0].FullName)
		}
		if got[1].FullName != "Zawodnik A" {
			t.Errorf("expected lower average rider Zawodnik A second, got %q", got[1].FullName)
		}
	})

	t.Run("returns errors on empty or zero-maximum inputs", func(t *testing.T) {
		cases := []struct {
			name   string
			riders []RiderStats
		}{
			{
				name:   "nil riders slice",
				riders: nil,
			},
			{
				name:   "empty riders slice",
				riders: []RiderStats{},
			},
			{
				name: "zero average maximum",
				riders: []RiderStats{
					{FullName: "Rider 1", Starts: 10, Points: 20, Average: 0.0},
				},
			},
			{
				name: "zero points maximum",
				riders: []RiderStats{
					{FullName: "Rider 1", Starts: 10, Points: 0, Average: 1.5},
				},
			},
			{
				name: "zero starts maximum",
				riders: []RiderStats{
					{FullName: "Rider 1", Starts: 0, Points: 10, Average: 1.5},
				},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := RankRiders(tc.riders, DefaultWeights())
				if err == nil {
					t.Errorf("case %q: expected error, got nil (result: %+v)", tc.name, got)
				}
			})
		}
	})
}