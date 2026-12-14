package ingestion

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/Dakaro/speedway-tiers/internal/domain"
)

const (
	colRider   = 1
	colPoints  = 5
	colStarts  = 8
	colAverage = 9
	minColumns = 10
)

func ParseClassification(r io.Reader) ([]domain.RiderStats, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("parse html document: %w", err)
	}

	var stats []domain.RiderStats
	var parseErr error

	doc.Find("tbody tr").EachWithBreak(func(rowIdx int, tr *goquery.Selection) bool {
		cells := tr.Find("td")
		if cells.Length() < minColumns {
			return true // pomijamy nietypowe wiersze, jeśli wystąpią
		}

		fullName := extractRiderName(cells.Eq(colRider))
		if fullName == "" {
			parseErr = fmt.Errorf("row %d: empty rider name", rowIdx)
			return false
		}

		points, err := parseIntCell(cells.Eq(colPoints))
		if err != nil {
			parseErr = fmt.Errorf("row %d (%s) points: %w", rowIdx, fullName, err)
			return false
		}

		starts, err := parseIntCell(cells.Eq(colStarts))
		if err != nil {
			parseErr = fmt.Errorf("row %d (%s) starts: %w", rowIdx, fullName, err)
			return false
		}

		avg, err := parseFloatCell(cells.Eq(colAverage))
		if err != nil {
			parseErr = fmt.Errorf("row %d (%s) average: %w", rowIdx, fullName, err)
			return false
		}

		stats = append(stats, domain.RiderStats{
			FullName: fullName,
			Points:   points,
			Starts:   starts,
			Average:  avg,
		})
		return true
	})

	if parseErr != nil {
		return nil, parseErr
	}

	if len(stats) == 0 {
		return nil, fmt.Errorf("no rider rows found in classification table")
	}

	return stats, nil
}

func extractRiderName(td *goquery.Selection) string {
	// W HTML imię i nazwisko wyglądają tak:
	// <div>Bartosz<span class="uppercase">Zmarzlik</span></div>
	nameDiv := td.Find("a.rider-wrap div").Last()
	if nameDiv.Length() == 0 {
		return strings.Join(strings.Fields(td.Text()), " ")
	}

	lastName := strings.TrimSpace(nameDiv.Find("span").Text())
	clone := nameDiv.Clone()
	clone.Find("span").Remove()
	firstName := strings.TrimSpace(clone.Text())

	return strings.Join(strings.Fields(firstName+" "+lastName), " ")
}

func parseIntCell(td *goquery.Selection) (int, error) {
	raw := strings.TrimSpace(td.Text())
	val, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid integer %q: %w", raw, err)
	}
	return val, nil
}

func parseFloatCell(td *goquery.Selection) (float64, error) {
	raw := strings.TrimSpace(td.Text())
	raw = strings.ReplaceAll(raw, ",", ".")
	val, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid float %q: %w", raw, err)
	}
	return val, nil
}