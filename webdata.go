//go:build webdata

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Built with the webdata tag, the program only prints the deck, the guide and
// the spreads for the web pages, so that they are written down in one place:
//
//	go run -tags webdata . > dist/data.js
func init() {
	type card struct {
		Name    string      `json:"name"`
		Numeral string      `json:"numeral"`
		Section string      `json:"section"`
		Imagery string      `json:"imagery"`
		Meaning [2]string   `json:"meaning"` // upright, reversed; so are the pairs below
		Waite   [2]string   `json:"waite"`
		Mindful [2]string   `json:"mindful"` // title, essay
		World   [][2]string `json:"world"`   // the worldbuilding note, short and long
		Picture string      `json:"picture"` // as the plain version draws it
	}
	type position struct {
		Name    string `json:"name"`
		Meaning string `json:"meaning"`
		Draw    []int  `json:"draw,omitempty"`
		Deck    string `json:"deck,omitempty"` // the part of the deck that is
	}
	type spread struct {
		Title     string     `json:"title"`
		Blurb     string     `json:"blurb"`
		Positions []position `json:"positions"`
	}
	fail := func(err error) {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	deck, err := loadDeck("")
	fail(err)
	section := map[string]string{}
	for _, s := range deck.guide.Sections {
		for _, c := range s.Cards {
			section[c.Name] = s.Title
		}
	}
	out := struct {
		Cards   []card            `json:"cards"`
		Spreads map[string]spread `json:"spreads"`
	}{Spreads: map[string]spread{}}
	for n := 1; n <= deckSize; n++ {
		c := deck.card(n)
		g := deck.notes(c)
		pic, err := renderCard(c, 22, false)
		fail(err)
		d := card{Name: c.Name, Numeral: trumpNumeral(g, c.Name), Section: section[c.Name], Imagery: g.Imagery,
			Meaning: [2]string{g.Upright, g.Reversed}, Waite: [2]string{g.WaiteUpright, g.WaiteReversed},
			Mindful: [2]string{g.MindfulTitle, g.MindfulBody}, Picture: strings.TrimRight(pic, "\n")}
		if short, long := worldbuildingNote(c.Name, false); long != "" {
			rshort, rlong := worldbuildingNote(c.Name, true)
			d.World = [][2]string{{short, long}, {rshort, rlong}}
		}
		out.Cards = append(out.Cards, d)
	}
	add := func(key string, s *Spread) {
		o := spread{Title: s.Title, Blurb: s.Blurb}
		for _, p := range s.Positions {
			o.Positions = append(o.Positions, position{p.Name, p.Meaning, p.Draw, p.deckName()})
		}
		out.Spreads[key] = o
	}
	add("three", threeSpread)
	add("celtic", celticSpread)
	for t := minPulls; t <= maxPulls; t++ {
		for c := minPulls; c <= maxPulls; c++ {
			add(fmt.Sprintf("worldbuilding-%d-%d", t, c), worldbuildingSpreadFor(t, c))
			add(fmt.Sprintf("worldbuilding-%d-%d-npcs-second", t, c), worldbuildingOrder(t, c, true))
		}
	}
	b, err := json.Marshal(out)
	fail(err)
	fmt.Printf("// made by: go run -tags webdata .\nvar TAROT_DATA = %s;\n", b)
	os.Exit(0)
}
