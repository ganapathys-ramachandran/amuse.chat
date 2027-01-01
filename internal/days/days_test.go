package days

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

const good = `# 🗽 New York
Country: United States
Continent: North America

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
		if len(c.Days) < 2 {
			t.Errorf("%s has only one plan", c.Name)
		}
	}
}

func TestParse(t *testing.T) {
	c, err := Parse(good)
	if err != nil {
		t.Fatal(err)
	}
	if c.Emoji != "🗽" || c.Name != "New York" || c.Country != "United States" || c.Continent != "North America" || len(c.Days) != 2 || c.Days[1].Title != "Slowly" || len(c.Days[0].Stops) != 4 ||
		c.Days[0].Stops[2] != (Stop{"Afternoon", "The ferry."}) || c.Days[1].Kids != "The temple." {
		t.Errorf("read wrongly: %+v", c)
	}
}

func TestMistakesAreExplained(t *testing.T) {
	for name, tc := range map[string]struct{ from, to, want string }{
		"no emoji":       {"# 🗽 New York", "# New York", "an emoji and a name"},
		"no city":        {"# 🗽 New York", "", "the first line is the city"},
		"a line missing": {"Rain: The station.\n", "", `line 10: expected "Rain:"`},
		"last missing":   {"Kids: The temple.\n", "", `still needs a line that starts with "Kids:"`},
		"no words":       {"Lunch: Bagels.", "Lunch:", `expected "Lunch:"`},
		"too long":       {"Bagels.", strings.Repeat("b", MaxWords+1), "too long for a phone"},
		"a link":         {"Bagels.", "See https://example.com", "no links here"},
		"no country":     {"Country: United States\n", "", "say where it is"},
		"no continent":   {"Continent: North America\n", "", "say where it is"},
		"a wrong one":    {"North America", "America", "one of Africa, Asia"},
		"twice a title":  {"## Slowly", "## over and under", "already a plan called"},
	} {
		if !strings.Contains(good, tc.from) {
			t.Fatalf("%s: the test itself is wrong", name)
		}
		if _, err := Parse(strings.Replace(good, tc.from, tc.to, 1)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want %q", name, err, tc.want)
		}
	}
	if _, err := Parse(good[:strings.Index(good, "## Over")]); err == nil {
		t.Error("a city without a plan was fine")
	}
}

func TestOneOrManyPlans(t *testing.T) {
	first := strings.Index(good, "## Over")
	one := good[:strings.Index(good, "## Slowly")]
	if c, err := Parse(one); err != nil || len(c.Days) != 1 {
		t.Errorf("one plan: %v, %d", err, len(c.Days))
	}
	many := one
	for i := 1; i < MaxDays; i++ {
		many += strings.Replace(one[first:], "Over and under", "Plan "+strconv.Itoa(i), 1)
	}
	if c, err := Parse(many); err != nil || len(c.Days) != MaxDays {
		t.Errorf("%d plans: %v, %d", MaxDays, err, len(c.Days))
	}
	if _, err := Parse(many + "## One more\n"); err == nil || !strings.Contains(err.Error(), "enough") {
		t.Errorf("one too many: %v", err)
	}
}

// What "Add your own city" on the page writes (tests/mycity.test.js checks it still writes exactly this file) is a whole city here.
func TestACityMadeOnThePage(t *testing.T) {
	text, err := os.ReadFile("testdata/made-on-the-page.md")
	if err != nil {
		t.Fatal(err)
	}
	if c, err := Parse(string(text)); err != nil || c.Name != "Madurai" || len(c.Days) != 2 {
		t.Errorf("%v: %+v", err, c)
	}
}

func TestInOrder(t *testing.T) {
	city := func(name, country, continent string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte(strings.NewReplacer("New York", name, "United States", country, "North America", continent).Replace(good))}
	}
	files := fstest.MapFS{"c/a.md": city("Nice", "France", "Europe"), "c/b.md": city("Osaka", "Japan", "Asia"), "c/c.md": city("Agra", "India", "Asia"), "c/d.md": city("Delhi", "India", "Asia")}
	cities, err := Load(files, "c")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range cities {
		got = append(got, c.Name)
	}
	if strings.Join(got, " ") != "Agra Delhi Osaka Nice" {
		t.Errorf("order: %v", got)
	}
	files["c/d.md"] = city("Delhi", "India", "Europe")
	if _, err := Load(files, "c"); err == nil || !strings.Contains(err.Error(), "India is in") {
		t.Errorf("one country on two continents: %v", err)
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
