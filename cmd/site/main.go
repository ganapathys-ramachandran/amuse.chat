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
	Days                             bool
	Body                             template.HTML
	Cities                           []days.City
}

var pages = []page{
	{Path: "", File: "landing", Title: "Amuse: for kids and grown-ups", Desc: "Little things to learn, play and share. One side for kids, one for grown-ups. Free, with no ads and no sign-up."},
	{Path: "unwind", File: "home", Title: "Unwind · Amuse for grown-ups", Desc: "Little things to play, share and plan, for grown-ups. Free, with no ads and no sign-up."},
	{Path: "break", File: "break", Title: "Five-minute break · Amuse", Desc: "A riddle, an odd fact and a tiny challenge, new every day."},
	{Path: "sleep", File: "sleep", Title: "Can't sleep · Amuse", Desc: "A slow breath and a story where very little happens."},
	{Path: "two", File: "two", Title: "Date night · Amuse", Desc: "Questions for two, and a game to see how well you know each other."},
	{Path: "away", File: "away", Title: "A day or a weekend away · Amuse", Desc: "One good day, or two, in a city you pick: where to go from morning to evening, with no form to fill in.", Days: true},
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
		if p.Days {
			p.Cities = cities
		}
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
