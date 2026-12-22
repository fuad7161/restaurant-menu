package server

import "time"

// countryZones is the time zone of each country a restaurant can pick (i18n.Countries): each has
// one. A restaurant's opening hours, "today" on the dashboard and closing report, the busiest
// hours, receipts and exports all use its country's zone. "Other" (XX) and unknown countries use
// Bangladesh time, which is also Bosho's own time (admin pages, plans).
var countryZones = map[string]string{
	"BD": "Asia/Dhaka", "IN": "Asia/Kolkata", "SA": "Asia/Riyadh", "AE": "Asia/Dubai", "QA": "Asia/Qatar",
	"KW": "Asia/Kuwait", "BH": "Asia/Bahrain", "OM": "Asia/Muscat", "JO": "Asia/Amman", "LB": "Asia/Beirut",
	"EG": "Africa/Cairo", "IQ": "Asia/Baghdad", "SY": "Asia/Damascus", "YE": "Asia/Aden", "PS": "Asia/Hebron",
	"MA": "Africa/Casablanca", "DZ": "Africa/Algiers", "TN": "Africa/Tunis", "LY": "Africa/Tripoli",
	"SD": "Africa/Khartoum", "MR": "Africa/Nouakchott",
}

// zoneLocs holds the loaded zones (the zone data is built into the binary, see time/tzdata).
var zoneLocs = func() map[string]*time.Location {
	m := map[string]*time.Location{}
	for c, z := range countryZones {
		if l, err := time.LoadLocation(z); err == nil {
			m[c] = l
		}
	}
	return m
}()

// Zone is the IANA name of the restaurant's time zone, for SQL `AT TIME ZONE` (a fixed value
// from countryZones, never user input).
func (r Restaurant) Zone() string {
	if _, ok := zoneLocs[r.Country]; ok {
		return countryZones[r.Country]
	}
	return "Asia/Dhaka"
}

// Loc is the restaurant's time zone.
func (r Restaurant) Loc() *time.Location {
	if l, ok := zoneLocs[r.Country]; ok {
		return l
	}
	return dhaka
}

// Now is the current time where the restaurant is.
func (r Restaurant) Now() time.Time { return time.Now().In(r.Loc()) }

// DayStart is midnight today where the restaurant is, as Unix seconds.
func (r Restaurant) DayStart() int64 {
	t := r.Now()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()).Unix()
}
