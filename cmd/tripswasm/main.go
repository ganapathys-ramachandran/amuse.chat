//go:build js && wasm

// Command tripswasm runs the trip planner in the browser.
package main

import (
	"net/url"
	"syscall/js"
	"time"

	"github.com/ganapathys-ramachandran/amuse.chat/internal/plan"
	"github.com/ganapathys-ramachandran/amuse.chat/internal/planner"
)

func main() {
	d, err := plan.Load()
	if err != nil {
		panic(err)
	}
	js.Global().Set("amuseTrip", js.FuncOf(func(_ js.Value, a []js.Value) any {
		q, _ := url.ParseQuery(a[0].String())
		out, err := planner.Render(d, q, time.Now())
		if err != nil {
			return ""
		}
		return out
	}))
	js.Global().Set("amusePlaces", js.FuncOf(func(_ js.Value, a []js.Value) any {
		names := []any{}
		for _, c := range d.Search(a[0].String(), 8) {
			names = append(names, c.Label())
		}
		return names
	}))
	js.Global().Call("dispatchEvent", js.Global().Get("Event").New("amuse-ready"))
	select {}
}
