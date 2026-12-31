package plan

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

var today = time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

func good() Request {
	return Request{Place: "San Diego", Depart: time.Date(2027, 5, 30, 0, 0, 0, 0, time.UTC), Nights: 4, Adults: 2, Kids: 2,
		Age: "kid", Location: "beach", Stay: "kitchen", Food: "familiar", Origin: "Chicago, IL"}
}

func TestBuildCosts(t *testing.T) {
	d, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	p, err := d.Build(good(), today)
	if err != nil {
		t.Fatal(err)
	}
	c := p.Choices[0]
	// Two May nights at 208 and two June nights at 249; meals 86 x 3 people-equivalents x 4.5 days.
	if c.Hotel != 914 || c.Meals != 1161 || p.OneWay == 0 || p.Flights != p.OneWay*8 || c.Total != 914+1161+p.Flights {
		t.Errorf("choice %+v, flights %d, one way %d", c, p.Flights, p.OneWay)
	}
	if !c.Match || p.Choices[2].Match || len(p.Days) != 5 {
		t.Errorf("preference order or days wrong: %+v", p)
	}
}

func TestEveryPlaceBuilds(t *testing.T) {
	d, _ := Load()
	for _, pl := range d.places {
		for _, l := range Locations {
			for _, a := range Ages {
				r := good()
				r.Place, r.Location, r.Age, r.Nights, r.Origin = d.byID(pl.ID).Label(), l.Key, a.Key, 10, ""
				p, err := d.Build(r, today)
				if err != nil {
					t.Fatal(pl.ID, err)
				}
				if !p.Curated || p.Name != pl.Name {
					t.Fatalf("%s resolved to %s", pl.Name, p.Name)
				}
				seen := map[string]bool{}
				for _, day := range p.Days {
					if seen[day.Title] || day.Morning == "" {
						t.Errorf("%s: repeated or empty day %q", pl.ID, day.Title)
					}
					seen[day.Title] = true
				}
				if p.Flights != 0 || p.NoFare {
					t.Error("driving has a flight cost")
				}
			}
		}
	}
}

func TestInvalid(t *testing.T) {
	d, _ := Load()
	for name, f := range map[string]func(*Request){
		"place": func(r *Request) { r.Place = "zzqx" }, "past": func(r *Request) { r.Depart = today.AddDate(0, 0, -1) },
		"too far": func(r *Request) { r.Depart = today.AddDate(3, 0, 0) }, "price": func(r *Request) { r.HotelPrice = -1 }, "nights": func(r *Request) { r.Nights = 11 },
		"adults": func(r *Request) { r.Adults = 0 }, "kids": func(r *Request) { r.Kids = -1 },
		"food": func(r *Request) { r.Food = "x" }, "origin": func(r *Request) { r.Origin = "x" },
	} {
		r := good()
		f(&r)
		if _, err := d.Build(r, today); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func (d *Data) byID(id string) City {
	for _, c := range d.cities {
		if c.ID == id {
			return c
		}
	}
	return City{}
}

func TestSearch(t *testing.T) {
	d, _ := Load()
	for q, want := range map[string]string{"paris": "France", "Paris, Texas": "United States", "cancun": "Mexico", "london, ca": "Canada", "Bali": "Indonesia", "Iceland": "Iceland", "tokyo": "Japan", "Washington": "United States", "nairobi": "Kenya"} {
		if c, ok := d.Find(q); !ok || c.Country != want {
			t.Errorf("%s: got %s", q, c.Label())
		}
	}
	if _, ok := d.Find(" , "); ok {
		t.Error("blank search matched")
	}
}

func TestWorldwidePrices(t *testing.T) {
	d, _ := Load()
	r := good()
	r.Place, r.Origin = "Lisbon", ""
	p, err := d.Build(r, today)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range p.Choices {
		if c.Priced {
			t.Errorf("%s has a price with no source", c.City)
		}
	}
	r.HotelPrice, r.FoodPrice, r.FlightPrice = 100, 40, 500
	p, _ = d.Build(r, today)
	if c := p.Choices[0]; !c.Priced || c.Total != 400+540+2000 {
		t.Errorf("own prices: %+v", c)
	}
	r = good()
	r.Depart = RatesTo
	p, _ = d.Build(r, today)
	if p.Choices[0].Priced {
		t.Error("priced beyond the published rates")
	}
}

// A spread of places worldwide must produce usable areas.
func TestCitySample(t *testing.T) {
	d, _ := Load()
	for i, c := range d.cities {
		if i%40 != 0 {
			continue
		}
		for _, a := range d.areas(c, "quiet") {
			if a.City == "" || a.County == "" || a.where() == "" {
				t.Errorf("%s: empty area %+v", c.Label(), a)
			}
		}
	}
}

func TestTripsWithoutKids(t *testing.T) {
	d, _ := Load()
	for _, l := range Locations {
		for _, st := range Stays {
			for _, f := range Foods {
				r := good()
				r.Kids, r.Adults, r.Nights = 0, 4, 10
				r.Location, r.Stay, r.Food = l.Key, st.Key, f.Key
				p, err := d.Build(r, today)
				if err != nil {
					t.Fatal(err)
				}
				if p.Rooms != 2 {
					t.Errorf("4 adults got %d rooms", p.Rooms)
				}
				for _, c := range p.Choices {
					c.Note = ""
					if s := fmt.Sprint(c.StaySearch, c.FoodSearch, p.Days); strings.Contains(s, "kid") || strings.Contains(s, "famil") || strings.Contains(s, "playground") {
						t.Fatalf("kids wording in %s", s)
					}
				}
			}
		}
	}
}
