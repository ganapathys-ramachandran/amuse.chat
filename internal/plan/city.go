package plan

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// City is a GeoNames place with 15,000 or more people, or a regional seat.
type City struct {
	ID, Name, ASCII, Region, County, CC, Country string
	Lat, Lon                                     float64
	Pop                                          int
	Postal                                       string // empty when none is reliable
	rateZip                                      string // US only
}

func (c City) Label() string {
	if c.Region == "" || c.Region == c.Name {
		return c.Name + ", " + c.Country
	}
	return c.Name + ", " + c.Region + ", " + c.Country
}

func loadCities() ([]City, error) {
	b, err := files.ReadFile("data/cities.tsv")
	if err != nil {
		return nil, err
	}
	var out []City
	for i, line := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 12 {
			return nil, fmt.Errorf("cities.tsv line %d: %d fields", i+1, len(f))
		}
		c := City{ID: f[0], Name: f[1], ASCII: f[2], Region: f[3], County: f[4], CC: f[5], Country: f[6], Postal: f[10], rateZip: f[11]}
		var e1, e2, e3 error
		c.Lat, e1 = strconv.ParseFloat(f[7], 64)
		c.Lon, e2 = strconv.ParseFloat(f[8], 64)
		c.Pop, e3 = strconv.Atoi(f[9])
		if e1 != nil || e2 != nil || e3 != nil {
			return nil, fmt.Errorf("cities.tsv line %d: bad number", i+1)
		}
		out = append(out, c)
	}
	return out, nil
}

// aliases fixes names where the travel meaning isn't the best text match.
var aliases = map[string]string{
	"bali": "Denpasar, Bali", // there is also a Bāli in India
	"nyc":  "New York City",
	"uk":   "United Kingdom",
	"usa":  "United States",
}

// Search returns up to limit places, best match first. Text after a comma
// narrows by region or country. Region and country names also match.
func (d *Data) Search(q string, limit int) []City {
	if full, ok := aliases[strings.ToLower(strings.TrimSpace(q))]; ok {
		q = full
	}
	var parts []string
	for _, p := range strings.Split(strings.ToLower(q), ",") {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 || len(q) > 200 {
		return nil
	}
	var groups [4][]City // d.cities is by population, so each group stays in that order
next:
	for _, c := range d.cities {
		name, ascii, region, country := strings.ToLower(c.Name), strings.ToLower(c.ASCII), strings.ToLower(c.Region), strings.ToLower(c.Country)
		for _, p := range parts[1:] {
			if !strings.HasPrefix(region, p) && !strings.HasPrefix(country, p) && strings.ToLower(c.CC) != p {
				continue next
			}
		}
		g := -1
		switch p := parts[0]; {
		case name == p || ascii == p:
			g = 0
		case region == p || country == p:
			g = 1
		case strings.HasPrefix(name, p) || strings.HasPrefix(ascii, p):
			g = 2
		case strings.HasPrefix(region, p) || strings.HasPrefix(country, p):
			g = 3
		}
		if g >= 0 && len(groups[g]) < limit {
			groups[g] = append(groups[g], c)
		}
	}
	var out []City
	for _, g := range groups {
		out = append(out, g...)
	}
	return out[:min(limit, len(out))]
}

func (d *Data) Find(q string) (City, bool) {
	if m := d.Search(q, 1); len(m) > 0 {
		return m[0], true
	}
	return City{}, false
}

// areas picks the city itself, a place close by and a smaller place farther out.
func (d *Data) areas(c City, location string) []Area {
	type near struct {
		City
		km float64
	}
	var close, out []near
	for _, x := range d.cities {
		if x.CC != c.CC || x.ID == c.ID || x.Name == c.Name || math.Abs(x.Lat-c.Lat) > 0.4 {
			continue
		}
		switch km := distance(c, x); {
		case km >= 1.5 && km < 8:
			close = append(close, near{x, km})
		case km >= 8 && km <= 35 && x.Pop > 0 && x.Pop < max(c.Pop/4, 30000):
			out = append(out, near{x, km})
		}
	}
	area := func(x City, note string) Area {
		county := x.County
		if county == "" || county == x.Name {
			county = x.Region
		}
		if county == x.Name || county == "" {
			county = x.Country
		} else {
			county += ", " + x.Country
		}
		return Area{City: x.Name, Zip: x.Postal, County: county, Note: note, rate: d.rates[x.rateZip]}
	}
	all := []Area{area(c, "The main city. The simplest base for a first visit.")}
	if len(close) > 0 { // most populous
		all = append(all, area(close[0].City, fmt.Sprintf("About %.0f km from the city center point.", close[0].km)))
	}
	if len(out) > 0 {
		sort.SliceStable(out, func(i, j int) bool { return out[i].km < out[j].km })
		a := area(out[0].City, fmt.Sprintf("A smaller place about %.0f km out.", out[0].km))
		if location == "quiet" || location == "nature" {
			all = append([]Area{a}, all...)
		} else {
			all = append(all, a)
		}
	}
	return all
}

func distance(a, b City) float64 {
	r := math.Pi / 180
	h := math.Pow(math.Sin((b.Lat-a.Lat)*r/2), 2) + math.Cos(a.Lat*r)*math.Cos(b.Lat*r)*math.Pow(math.Sin((b.Lon-a.Lon)*r/2), 2)
	return 2 * 6371 * math.Asin(math.Sqrt(h))
}
