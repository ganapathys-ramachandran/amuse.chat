package planner

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/ganapathys-ramachandran/amuse.chat/internal/plan"
)

func TestRender(t *testing.T) {
	d, err := plan.Load()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	for q, want := range map[string]string{
		"":                            "Plan the trip",
		"to=Orlando":                  "32830",
		"to=Lisbon&hotel=100&meal=40": "Portugal",
		"to=Lisbon":                   "Add your own prices",
		"to=Lisbon&hotel=abc":         "number fields",
		"to=zzqx":                     "find that place",
		"to=%3Cscript%3E":             "&lt;script&gt;",
		"to=orlando&from=Nowhere":     "departure city",
		"to=orlando&date=2027-12-01":  "Add your own prices",
	} {
		v, _ := url.ParseQuery(q)
		got, err := Render(d, v, now)
		if err != nil || !strings.Contains(got, want) {
			t.Errorf("%q: missing %q (%v)", q, want, err)
		}
	}
}
