package days

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

const good = `# 🗽 New York

## Over and under
Morning: The bridge.
Lunch: A picnic.
Afternoon: The ferry.
Evening: Lights.
Rain: The station.
Kids: Look for the statue.

## Slowly
Morning: The park.
Lunch: Bagels.
Afternoon: Paintings.
Evening: The tram.
Rain: More paintings.
Kids: The temple.
`

func TestEveryCityOnTheSiteIsWhole(t *testing.T) {
	cities, err := Load(os.DirFS("../../site"), "cities")
	if err != nil {
		t.Fatal(err)
	}
	if len(cities) < 10 {
		t.Fatalf("only %d cities", len(cities))
	}
	seen := map[string]bool{}
	for _, c := range cities {
		if seen[c.Name] {
			t.Errorf("%s is there twice", c.Name)
		}
		seen[c.Name] = true
	}
}

func TestParse(t *testing.T) {
	c, err := Parse(good)
	if err != nil {
		t.Fatal(err)
	}
	if c.Emoji != "🗽" || c.Name != "New York" || c.Days[1].Title != "Slowly" || len(c.Days[0].Stops) != 4 ||
		c.Days[0].Stops[2] != (Stop{"Afternoon", "The ferry."}) || c.Days[1].Kids != "The temple." {
		t.Errorf("read wrongly: %+v", c)
	}
}

func TestMistakesAreExplained(t *testing.T) {
	for name, tc := range map[string]struct{ from, to, want string }{
		"no emoji":       {"# 🗽 New York", "# New York", "an emoji and a name"},
		"no city":        {"# 🗽 New York", "", "the first line is the city"},
		"a line missing": {"Rain: The station.\n", "", `line 8: expected "Rain:"`},
		"last missing":   {"Kids: The temple.\n", "", `still needs a line that starts with "Kids:"`},
		"no words":       {"Lunch: Bagels.", "Lunch:", `expected "Lunch:"`},
		"too long":       {"Bagels.", strings.Repeat("b", MaxWords+1), "too long for a phone"},
		"a link":         {"Bagels.", "See https://example.com", "no links here"},
		"a third day":    {"Kids: The temple.\n", "Kids: The temple.\n\n## Again\n", "two days"},
	} {
		if !strings.Contains(good, tc.from) {
			t.Fatalf("%s: the test itself is wrong", name)
		}
		if _, err := Parse(strings.Replace(good, tc.from, tc.to, 1)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want %q", name, err, tc.want)
		}
	}
	if _, err := Parse(good[:strings.Index(good, "## Slowly")]); err == nil {
		t.Error("one day was enough")
	}
}

func TestLoadNamesTheFile(t *testing.T) {
	files := fstest.MapFS{"cities/oslo.md": {Data: []byte("# ⛵ Oslo\n")}}
	if _, err := Load(files, "cities"); err == nil || !strings.HasPrefix(err.Error(), "oslo.md: ") {
		t.Errorf("got %v", err)
	}
	if _, err := Load(fstest.MapFS{"cities/New York.md": {Data: []byte(good)}}, "cities"); err == nil {
		t.Error("a file name with spaces was fine")
	}
}
