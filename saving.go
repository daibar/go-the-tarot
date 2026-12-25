package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/daibar/go-the-tarot/internal/save"
)

// modePast reopens a saved reading.
const modePast mode = "past"

// pulled counts the adventure starters and the NPCs in a worldbuilding spread.
func pulled(s *Spread) (trumps, courts int) {
	for _, def := range s.Positions {
		switch {
		case strings.Contains(def.Name, "Adventure Starter"):
			trumps++
		case strings.Contains(def.Name, "NPC"):
			courts++
		}
	}
	return trumps, courts
}

// toSave is the reading in the form every version shares.
func (r *Reading) toSave() save.Reading {
	out := save.Reading{At: r.At, Spread: string(modeFreeform), Query: r.Query,
		Reversals: r.Reversals, Turned: r.Turned, Journal: r.Journal}
	if r.Spread != nil {
		out.Spread = r.Spread.Key
		if r.Spread.Key == worldbuildingKey {
			out.Trumps, out.Courts = pulled(r.Spread)
		}
	}
	for _, p := range r.Positions {
		out.Cards = append(out.Cards, p.Card.Number)
	}
	return out
}

// fromSave lays a saved reading out again.
func fromSave(deck *Deck, s save.Reading) *Reading {
	r := &Reading{Query: s.Query, Journal: s.Journal, At: s.At, Reversals: s.Reversals, Turned: s.Turned}
	if s.Spread == worldbuildingKey {
		r.Spread = worldbuildingOrder(s.Trumps, s.Courts, s.NPCsSecond())
	} else {
		r.Spread = spreads[s.Spread]
	}
	for i, n := range s.Cards {
		var def *PositionDef
		if r.Spread != nil {
			def = &r.Spread.Positions[i]
		}
		p := place(deck, deck.card(n), def)
		if r.Spread == nil {
			p.Draw = i + 1
		}
		r.Positions = append(r.Positions, p)
	}
	return r
}

// keep saves the reading as it now stands, with at least the first turned
// cards turned over. A save that fails is mentioned once and does not get in
// the way of the reading.
func (u *ui) keep(r *Reading, turned int) {
	r.Turned = max(r.Turned, min(turned, len(r.Positions)))
	u.now = r
	if u.saves == nil || len(r.Positions) == 0 {
		return
	}
	if r.At == "" {
		r.At, r.Reversals = save.Now(), u.pile.reversals
	}
	if err := u.saves.Put(r.toSave()); err != nil {
		u.saves = nil
		u.t.print(fmt.Sprintf(" This reading is not being saved: %v\n", err))
	}
}

// without takes the cards of a free form reading out of a fresh pile, so that
// carrying on with it does not draw them twice. Every 78 draws are one shuffle.
func (p *Pile) without(drawn []Position) {
	p.Shuffle()
	gone := make(map[int]bool)
	for _, d := range drawn[len(drawn)-len(drawn)%deckSize:] {
		gone[d.Card.ImageNumber()] = true
	}
	left := p.order[:0]
	for _, n := range p.order {
		if !gone[n] {
			left = append(left, n)
		}
	}
	p.order = left
}

// describe is one line about a saved reading, for the list.
func describe(deck *Deck, s save.Reading) menuItem {
	when := s.At
	if t, err := time.Parse(time.RFC3339, s.At); err == nil {
		when = t.Local().Format("2 Jan 15:04")
	}
	title := "Free form"
	if sp := spreads[s.Spread]; sp != nil {
		title = sp.Title
	}
	about := s.Query
	if about == "" {
		about = deck.card(s.Cards[0]).Name
		if len(s.Cards) > 1 {
			about += ", ..."
		}
		if s.Turned == 0 {
			about = "not turned over yet"
		}
	}
	return menuItem{when, strings.Join(strings.Fields(fmt.Sprintf("%s (%d of %d) %s", title, s.Turned, len(s.Cards), about)), " ")}
}

// past is the reading to go back to: the one just left, or one off the list.
func (u *ui) past(p plan) (*Reading, bool) {
	r, ok := p.again, true
	if r == nil {
		r, ok = choosePast(u)
	}
	u.now = r
	return r, ok
}

// choosePast lists the saved readings and opens the one picked.
func choosePast(u *ui) (*Reading, bool) {
	list, err := u.saves.List()
	if err != nil {
		u.t.print(fmt.Sprintf(" %v\n", err))
		return nil, false
	}
	list = list[:min(len(list), max(u.t.rows-6, 5))] // as many as the screen has room for
	items := make([]menuItem, len(list))
	for i, s := range list {
		items[i] = describe(u.deck, s)
	}
	i, ok := u.t.menu("Which reading?", items, menuKeys)
	if !ok {
		return nil, false
	}
	return fromSave(u.deck, list[i]), true
}
