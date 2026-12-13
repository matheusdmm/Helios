package helios

import (
	"math"
	"strconv"
	"time"
)

type solarSite struct {
	latitude, panelKwp float64
	source             string
}

func (s *Service) solarSite() solarSite {
	w := &s.weather
	w.get(s.ctx)
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.latitude != nil {
		return solarSite{*w.latitude, s.panelKwp, "openweather"}
	}
	if validCoordinate(w.lat, 90) {
		lat, _ := strconv.ParseFloat(w.lat, 64)
		return solarSite{lat, s.panelKwp, "OPENWEATHER_LAT"}
	}
	return solarSite{}
}

type monthlyPotential struct {
	average, total *float64
	source         string
}

func (site solarSite) potential(month string) monthlyPotential {
	first, err := time.Parse("2006-01", month)
	if err != nil || site.panelKwp <= 0 {
		return monthlyPotential{}
	}
	last := first.AddDate(0, 1, -1)
	const rad = math.Pi / 180
	sinLat, cosLat := math.Sincos(site.latitude * rad)
	var total float64
	for day := first.YearDay(); day <= last.YearDay(); day++ {
		declination := 23.45 * rad * math.Sin(2*math.Pi*float64(284+day)/365)
		sinDec, cosDec := math.Sincos(declination)
		// Integrate Haurwitz clear-sky horizontal irradiance (W/m²) in
		// ten-minute solar-time bins. Local clock offsets do not affect a full day.
		const steps = 6
		for i := range 24 * steps {
			hourAngle := 2 * math.Pi * ((float64(i)+0.5)/(24*steps) - 0.5)
			cosZ := sinLat*sinDec + cosLat*cosDec*math.Cos(hourAngle)
			if cosZ > 0 {
				ghi := 1098 * cosZ * math.Exp(-0.059/cosZ)
				total += min(inverterCapacityW, site.panelKwp*ghi) / 1000 / steps
			}
		}
	}
	return monthlyPotential{new(math.Round(total/float64(last.Day())*100) / 100), new(math.Round(total*100) / 100), site.source}
}
