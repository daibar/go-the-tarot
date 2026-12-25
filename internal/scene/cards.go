package scene

import (
	"embed"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"math"
	"sort"
)

// The size of a card, on a table measured in the same units.
const (
	cardH = 2.6
	cardW = cardH * 7 / 12
)

// Deck is how many pictures there are. A card is numbered as the deck table
// numbers it: 1-78 upright, the same card reversed 78 higher.
const Deck = 78

//go:embed cards/*.jpg
var pictures embed.FS

// Slot is a card's place on the cloth: the middle of it, and whether it lies
// across the one beneath.
type Slot struct {
	X, Y   float64
	Across bool
}

// NPCsSecond is the worldbuilding spread as older saved readings have it, with
// the NPCs dealt straight after the starters instead of last.
const NPCsSecond = "worldbuilding-npcs-second"

// Places lays out a reading of n cards. tall is for screens higher than wide.
func Places(spread string, trumps, courts, n int, tall bool) []Slot {
	const dx, dy = cardW + 0.42, cardH + 0.36
	if n <= 0 {
		return nil
	}
	if spread == "celtic" {
		// the cross with the staff climbing beside it, the second card laid
		// across the first the way it is done by hand
		const a = cardH + 0.1 // room for the crossing card's ends
		left := -(a + dx + 0.35) / 2
		all := []Slot{
			{left, 0, false}, {left, 0, true}, {left - a/2 - dx/2 - 0.02, 0, false}, {left + a/2 + dx/2 + 0.02, 0, false},
			{left, dy, false}, {left, -dy, false},
		}
		for i := 0; i < 4; i++ {
			all = append(all, Slot{left + a/2 + dx*1.5 + 0.35, dy * (float64(i) - 1.5), false})
		}
		mid := (all[2].X + all[9].X) / 2
		for i := range all {
			all[i].X -= mid
		}
		return all[:min(n, len(all))]
	}
	if spread == "worldbuilding" || spread == NPCsSecond {
		// The starters at the top left and the NPCs at the far right; under
		// them archetypes, conflicts, motivations and goals. A screen too
		// narrow for the whole top row takes it two and two.
		across, wide := max(4, trumps+courts), 3
		if tall && across > 4 {
			across, wide = 4, 2
		}
		top := (max(trumps, courts) + wide - 1) / wide
		var out []Slot
		at := func(col float64, row int) {
			// captions go under the cards, so the rows stand further apart
			// and higher, to keep the last ones inside the trim
			out = append(out, Slot{X: (col - float64(across-1)/2) * dx, Y: (float64(top)/2-float64(row))*(cardH+0.95) + 0.37})
		}
		for i := 0; i < trumps; i++ {
			at(float64(i%wide), i/wide)
		}
		npcs := func() {
			for i := 0; i < courts; i++ {
				inRow := min(wide, courts-i/wide*wide)
				at(float64(across-inRow+i%wide), i/wide)
			}
		}
		if spread == NPCsSecond {
			npcs()
		}
		for i := 0; i < 4; i++ {
			at(float64(across-4)/2+float64(i), top)
		}
		if spread != NPCsSecond {
			npcs()
		}
		return out[:min(n, len(out))]
	}
	var rows []int
	switch {
	case n <= 3:
		rows = []int{n}
	default:
		// a growing pile: room for a few more than there are, so that the
		// cards are not moved about at every draw
		want := 1.7
		if tall {
			want = 0.75
		}
		room := n
		for _, k := range []int{6, 10, 15, 21, 28, 40, 55, Deck} {
			if k >= n {
				room = k
				break
			}
		}
		across := max(1, int(math.Ceil(math.Sqrt(float64(room)*want*dy/dx))))
		for i := 0; i < room; i += across {
			rows = append(rows, across)
		}
	}
	var out []Slot
	for j, k := range rows {
		for i := 0; i < k && len(out) < n; i++ {
			out = append(out, Slot{X: (float64(i) - float64(k-1)/2) * dx, Y: (float64(len(rows)-1)/2 - float64(j)) * dy})
		}
	}
	return out
}

type card struct {
	n, was        int // its picture, and the one it is turning from; 0 is its back
	dealt, turned float64
	raised        float64 // when it was last picked up or put down
	up            bool
	from          float64 // how far up it was then
}

const (
	dealTime = 0.55
	turnTime = 0.6
	liftTime = 0.45
)

func ease(v float64) float64 { v = clamp(v, 0, 1); return v * v * (3 - 2*v) }

// Lay sets out a reading, dealing it card by card if asked to. Only the first
// turned cards show their faces.
func (s *Scene) Lay(slots []Slot, cards []int, turned int, now float64, deal bool) {
	s.slots, s.cards, s.held = slots, nil, -1
	for i := range slots {
		n := 0
		if i < turned && i < len(cards) {
			n = cards[i]
		}
		c := &card{n: n, was: n, dealt: -9, turned: -9, raised: -9}
		if deal && !s.Still {
			c.dealt = now + 0.13*float64(i)
		}
		s.cards = append(s.cards, c)
	}
	s.place()
}

// Add puts one more card down, face down, moving the others up to make room
// if the slots have changed.
func (s *Scene) Add(slots []Slot, now float64) {
	s.Hold(-1, now)
	c := &card{dealt: now, turned: -9, raised: -9}
	if s.Still {
		c.dealt = -9
	}
	s.cards = append(s.cards, c)
	if extra := len(s.cards) - len(slots); extra > 0 { // the pile was shuffled again
		s.cards = s.cards[extra:]
	}
	s.slots = slots
	s.place()
}

// Turn shows a card's face, or changes it for another.
func (s *Scene) Turn(i, n int, now float64) {
	if i < 0 || i >= len(s.cards) || s.cards[i].n == n {
		return
	}
	c := s.cards[i]
	c.was, c.n, c.turned = c.n, n, now
	if s.Still {
		c.turned = -9
	}
}

// Hold picks a card up to look at it, and puts down any other. -1 puts it down.
func (s *Scene) Hold(i int, now float64) {
	if i >= len(s.cards) {
		i = -1
	}
	if i == s.held {
		return
	}
	move := func(j int, up bool) {
		if j < 0 {
			return
		}
		c := s.cards[j]
		c.from, c.up, c.raised = c.height(now), up, now
		if s.Still {
			c.raised = -9
		}
	}
	move(s.held, false)
	move(i, true)
	s.held = i
}

// Held is the card being looked at, or -1.
func (s *Scene) Held() int { return s.held }

// height is how far up a card is, from the table at 0 to the eye at 1.
func (c *card) height(now float64) float64 {
	k := ease((now - c.raised) / liftTime)
	to := 0.0
	if c.up {
		to = 1
	}
	return c.from + (to-c.from)*k
}

// sheet is a card as it stands on screen: its middle, and the arrows from
// there to its right edge and its top edge, in cells across.
type sheet struct {
	x, y   float64
	rx, ry float64
	ux, uy float64
	lift   float64 // off the table
	face   int
}

func (s *Scene) sheet(i int) sheet {
	c, l := s.cards[i], s.slots[i]
	now := s.now
	at := vec{l.X, l.Y, 0}
	// dealt from the deck, out of sight at the lower right
	if k := ease((now - c.dealt) / dealTime); k < 1 {
		start := vec{s.bx + 2.5, -s.by - 3.5, 0}
		at = start.add(at.sub(start).mul(k))
		at[2] = math.Sin(k*math.Pi) * 0.6
	}
	// a turn goes edge-on halfway, and swaps the pictures there
	t := clamp((now-c.turned)/turnTime, 0, 1)
	face, a := c.n, 0.0
	if t < 1 {
		a = ease(t) * math.Pi
		if a < math.Pi/2 {
			face = c.was
		} else {
			a -= math.Pi
		}
	}
	at[2] += math.Abs(math.Sin(a)) * cardW / 2
	sinA, cosA := math.Sincos(a)
	right, up := vec{cosA * cardW / 2, 0, sinA * cardW / 2}, vec{0, cardH / 2, 0}
	if l.Across {
		right, up = vec{0, -cosA * cardW / 2, sinA * cardW / 2}, vec{cardH / 2, 0, 0}
	}
	q := sheet{face: face, lift: at[2]}
	q.x, q.y = s.project(at)
	q.rx, q.ry = right[0]*s.unit, -right.dot(upScr)*s.unit
	q.ux, q.uy = up[0]*s.unit, -up.dot(upScr)*s.unit
	if k := c.height(now); k > 0 {
		h := s.hand
		size := math.Min(h.H*s.asp, h.W*cardH/cardW) / 2 * 0.97 // half its height
		mix := func(a *float64, b float64) { *a += (b - *a) * k }
		mix(&q.x, h.X+h.W/2)
		mix(&q.y, (h.Y+h.H/2)*s.asp)
		mix(&q.rx, cosA*size*cardW/cardH)
		mix(&q.ry, -sinA*size*0.12)
		mix(&q.ux, 0)
		mix(&q.uy, -size)
		mix(&q.lift, 1.6)
	}
	if face > Deck { // reversed: the picture stands on its head
		q.rx, q.ry, q.ux, q.uy = -q.rx, -q.ry, -q.ux, -q.uy
	}
	return q
}

// box is the cells a sheet can touch.
func (s *Scene) box(q sheet) (c0, r0, c1, r1 int) {
	w, h := math.Abs(q.rx)+math.Abs(q.ux), math.Abs(q.ry)+math.Abs(q.uy)
	return max(0, int(q.x-w-1)), max(0, int((q.y-h)/s.asp-1)),
		min(s.Cols-1, int(q.x+w+1)), min(s.Rows-1, int((q.y+h)/s.asp+1))
}

// into gives the way from a place on screen to one on the sheet, where the
// edges are at -1 and 1. It is false while the sheet is seen edge-on.
func (q sheet) into() (func(x, y float64) (u, v float64), bool) {
	det := q.rx*q.uy - q.ry*q.ux
	if math.Abs(det) < 0.5 {
		return nil, false
	}
	return func(x, y float64) (float64, float64) {
		x, y = x-q.x, y-q.y
		return (x*q.uy - y*q.ux) / det, (y*q.rx - x*q.ry) / det
	}, true
}

// Under gives the place just below each card where it lies on the table, and
// how wide (in columns) and high (in rows) a caption there may be.
func (s *Scene) Under() (spots [][2]float64, w, h float64) {
	for _, l := range s.slots {
		x, y := s.project(vec{l.X, l.Y - cardH/2, 0})
		spots = append(spots, [2]float64{x, y / s.asp})
	}
	return spots, (cardW + 0.36) * s.unit, 0.9 * sinT * s.unit / s.asp
}

// At finds the card under a place on the screen, or -1.
func (s *Scene) At(col, row float64) int {
	best, top := -1, math.Inf(-1)
	for i, c := range s.cards {
		q := s.sheet(i)
		in, ok := q.into()
		if !ok {
			continue
		}
		u, v := in(col, row*s.asp)
		if z := c.height(s.now)*10 + float64(i)/100; math.Abs(u) <= 1 && math.Abs(v) <= 1 && z > top {
			best, top = i, z
		}
	}
	return best
}

func (s *Scene) drawCards(moon vec) (moving bool) {
	order := make([]int, len(s.cards))
	high := 0.0
	for i, c := range s.cards {
		order[i] = i
		high = math.Max(high, c.height(s.now))
		if s.now < c.dealt+dealTime || s.now < c.turned+turnTime || s.now < c.raised+liftTime {
			moving = true
		}
	}
	key := func(i int) float64 { return s.cards[i].height(s.now) }
	sort.SliceStable(order, func(a, b int) bool { return key(order[a]) < key(order[b]) })
	dimmed := false
	for _, i := range order {
		if s.now < s.cards[i].dealt {
			continue
		}
		h := key(i)
		if h > 0 && !dimmed { // the table falls back into the dark
			s.dim(1 - 0.68*high)
			dimmed = true
		}
		s.drawCard(s.sheet(i), h, moon)
	}
	return moving
}

func (s *Scene) drawCard(q sheet, h float64, moon vec) {
	s.shadow(q)
	in, ok := q.into()
	if !ok {
		return
	}
	p := face(q.face)
	// the copy of the picture whose dots are about as far apart as the samples
	across := math.Hypot(q.rx, q.ry) * 4 // samples over the card's width
	lv := p.at(across)
	fire := 0.93 + 0.07*s.fires[0].lit
	c0, r0, c1, r1 := s.box(q)
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			var L [6]float64
			var sum vec
			n := 0
			gu, gv := 0.0, 0.0
			for k := range L {
				a, b := float64(k%2), float64(k/2)
				u, v := in(float64(c)+0.25+0.5*a, (float64(r)+(b+0.5)/3)*s.asp)
				if math.Abs(u) > 1 || math.Abs(v) > 1 {
					continue
				}
				n++
				gu += a*2 - 1
				gv += 1 - b
				t := lv.get(u, v)
				L[k] = lum(t)
				sum = sum.add(t)
			}
			if n < 2 {
				continue
			}
			col := sum.mul(1 / float64(n))
			table := s.light(s.cell(c, r), moon).mul(1.55)
			if s.cell(c, r).m < mGrass { // over the sky
				table = moon.mul(0.6)
			}
			eye := vec{1.0, 0.96, 0.88}.mul(0.84 * fire)
			var lit vec
			for k := range lit {
				lit[k] = table[k] + (eye[k]-table[k])*h
			}
			if n < 6 { // the edge of the card
				s.put(c, r, stroke(-gv, gu), vec{0.86 * lit[0], 0.80 * lit[1], 0.66 * lit[2]})
				continue
			}
			out := vec{col[0] * lit[0], col[1] * lit[1], col[2] * lit[2]}
			ch := glyph(&L, c, r)
			if ch == ' ' {
				out = out.mul(0.6)
			}
			s.put(c, r, ch, out)
		}
	}
}

// glyph picks the character for a cell of a picture from six samples of its
// brightness: a stroke where it changes sharply, or a mark as heavy as it is
// bright. The line work of the old woodcuts is black, so it falls out as gaps.
func glyph(L *[6]float64, c, r int) byte {
	m := (L[0] + L[1] + L[2] + L[3] + L[4] + L[5]) / 6
	gx := ((L[1] + L[3] + L[5]) - (L[0] + L[2] + L[4])) / 3
	gy := ((L[4] + L[5]) - (L[0] + L[1])) / 2 // down the screen
	if g := math.Hypot(gx, gy); g > 0.17+0.12*m {
		return stroke(gy, gx)
	}
	v := clamp((m-0.10)*1.12+(hash(c, r)-0.5)*0.05, 0, 0.999)
	const marks = " .:;-=+*ox%8#&@"
	return marks[int(v*float64(len(marks)))]
}

// stroke is the character for a line that runs along (x, y), y up.
func stroke(x, y float64) byte {
	switch {
	case math.Abs(y) < math.Abs(x)*0.42:
		return '-'
	case math.Abs(x) < math.Abs(y)*0.42:
		return '|'
	case (x > 0) == (y > 0):
		return '/'
	}
	return '\\'
}

// shadow darkens what lies under a card, further off the higher it is.
func (s *Scene) shadow(q sheet) {
	d := (0.05 + 0.35*q.lift) * s.unit
	q.x, q.y = q.x+d, q.y+d*0.8
	in, ok := q.into()
	if !ok {
		return
	}
	c0, r0, c1, r1 := s.box(q)
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			if u, v := in(float64(c)+0.5, (float64(r)+0.5)*s.asp); math.Abs(u) <= 1 && math.Abs(v) <= 1 {
				i := (r*s.Cols + c) * 4
				for k := 1; k < 4; k++ {
					s.Cells[i+k] = byte(float64(s.Cells[i+k]) * 0.42)
				}
			}
		}
	}
}

// --- pictures ---------------------------------------------------------------

// level is a picture at one size.
type level struct {
	w, h int
	pix  []vec
}

func (l *level) get(u, v float64) vec {
	x := min(l.w-1, int((u+1)/2*float64(l.w)))
	y := min(l.h-1, int((1-v)/2*float64(l.h)))
	return l.pix[y*l.w+x]
}

// picture holds a picture at full size, half, a quarter and so on.
type picture []*level

func (p picture) at(across float64) *level {
	best := p[0]
	for _, l := range p {
		if float64(l.w) >= across*0.8 {
			best = l
		}
	}
	return best
}

func shrink(l *level) picture {
	out := picture{l}
	for l.w > 12 {
		n := &level{w: l.w / 2, h: l.h / 2}
		for y := 0; y < n.h; y++ {
			for x := 0; x < n.w; x++ {
				i := 2*y*l.w + 2*x
				n.pix = append(n.pix, l.pix[i].add(l.pix[i+1]).add(l.pix[i+l.w]).add(l.pix[i+l.w+1]).mul(0.25))
			}
		}
		out, l = append(out, n), n
	}
	return out
}

var seen = map[int]picture{}

// face is the picture of a card, or of the back all cards share.
func face(n int) picture {
	if n > Deck {
		n -= Deck
	}
	if p, ok := seen[n]; ok {
		return p
	}
	p := shrink(back())
	if n > 0 {
		if l, err := scan(n); err == nil {
			p = shrink(l)
		}
	}
	seen[n] = p
	return p
}

func scan(n int) (*level, error) {
	f, err := pictures.Open(fmt.Sprintf("cards/%d.jpg", n))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	l := &level{w: b.Dx(), h: b.Dy(), pix: make([]vec, 0, b.Dx()*b.Dy())}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			l.pix = append(l.pix, vec{float64(c.R) / 255, float64(c.G) / 255, float64(c.B) / 255})
		}
	}
	return l, nil
}

// back draws the back of the cards: a moon in a lattice, inside a gold border.
func back() *level {
	l := &level{w: 224, h: 384}
	gold, deep, pale := vec{0.86, 0.66, 0.30}, vec{0.34, 0.15, 0.40}, vec{0.80, 0.86, 0.82}
	for y := 0; y < l.h; y++ {
		for x := 0; x < l.w; x++ {
			px, py := float64(x)+0.5-112, float64(y)+0.5-192
			ex, ey := 112-math.Abs(px), 192-math.Abs(py)
			e, d := math.Min(ex, ey), math.Hypot(px, py)
			c := deep
			a, b := math.Mod(px+py+4480, 40)-20, math.Mod(px-py+4480, 40)-20
			if math.Min(math.Abs(a), math.Abs(b)) < 4 {
				c = vec{0.82, 0.52, 0.72}
			} else if math.Hypot(a, b) > 24 {
				c = gold.mul(0.8) // a stud in every diamond
			}
			switch {
			case e < 7:
				c = vec{0.10, 0.05, 0.13}
			case e < 14:
				c = gold
			case e < 20:
				c = vec{0.10, 0.05, 0.13}
			case d < 46 && math.Hypot(px-17, py) > 39:
				c = pale // the crescent
			case d < 56:
				c = vec{0.07, 0.05, 0.13}
			case d < 62:
				c = gold
			}
			l.pix = append(l.pix, c)
		}
	}
	return l
}
