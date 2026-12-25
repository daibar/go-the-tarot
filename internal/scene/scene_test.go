package scene

import (
	"math"
	"slices"
	"testing"
)

func table(cols, rows int, aspect float64) *Scene {
	s := &Scene{}
	all := Rect{W: float64(cols), H: float64(rows)}
	s.Resize(cols, rows, aspect, all, Rect{W: all.W / 2, H: all.H})
	return s
}

func TestEverySpreadAtEverySize(t *testing.T) {
	for _, size := range [][2]int{{8, 6}, {40, 20}, {80, 23}, {111, 160}, {320, 134}} {
		for _, k := range []struct {
			spread            string
			trumps, courts, n int
		}{{"", 0, 0, 0}, {"three", 0, 0, 3}, {"celtic", 0, 0, 10}, {"worldbuilding", 3, 3, 10}, {"freeform", 0, 0, 78}} {
			s := table(size[0], size[1], 1.5)
			places := Places(k.spread, k.trumps, k.courts, k.n, size[0] < size[1])
			if len(places) != k.n {
				t.Fatalf("%s: %d places for %d cards", k.spread, len(places), k.n)
			}
			s.Lay(places, []int{1, 156, 40}, min(3, k.n), 0, true)
			for _, now := range []float64{0, 0.3, 20} {
				s.Frame(now)
			}
			for i := 0; i < len(s.Cells); i += 4 {
				if ch := s.Cells[i]; ch < 32 || ch > 126 {
					t.Fatalf("character %d in the picture", ch)
				}
			}
		}
	}
}

// Cards may only overlap where one is laid across another.
func TestPlacesDoNotOverlap(t *testing.T) {
	for _, tall := range []bool{false, true} {
		for n := 1; n <= Deck; n++ {
			check(t, Places("freeform", 0, 0, n, tall))
		}
		for a := 1; a <= 3; a++ {
			for b := 1; b <= 3; b++ {
				check(t, Places("worldbuilding", a, b, a+b+4, tall))
			}
		}
		check(t, Places("celtic", 0, 0, 10, tall))
	}
}

// Starters at the top left, NPCs at the far right, four suits in a row below.
func TestWorldbuildingPlaces(t *testing.T) {
	for _, tall := range []bool{false, true} {
		for a := 1; a <= 3; a++ {
			for b := 1; b <= 3; b++ {
				ps := Places("worldbuilding", a, b, a+b+4, tall)
				old := Places(NPCsSecond, a, b, a+b+4, tall)
				if !slices.Equal(ps, slices.Concat(old[:a], old[a+b:], old[a:a+b])) {
					t.Errorf("%d+%d: an older reading lies differently", a, b)
				}
				low := ps[a : a+4]
				ps = old // starters, then NPCs, for what follows
				for i := 1; i < 4; i++ {
					if low[i].Y != low[0].Y || low[i].X <= low[i-1].X {
						t.Errorf("%d+%d: the bottom row is not a row", a, b)
					}
				}
				left, right := math.Inf(-1), math.Inf(1)
				for i, p := range ps[:a+b] {
					if p.Y <= low[0].Y {
						t.Errorf("%d+%d: card %d is not above the bottom row", a, b, i)
					}
					if i < a {
						left = math.Max(left, p.X)
					} else {
						right = math.Min(right, p.X)
					}
				}
				if left >= right || ps[0].X > low[0].X || ps[a+b-1].X < low[3].X {
					t.Errorf("%d+%d: starters and NPCs are not at either side", a, b)
				}
			}
		}
	}
}

func check(t *testing.T, ps []Slot) {
	t.Helper()
	size := func(s Slot) (float64, float64) {
		if s.Across {
			return cardH, cardW
		}
		return cardW, cardH
	}
	for i, a := range ps {
		for j, b := range ps[:i] {
			aw, ah := size(a)
			bw, bh := size(b)
			if math.Abs(a.X-b.X) < (aw+bw)/2 && math.Abs(a.Y-b.Y) < (ah+bh)/2 && !(j == 0 && a.Across) {
				t.Fatalf("cards %d and %d of %d overlap", j, i, len(ps))
			}
		}
	}
}

func TestPickingUpACard(t *testing.T) {
	s := table(200, 80, 1.5)
	s.Lay(Places("three", 0, 0, 3, false), []int{5, 6, 7}, 1, 0, false)
	if s.Frame(1) {
		t.Error("cards laid without dealing are moving")
	}
	x, y := s.project(vec{s.slots[2].X, s.slots[2].Y, 0})
	if i := s.At(x, y/s.asp); i != 2 {
		t.Errorf("the third card is under the finger, not %d", i)
	}
	if i := s.At(1, 1); i != -1 {
		t.Errorf("card %d in the sky", i)
	}
	s.Turn(2, 90, 1)
	s.Hold(2, 1)
	if !s.Frame(1.1) || s.Frame(3) {
		t.Error("a card picked up moves, then comes to rest")
	}
	if i := s.At(50, 40); i != 2 {
		t.Errorf("held up: card %d is in the hand", i)
	}
	s.Hold(-1, 3)
	s.Frame(5)
	if s.Held() != -1 || s.At(x, y/s.asp) != 2 {
		t.Error("the card was not put back")
	}
}

func TestAddingPutsTheHeldCardDown(t *testing.T) {
	s := table(200, 80, 1.5)
	s.Lay(Places("freeform", 0, 0, 1, false), nil, 0, 0, false)
	for n := 2; n < 9; n++ {
		s.Hold(n-2, float64(n))
		s.Add(Places("freeform", 0, 0, n, false), float64(n)+0.1)
	}
	s.Frame(20)
	for i, c := range s.cards {
		if c.height(20) != 0 {
			t.Errorf("card %d is still in the hand", i)
		}
	}
}

func TestEveryPicture(t *testing.T) {
	for n := 1; n <= Deck; n++ {
		l, err := scan(n)
		if err != nil || l.w != 224 || l.h != 384 {
			t.Errorf("card %d: %v", n, err)
		}
	}
}

func BenchmarkFrame(b *testing.B) {
	s := table(320, 134, 1.5)
	s.Lay(Places("celtic", 0, 0, 10, false), []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 10, 0, false)
	s.Hold(0, 0)
	s.Frame(2)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Frame(2 + float64(i)/30)
	}
}
