// Package plan builds family trip plans from public hotel, meal and fare data.
package plan

import (
	"bytes"
	"embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed data
var files embed.FS

// The hotel and meal rates cover this period only.
var (
	RatesFrom = time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	RatesTo   = time.Date(2027, 9, 30, 0, 0, 0, 0, time.UTC)
)

type Area struct {
	City, Zip, County, Note string // Zip is empty when none is reliable
	Tags                    []string
	rate                    // zero where no public rate is available
}

type Place struct {
	ID, Name, Market string
	Areas            []Area
}

type Data struct {
	places  map[string]Place // hand-written, by city ID
	cities  []City           // most populous first
	rates   map[string]rate  // US only, by ZIP
	Origins []string
	fares   map[[2]string]int // origin, market: average one-way fare
}

type rate struct {
	lodging [13]int
	meals   int
}

type Option struct{ Key, Label string }

var (
	Locations = []Option{{"sights", "Near the sights"}, {"walkable", "Walkable, less driving"}, {"beach", "Beach"}, {"nature", "Parks and nature"}, {"quiet", "Quiet at night"}}
	Stays     = []Option{{"room", "One family room"}, {"kitchen", "Place with a kitchen"}, {"two", "Two connecting rooms"}}
	Foods     = []Option{{"familiar", "Simple food for picky eaters"}, {"local", "Try local food"}, {"vegetarian", "Vegetarian"}, {"allergy", "Allergy-friendly"}, {"halal", "Halal"}}
	Ages      = []Option{{"little", "Under 5"}, {"kid", "5 to 12"}, {"teen", "Teens"}}
)

type Request struct {
	Place                     string // free text, such as "Lisbon" or "Paris, France"
	Depart                    time.Time
	Nights, Adults, Kids      int
	Age, Location, Stay, Food string
	Origin                    string // empty when none is chosen
	// Optional prices in USD that replace the public figures. Zero means not given.
	HotelPrice, FoodPrice, FlightPrice int // per room-night, per adult-day, per person round trip
}

type Choice struct {
	Area
	Match                  bool
	Hotel, Meals, Total    int
	Nightly                int  // average for the stay, all rooms
	Priced                 bool // hotel and food are both known
	StaySearch, FoodSearch string
}

type Day struct {
	Date                    time.Time
	Title, Morning, Evening string
}

type Plan struct {
	Name          string
	Curated       bool // areas were chosen by hand
	Return        time.Time
	Rooms, OneWay int
	Flights       int
	NoFare        bool // an origin was chosen, but DOT lists no average for the route
	Choices       []Choice
	Days          []Day
}

func Load() (*Data, error) {
	d := &Data{fares: map[[2]string]int{}, places: map[string]Place{}, rates: map[string]rate{}}
	var places []Place
	b, err := files.ReadFile("data/places.json")
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &places); err != nil {
		return nil, err
	}
	county := map[string]string{}
	// rates.csv is second because it has the right county for hand-picked ZIPs.
	for _, name := range []string{"data/us_rates.csv", "data/rates.csv"} {
		rows, err := table(name)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			var v rate
			for k, m := range []int{10, 11, 12, 1, 2, 3, 4, 5, 6, 7, 8, 9} {
				if v.lodging[m], err = strconv.Atoi(r[2+k]); err != nil {
					return nil, err
				}
			}
			if v.meals, err = strconv.Atoi(r[14]); err != nil {
				return nil, err
			}
			d.rates[r[0]], county[r[0]] = v, r[1]
		}
	}
	for _, p := range places {
		for j := range p.Areas {
			a := &p.Areas[j]
			v, ok := d.rates[a.Zip]
			if !ok {
				return nil, fmt.Errorf("no rate for ZIP %s", a.Zip)
			}
			a.rate, a.County = v, county[a.Zip]
		}
		d.places[p.ID] = p
	}
	if d.cities, err = loadCities(); err != nil {
		return nil, err
	}
	fares, err := table("data/fares.csv")
	if err != nil {
		return nil, err
	}
	for _, r := range fares {
		if d.fares[[2]string{r[0], r[1]}], err = strconv.Atoi(r[2]); err != nil {
			return nil, err
		}
		if !slices.Contains(d.Origins, r[0]) {
			d.Origins = append(d.Origins, r[0])
		}
	}
	sort.Strings(d.Origins)
	return d, nil
}

func table(name string) ([][]string, error) {
	b, err := files.ReadFile(name)
	if err != nil {
		return nil, err
	}
	rows, err := csv.NewReader(bytes.NewReader(b)).ReadAll()
	if err != nil || len(rows) == 0 {
		return nil, fmt.Errorf("%s: unreadable or empty: %w", name, err)
	}
	return rows[1:], nil
}

func label(opts []Option, key string) string {
	for _, o := range opts {
		if o.Key == key {
			return o.Label
		}
	}
	return ""
}

// Build validates r and returns a plan. Its errors are safe to show to users.
func (d *Data) Build(r Request, today time.Time) (*Plan, error) {
	city, found := d.Find(r.Place)
	switch {
	case !found:
		return nil, errors.New("We couldn't find that place. Try a nearby larger city, or add the country, such as “Paris, France”.")
	case r.Nights < 1 || r.Nights > 10:
		return nil, errors.New("Nights must be between 1 and 10.")
	case r.Depart.Before(today):
		return nil, errors.New("Choose an arrival date that hasn't passed.")
	case r.Depart.After(today.AddDate(2, 0, 0)):
		return nil, errors.New("Choose an arrival date within the next two years.")
	case min(r.HotelPrice, r.FoodPrice, r.FlightPrice) < 0 || max(r.HotelPrice, r.FoodPrice, r.FlightPrice) > 100_000:
		return nil, errors.New("Prices must be between $0 and $100,000.")
	case r.Adults < 1 || r.Adults > 6:
		return nil, errors.New("Adults must be between 1 and 6.")
	case r.Kids < 0 || r.Kids > 6:
		return nil, errors.New("Kids must be between 0 and 6.")
	case label(Locations, r.Location) == "" || label(Stays, r.Stay) == "" || label(Foods, r.Food) == "" || label(Ages, r.Age) == "":
		return nil, errors.New("Choose each preference from its list.")
	case r.Origin != "" && !slices.Contains(d.Origins, r.Origin):
		return nil, errors.New("Choose a departure city from the list.")
	}
	people := r.Adults + r.Kids
	place, curated := d.places[city.ID]
	if !curated {
		place = Place{Name: city.Label(), Areas: d.areas(city, r.Location)}
	}
	p := &Plan{Name: place.Name, Curated: curated, Return: r.Depart.AddDate(0, 0, r.Nights), Rooms: max((people+3)/4, (r.Adults+1)/2)}
	if r.Stay == "two" {
		p.Rooms = max(p.Rooms, 2)
	}
	if r.FlightPrice > 0 {
		p.Flights = r.FlightPrice * people
	} else if r.Origin != "" {
		p.OneWay = d.fares[[2]string{r.Origin, place.Market}]
		p.Flights = p.OneWay * 2 * people
		p.NoFare = p.OneWay == 0
	}
	for _, a := range place.Areas {
		c := Choice{Area: a, Match: slices.Contains(a.Tags, r.Location)}
		hotelKnown := true
		for n := range r.Nights {
			night := r.Depart.AddDate(0, 0, n)
			price := r.HotelPrice
			if price == 0 && !night.Before(RatesFrom) && !night.After(RatesTo) {
				price = a.lodging[night.Month()]
			}
			hotelKnown = hotelKnown && price > 0
			c.Hotel += price * p.Rooms
		}
		c.Nightly = int(math.Round(float64(c.Hotel) / float64(r.Nights)))
		// Children count as half; arrival and departure days count as 75%.
		meals := r.FoodPrice
		if meals == 0 && hotelKnown {
			meals = a.meals
		}
		c.Priced = hotelKnown && meals > 0
		c.Meals = int(math.Round(float64(meals) * (float64(r.Adults) + float64(r.Kids)/2) * (float64(r.Nights-1) + 1.5)))
		c.Total = c.Hotel + c.Meals + p.Flights
		where := a.where()
		c.StaySearch = map[string]string{"room": "family room with two beds", "kitchen": "family stay with kitchen", "two": "connecting rooms for families"}[r.Stay] + locationWords[r.Location] + " near " + where
		c.FoodSearch = map[string]string{"familiar": "kid-friendly restaurants with simple menus", "local": "local food restaurants with kids menu", "vegetarian": "vegetarian family restaurants", "allergy": "allergy-friendly family restaurants", "halal": "halal family restaurants"}[r.Food] + " near " + where
		p.Choices = append(p.Choices, c)
	}
	sort.SliceStable(p.Choices, func(i, j int) bool {
		a, b := p.Choices[i], p.Choices[j]
		if a.Match != b.Match {
			return a.Match
		}
		return curated && a.Total < b.Total // other places are already in order
	})
	p.Days = days(r, p.Choices[0])
	if r.Kids == 0 {
		for i := range p.Choices {
			c := &p.Choices[i]
			c.StaySearch, c.FoodSearch = noKids.Replace(c.StaySearch), noKids.Replace(c.FoodSearch)
		}
		for i := range p.Days {
			x := &p.Days[i]
			x.Morning, x.Evening = noKids.Replace(x.Morning), noKids.Replace(x.Evening)
		}
	}
	return p, nil
}

func days(r Request, base Choice) []Day {
	type idea struct{ title, morning, evening string }
	near := "near " + base.where()
	age := r.Age
	if r.Kids == 0 {
		age = "adult"
	}
	ideas := map[string][]idea{
		"little": {{"Playground day", "Search “toddler playground " + near + "”", "Nap, then a short walk and early dinner"}, {"Animals and water", "Search “zoo or aquarium " + near + "”", "Splash pad or pool time"}, {"Hands-on museum", "Search “children's museum " + near + "”", "Quiet evening in"}},
		"kid":    {{"Big sight day", "Search “top family sights in " + base.region() + "”", "Playground stop, then dinner"}, {"Hands-on science", "Search “science museum for kids " + near + "”", "Pool or board games"}, {"Animals day", "Search “zoo or aquarium " + near + "”", "Let the kids choose dinner"}},
		"teen":   {{"Teens choose", "Search “things to do with teens in " + base.region() + "”", "Food market or street food"}, {"Active day", "Search “bike rental or kayaking " + near + "”", "Free time close to the hotel"}, {"Culture and shops", "Search “museums with teen programs " + near + "”", "Evening event: search “live events " + near + "”"}},
		"adult":  {{"Big sight day", "Search “top sights in " + base.region() + "”", "A long, unhurried dinner"}, {"Culture day", "Search “museums and galleries " + near + "”", "Search “live music " + near + "”"}, {"Food day", "Search “food market " + near + "”", "Search “cooking class " + near + "”"}},
	}[age]
	extra := map[string]idea{
		"sights":   {"Landmarks", "Search “self-guided walking tour " + near + "”", "Sunset viewpoint"},
		"walkable": {"Neighborhood on foot", "Search “family walking route " + near + "”", "Dinner within walking distance"},
		"beach":    {"Beach day", "Search “beach with lifeguards " + near + "”", "Rinse off, then an easy dinner"},
		"nature":   {"Outdoors day", "Search “easy family trails in " + base.region() + "”", "Picnic dinner"},
		"quiet":    {"Slow day", "Search “public gardens and libraries " + near + "”", "Early night"},
	}[r.Location]
	pool := append([]idea{extra}, ideas...)
	pool = append(pool,
		idea{"Parks and picnic", "Search “public parks in " + base.region() + "”", "Picnic with groceries"},
		idea{"Rainy-day backup", "Search “indoor activities for kids " + near + "”", "Movie night"},
		idea{"Day trip", "Search “family day trips from " + base.City + "”", "Dinner on the way back"},
		idea{"Local events", "Search “free family events in " + base.region() + "”", "Dessert stop"},
		idea{"Repeat a favorite", "Go back to the place the family liked best", "Pack a little early"})
	out := []Day{{r.Depart, "Arrive", "Travel and check in", "Easy meal: search “" + base.FoodSearch + "”"}}
	for i := 1; i < r.Nights; i++ {
		x := pool[i-1] // Nights is capped at 10, so at most 9 are used.
		out = append(out, Day{r.Depart.AddDate(0, 0, i), x.title, x.morning, x.evening})
	}
	return append(out, Day{r.Depart.AddDate(0, 0, r.Nights), "Head home", "Pack, then a short walk or playground stop", "Travel home"})
}

var locationWords = map[string]string{"sights": " close to main sights", "walkable": " in a walkable area", "beach": " close to a beach", "nature": " close to parks", "quiet": " in a quiet area"}

func (a Area) region() string {
	if a.County != "" {
		return a.County
	}
	return a.City
}

// where is the text to put in a search box.
func (a Area) where() string {
	if a.Zip == "" {
		return a.City + ", " + a.County
	}
	return a.Zip + ", " + a.region()
}

// noKids rewords the shared family text for trips without children.
var noKids = strings.NewReplacer(
	"family room with two beds", "hotel room", "family stay with", "stay with", "connecting rooms for families", "two hotel rooms",
	"kid-friendly restaurants with simple menus", "casual restaurants with simple menus", " with kids menu", "", "family restaurants", "restaurants",
	"family walking route", "walking route", "easy family trails", "easy trails", "indoor activities for kids", "indoor activities",
	"family day trips", "day trips", "free family events", "free events", "the family liked", "you liked", " or playground stop", "")
