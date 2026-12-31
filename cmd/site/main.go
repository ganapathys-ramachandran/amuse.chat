// Command site writes the static pages to dist.
package main

import (
	"bytes"
	"html/template"
	"log"
	"os"
	"path/filepath"
)

type page struct {
	Path, File, Title, Desc, Counter string
	Trips                            bool
	Body                             template.HTML
}

var pages = []page{
	{Path: "", File: "landing", Title: "Amuse: for kids and grown-ups", Desc: "Little things to learn, play and share. One side for kids, one for grown-ups. Free, with no ads and no sign-up."},
	{Path: "grownups", File: "home", Title: "Amuse for grown-ups", Desc: "Little things to play, share and plan, for grown-ups. Free, with no ads and no sign-up."},
	{Path: "grownups/break", File: "break", Title: "Five-minute break · Amuse", Desc: "A riddle, an odd fact and a tiny challenge, new every day."},
	{Path: "grownups/sleep", File: "sleep", Title: "Can't sleep · Amuse", Desc: "A slow breath and a story where very little happens."},
	{Path: "grownups/two", File: "two", Title: "Date night · Amuse", Desc: "Questions for two, and a game to see how well you know each other."},
	{Path: "grownups/away", File: "away", Title: "Need to get away · Amuse", Desc: "Plan a trip anywhere in the world: where to stay, what to search for, and a day-by-day plan.", Trips: true},
}

func main() {
	layout := template.Must(template.ParseFiles("site/layout.html"))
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
		body, err := os.ReadFile(filepath.Join("site/pages", p.File+".html"))
		if err != nil {
			log.Fatal(err)
		}
		p.Body = template.HTML(body)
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
