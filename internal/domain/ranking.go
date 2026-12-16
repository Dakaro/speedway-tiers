package domain

import (
	"fmt"
	"sort"
)

type Weights struct {
	Average float64
	Points  float64
	Starts  float64
}

func DefaultWeights() Weights {
	return Weights{
		Average: 0.50,
		Points:  0.30,
		Starts:  0.20,
	}
}

type RankedRider struct {
	RiderStats
	Score float64
}

func RankRiders(riders []RiderStats, w Weights) ([]RankedRider, error) {
	if len(riders) == 0 {
		return nil, fmt.Errorf("cannot rank empty riders slice")
	}

	var maxAvg, maxPts, maxSt float64
	for _, r := range riders {
		if r.Average > maxAvg {
			maxAvg = r.Average
		}
		if float64(r.Points) > maxPts {
			maxPts = float64(r.Points)
		}
		if float64(r.Starts) > maxSt {
			maxSt = float64(r.Starts)
		}
	}

	if maxAvg == 0 || maxPts == 0 || maxSt == 0 {
		return nil, fmt.Errorf("invalid zero maximum in riders slice")
	}

	ranked := make([]RankedRider, 0, len(riders))
	for _, r := range riders {
		normAvg := r.Average / maxAvg
		normPts := float64(r.Points) / maxPts
		normSt := float64(r.Starts) / maxSt

		score := (w.Average*normAvg + w.Points*normPts + w.Starts*normSt) * 100.0
		ranked = append(ranked, RankedRider{
			RiderStats: r,
			Score:      score,
		})
	}

	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].Score != ranked[j].Score {
			return ranked[i].Score > ranked[j].Score
		}
		if ranked[i].Average != ranked[j].Average {
			return ranked[i].Average > ranked[j].Average
		}
		return ranked[i].FullName < ranked[j].FullName
	})

	return ranked, nil
}