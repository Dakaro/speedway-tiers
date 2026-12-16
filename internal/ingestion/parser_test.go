package ingestion

import (
	"strings"
	"testing"

	"github.com/Dakaro/speedway-tiers/internal/domain"
)

func TestParseClassification(t *testing.T) {
	t.Run("parses valid classification rows and separates first and last name", func(t *testing.T) {
		html := `
		<table>
			<thead>
				<tr><th>Poz</th><th>Zawodnik</th></tr>
			</thead>
			<tbody>
				<tr>
					<td>1.</td>
					<td>
						<a class="rider-wrap" href="/se/zawodnicy/97/2026/pgee">
							<div><img alt="Bartosz Zmarzlik" src="avatar.jpg"></div>
							<div>Bartosz<span class="uppercase">Zmarzlik</span></div>
						</a>
					</td>
					<td>LUB</td>
					<td>Tak</td>
					<td>18</td>
					<td>234</td>
					<td>7</td>
					<td>241</td>
					<td>94</td>
					<td>2.564</td>
				</tr>
				<tr>
					<td>2.</td>
					<td>
						<a class="rider-wrap" href="/se/zawodnicy/100/2026/pgee">
							<div><img alt="Jan Kowalski" src="avatar2.jpg"></div>
							<div>Jan<span class="uppercase">Kowalski</span></div>
						</a>
					</td>
					<td>WRO</td>
					<td>Tak</td>
					<td>16</td>
					<td>180</td>
					<td>12</td>
					<td>192</td>
					<td>80</td>
					<td>2,400</td>
				</tr>
			</tbody>
		</table>`

		got, err := ParseClassification(strings.NewReader(html))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		want := []domain.RiderStats{
			{
				FullName: "Bartosz Zmarzlik",
				Points:   234,
				Starts:   94,
				Average:  2.564,
			},
			{
				FullName: "Jan Kowalski",
				Points:   180,
				Starts:   80,
				Average:  2.400,
			},
		}

		if len(got) != len(want) {
			t.Fatalf("got %d riders, want %d", len(got), len(want))
		}

		for i := range want {
			if got[i] != want[i] {
				t.Errorf("row %d: got %+v, want %+v", i, got[i], want[i])
			}
		}
	})

	t.Run("returns error when no rider rows are found", func(t *testing.T) {
		html := `<table><tbody><tr><td>Brak danych</td></tr></tbody></table>`

		_, err := ParseClassification(strings.NewReader(html))
		if err == nil {
			t.Fatal("expected error for empty classification table, got nil")
		}
	})

	t.Run("returns error on invalid numeric cell", func(t *testing.T) {
		html := `
		<table>
			<tbody>
				<tr>
					<td>1.</td>
					<td><a class="rider-wrap"><div></div><div>Bartosz<span>Zmarzlik</span></div></a></td>
					<td>LUB</td>
					<td>Tak</td>
					<td>18</td>
					<td>N/A</td>
					<td>7</td>
					<td>241</td>
					<td>94</td>
					<td>2.564</td>
				</tr>
			</tbody>
		</table>`

		_, err := ParseClassification(strings.NewReader(html))
		if err == nil {
			t.Fatal("expected error for invalid points value, got nil")
		}
		if !strings.Contains(err.Error(), "Bartosz Zmarzlik") {
			t.Errorf("expected error message to include rider name, got: %v", err)
		}
	})
}