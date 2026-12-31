// Package planner renders the trip form and results as an HTML fragment.
package planner

import (
	"bytes"
	_ "embed"
	"html/template"
	"net/url"
	"strconv"
	"time"

	"github.com/ganapathys-ramachandran/amuse.chat/internal/plan"
)

//go:embed planner.html
var source string

var tmpl = template.Must(template.New("planner").Funcs(template.FuncMap{"money": money}).Parse(source))

type page struct {
	Data                          *plan.Data
	Locations, Stays, Foods, Ages []plan.Option
	V                             map[string]string
	Today, Last, Error            string
	Plan                          *plan.Plan
}

func money(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return "$" + s
}

// Render returns the form, plus a plan or an error when q has a destination.
func Render(d *plan.Data, q url.Values, now time.Time) (string, error) {
	y, m, day := now.Date()
	today := time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
	v := map[string]string{"to": "", "date": today.AddDate(0, 0, 60).Format("2006-01-02"), "nights": "4", "adults": "2", "kids": "0",
		"age": "kid", "location": "sights", "stay": "room", "food": "local", "from": "", "hotel": "", "meal": "", "flight": ""}
	for k := range v {
		if q.Has(k) {
			v[k] = q.Get(k)
		}
	}
	p := page{Data: d, Locations: plan.Locations, Stays: plan.Stays, Foods: plan.Foods, Ages: plan.Ages, V: v,
		Today: today.Format("2006-01-02"), Last: today.AddDate(2, 0, 0).Format("2006-01-02")}
	if q.Has("to") {
		if req, err := parse(v); err != nil {
			p.Error = "Check the date and the number fields."
		} else if p.Plan, err = d.Build(req, today); err != nil {
			p.Error = err.Error()
		}
	}
	var b bytes.Buffer
	err := tmpl.Execute(&b, p)
	return b.String(), err
}

func parse(v map[string]string) (plan.Request, error) {
	r := plan.Request{Place: v["to"], Age: v["age"], Location: v["location"], Stay: v["stay"], Food: v["food"], Origin: v["from"]}
	var err error
	if r.Depart, err = time.Parse("2006-01-02", v["date"]); err != nil {
		return r, err
	}
	for _, f := range []struct {
		key      string
		to       *int
		optional bool
	}{{"nights", &r.Nights, false}, {"adults", &r.Adults, false}, {"kids", &r.Kids, false},
		{"hotel", &r.HotelPrice, true}, {"meal", &r.FoodPrice, true}, {"flight", &r.FlightPrice, true}} {
		if f.optional && v[f.key] == "" {
			continue
		}
		if *f.to, err = strconv.Atoi(v[f.key]); err != nil {
			return r, err
		}
	}
	return r, nil
}
