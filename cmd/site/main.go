// Command site writes the static pages to dist.
package main

import (
	"bytes"
	"html/template"
	"log"
	"os"
	"path/filepath"

	"github.com/ganapathys-ramachandran/amuse.chat/internal/days"
)

type page struct {
	Path, File, Title, Desc, Counter string
	Script                           string // of its own, in site/static/js
	Body                             template.HTML
	Cities                           []days.City
	Continents, Labels               []string
	MaxWords                         int
}

var pages = []page{
	{Path: "", File: "landing", Title: "Amuse: for kids and grown-ups", Desc: "Little things to learn, play and share. One side for kids, one for grown-ups. Free, with no ads and no sign-up."},
	{Path: "unwind", File: "home", Title: "Unwind · Amuse for grown-ups", Desc: "Little things to play, share and plan, for grown-ups. Free, with no ads and no sign-up."},
	{Path: "break", File: "break", Title: "Five-minute break · Amuse", Desc: "A riddle, an odd fact and a tiny challenge, new every day."},
	{Path: "sleep", File: "sleep", Title: "Can't sleep · Amuse", Desc: "A slow breath and a story where very little happens."},
	{Path: "two", File: "two", Title: "Date night · Amuse", Desc: "Questions for two, and a game to see how well you know each other."},
	{Path: "away", File: "away", Title: "A day or a weekend away · Amuse", Desc: "One good day, or two, in a city you pick: where to go from morning to evening, by continent and country.", Script: "days"},
	{Path: "play", File: "play", Title: "Play a while · Amuse", Desc: "Small games for grown-ups, alone or with friends: what time is it there, sort the sixteen, crack the fruit code and don't say it.", Script: "play"},
	{Path: "away/add", File: "add", Title: "Add your own city · Amuse", Desc: "Write a good day in a city you love, keep it as a link, and share it with friends or with everyone.", Script: "mycity"},
}

func main() {
	layout := template.Must(template.ParseFiles("site/layout.html"))
	cities, err := days.Load(os.DirFS("site"), "cities") // before anything is written, so a mistake in a city leaves the last build alone
	if err != nil {
		log.Fatal("site/cities/", err)
	}
	if err := os.RemoveAll("dist"); err != nil {
		log.Fatal(err)
	}
	if err := os.CopyFS("dist", os.DirFS("site/static")); err != nil {
		log.Fatal(err)
	}
	for _, p := range pages {
		p.Counter = "/"
		if p.Path != "" {
			p.Counter += p.Path + "/"
		}
		p.Cities, p.Continents, p.Labels, p.MaxWords = cities, days.Continents, days.Labels, days.MaxWords
		body, err := template.ParseFiles(filepath.Join("site/pages", p.File+".html"))
		if err != nil {
			log.Fatal(err)
		}
		var inner bytes.Buffer
		if err := body.Execute(&inner, p); err != nil {
			log.Fatal(err)
		}
		p.Body = template.HTML(inner.String()) // our own page, already escaped by the line above
		var b bytes.Buffer
		if err := layout.Execute(&b, p); err != nil {
			log.Fatal(err)
		}
		dir := filepath.Join("dist", p.Path)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "index.html"), b.Bytes(), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
