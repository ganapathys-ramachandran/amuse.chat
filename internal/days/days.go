// Package days reads the one-day and weekend plans: one small text file for each city, so adding a city never means changing code.
package days

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"
)

// MaxWords is the longest a line may be, in letters, so that a day fits on a phone.
const MaxWords = 230

// Labels are the lines every day has, in this order.
var Labels = []string{"Morning", "Lunch", "Afternoon", "Evening", "Rain", "Kids"}

type City struct {
	ID, Emoji, Name string
	Days            [2]Day // the big one, then the slow one
}

type Day struct {
	Title, Rain, Kids string
	Stops             []Stop
}

type Stop struct{ When, Words string }

var fileName = regexp.MustCompile(`^[a-z]+(-[a-z]+)*\.md$`)

// Load reads every city in dir, in the order of their file names.
func Load(files fs.FS, dir string) ([]City, error) {
	entries, err := fs.ReadDir(files, dir)
	if err != nil {
		return nil, err
	}
	var cities []City
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if !fileName.MatchString(e.Name()) {
			return nil, fmt.Errorf("%s: name the file after the city, in small letters with dashes, such as new-york.md", e.Name())
		}
		text, err := fs.ReadFile(files, path.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		c, err := Parse(string(text))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		c.ID = strings.TrimSuffix(e.Name(), ".md")
		cities = append(cities, c)
	}
	return cities, nil
}

// Parse reads one city. Its errors say which line to mend and how, for people who have never seen the code.
func Parse(text string) (City, error) {
	var c City
	day, label := -1, 0
	closed := func() error { // the day so far has all its lines
		if day >= 0 && label < len(Labels) {
			return fmt.Errorf("the day %q still needs a line that starts with %q", c.Days[day].Title, Labels[label]+":")
		}
		return nil
	}
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		n := i + 1
		switch {
		case line == "":
		case strings.HasPrefix(line, "## "):
			if c.Name == "" {
				return c, fmt.Errorf("line %d: the first line is the city, such as \"# 🗽 New York\"", n)
			}
			if err := closed(); err != nil {
				return c, err
			}
			if day++; day > 1 {
				return c, fmt.Errorf("line %d: a city has two days, a big one and a slow one", n)
			}
			c.Days[day].Title, label = strings.TrimSpace(line[3:]), 0
		case strings.HasPrefix(line, "# "):
			emoji, name, ok := strings.Cut(strings.TrimSpace(line[2:]), " ")
			if !ok || c.Name != "" || emoji[0] < utf8.RuneSelf {
				return c, fmt.Errorf("line %d: write the city once, as an emoji and a name, such as \"# 🗽 New York\"", n)
			}
			c.Emoji, c.Name = emoji, strings.TrimSpace(name)
		default:
			if day < 0 {
				return c, fmt.Errorf("line %d: start a day first, such as \"## Bridge and bay\"", n)
			}
			if label == len(Labels) {
				return c, fmt.Errorf("line %d: this day already has all its lines", n)
			}
			key, words, _ := strings.Cut(line, ":")
			words = strings.TrimSpace(words)
			if key != Labels[label] || words == "" {
				return c, fmt.Errorf("line %d: expected %q and some words", n, Labels[label]+":")
			}
			if got := utf8.RuneCountInString(words); got > MaxWords {
				return c, fmt.Errorf("line %d: %d letters is too long for a phone; keep it to %d", n, got, MaxWords)
			}
			if strings.Contains(words, "http://") || strings.Contains(words, "https://") {
				return c, fmt.Errorf("line %d: no links here; put your sources in the pull request", n)
			}
			d := &c.Days[day]
			switch key {
			case "Rain":
				d.Rain = words
			case "Kids":
				d.Kids = words
			default:
				d.Stops = append(d.Stops, Stop{key, words})
			}
			label++
		}
	}
	if err := closed(); err != nil {
		return c, err
	}
	if day != 1 {
		return c, fmt.Errorf("a city has two days, each starting with \"## \" and a title")
	}
	return c, nil
}
