package main

import (
	"math/rand"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/daibar/go-the-tarot/internal/save"
)

func savingUI(t *testing.T) *ui {
	deck := testDeck(t)
	return &ui{t: newTestTerm(), deck: deck, pile: newPile(deck, rand.New(rand.NewSource(5)), true), query: "why?",
		saves: &save.Store{Path: filepath.Join(t.TempDir(), "save.json")}}
}

func newTestTerm() *term { return &term{rows: 24, cols: 80} }

func TestReadingsComeBackAsTheyWere(t *testing.T) {
	u := savingUI(t)
	for _, s := range []*Spread{threeSpread, celticSpread, worldbuildingSpreadFor(1, 1), worldbuildingSpreadFor(2, 3)} {
		u.pile.gather()
		r := newReading(u.deck, u.pile, s, u.query, nil)
		r.Journal = "a note"
		u.keep(r, 2)
		list, err := u.saves.List()
		if err != nil {
			t.Fatal(err)
		}
		if u.saves == nil || len(list) == 0 || list[0].At != r.At {
			t.Fatalf("%s was not saved", s.Key)
		}
		back := fromSave(u.deck, list[0])
		if !reflect.DeepEqual(back.toSave(), r.toSave()) || back.Turned != 2 || back.Spread.Len() != s.Len() {
			t.Errorf("%s came back as %+v", s.Key, back.toSave())
		}
		for i, p := range back.Positions {
			if q := r.Positions[i]; p.Label != q.Label || p.Card != q.Card || p.NoteLong != q.NoteLong {
				t.Errorf("%s card %d came back as %v %v", s.Key, i, p.Label, p.Card)
			}
		}
	}
}

func TestFreeformCarriesOnWithTheSamePile(t *testing.T) {
	u := savingUI(t)
	r := &Reading{}
	for i := 0; i < deckSize+30; i++ {
		c, _ := u.pile.Draw()
		r.Positions = append(r.Positions, place(u.deck, c, nil))
	}
	u.keep(r, len(r.Positions))
	list, _ := u.saves.List()
	back := fromSave(u.deck, list[0])
	u.pile.without(back.Positions)
	if n := u.pile.Remaining(); n != deckSize-30 {
		t.Fatalf("%d cards left in the pile", n)
	}
	seen := map[int]bool{}
	for _, p := range back.Positions[deckSize:] {
		seen[p.Card.ImageNumber()] = true
	}
	for u.pile.Remaining() > 0 {
		c, _ := u.pile.Draw()
		if seen[c.ImageNumber()] {
			t.Fatalf("%s came up twice in one shuffle", c.Name)
		}
		seen[c.ImageNumber()] = true
	}
}

func TestNoSaveKeepsNothing(t *testing.T) {
	u := savingUI(t)
	u.saves = nil
	u.keep(newReading(u.deck, u.pile, threeSpread, "", nil), 1) // must not panic
}

// Reading after reading in one sitting must not run a suit dry.
func TestEveryReadingIsWhole(t *testing.T) {
	u := savingUI(t)
	s := worldbuildingSpreadFor(3, 3)
	for i := 0; i < 40; i++ {
		u.pile.gather()
		if r := newReading(u.deck, u.pile, s, "", nil); len(r.Positions) != s.Len() {
			t.Fatalf("reading %d has %d cards", i, len(r.Positions))
		}
	}
}

// New readings deal the NPCs last; ones saved when they came second keep their
// order, their cards and how far they had got.
func TestNPCsAreDealtLast(t *testing.T) {
	u := savingUI(t)
	for a := minPulls; a <= maxPulls; a++ {
		for b := minPulls; b <= maxPulls; b++ {
			for _, second := range []bool{false, true} {
				u.pile.gather()
				s := worldbuildingOrder(a, b, second)
				r := newReading(u.deck, u.pile, s, "", nil)
				r.At, r.Turned = save.Now(), a+1
				back := fromSave(u.deck, r.toSave())
				if !reflect.DeepEqual(back.toSave(), r.toSave()) {
					t.Fatalf("%d+%d came back changed", a, b)
				}
				from, places := a+4, layoutFor(back.Spread)
				if second {
					from = a
				}
				for i, p := range back.Positions {
					def := back.Spread.Positions[i]
					npc := i >= from && i < from+b
					if got := def.deckName() == "Court Cards"; got != npc {
						t.Errorf("%d+%d second=%v: card %d is %s", a, b, second, i, def.Name)
					}
					if !slices.Contains(def.Draw, p.Card.ImageNumber()) {
						t.Errorf("%d+%d second=%v: %s lies on %s", a, b, second, p.Card.Name, def.Name)
					}
					if top := places[i].row == 0; top != (npc || i < a) {
						t.Errorf("%d+%d second=%v: %s is in the wrong row", a, b, second, def.Name)
					}
				}
			}
		}
	}
}
