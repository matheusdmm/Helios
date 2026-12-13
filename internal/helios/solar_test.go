package helios

import (
	"math"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestClearSkyMonth(t *testing.T) {
	site := solarSite{-23.55, 6, "openweather"}
	feb := site.potential("2024-02")
	if *feb.average < 30 || *feb.average > 50 || math.Abs(*feb.total-29**feb.average) > 0.15 {
		t.Fatalf("February average %v total %v", *feb.average, *feb.total)
	}
	if *site.potential("2024-06").average >= *site.potential("2024-12").average {
		t.Fatal("expected lower winter potential in São Paulo")
	}
	site.panelKwp = 3
	if *site.potential("2024-02").average >= *feb.average {
		t.Fatal("panel power ignored")
	}
}

func TestSummarySolarExport(t *testing.T) {
	dir := t.TempDir()
	for _, day := range []string{"2024-02-01", "2024-02-29", "2024-03-01"} {
		writeFixture(t, filepath.Join(dir, day+".jsonl"), `{"updatedAt":1706745600000,"energyTodayKwh":20}`+"\n")
	}
	s, err := NewService(Config{DataDir: dir, Location: time.UTC, WeatherKey: "test", Latitude: "-23", Longitude: "-46", PanelKwp: 6}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	requests := 0
	s.weather.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		return response(200, `{"city":{"coord":{"lat":-23.55}}}`), nil
	})
	export := func(scope string) []string {
		var buf strings.Builder
		if err := s.Export(scope).Write(&buf); err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(buf.String()), "\r\n")
	}
	if strings.Contains(export("all")[0], "clear_sky") || requests != 0 {
		t.Fatal("backup must remain independent of weather")
	}
	lines := export("summary")
	if requests != 1 || len(lines) != 4 || !strings.Contains(lines[0], "clear_sky_month_avg_kwh_per_day") {
		t.Fatalf("summary %v, requests %d", lines, requests)
	}
	for _, line := range lines[1:] {
		want := (solarSite{-23.55, 6, "openweather"}).potential(line[:7])
		if !strings.HasSuffix(line, ";"+numericCell(want.average)+";"+numericCell(want.total)+";openweather") {
			t.Fatal(line)
		}
	}
	s.weather.key, s.weather.latitude = "", nil
	if !strings.HasSuffix(export("summary")[1], ";OPENWEATHER_LAT") {
		t.Fatal("missing offline fallback")
	}
	s.weather.lat = ""
	if !strings.HasSuffix(export("summary")[1], ";;;") {
		t.Fatal("missing location should leave cells empty")
	}
}
