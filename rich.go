package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/daibar/go-the-tarot/internal/scene"
)

// The rich version: the same deck, spreads and saved readings as the plain
// pages, on a table at night drawn by internal/scene.

// what is written beside a card that is held up
const (
	wordsCard = iota
	wordsWaite
	wordsMindful
)

// richTable is one reading on the table, or the deck being leafed through.
type richTable struct {
	u     *ui
	s     *scene.Scene
	begin time.Time
	r     *Reading

	words, scroll int
	said          string // a passing remark for the bottom line
	painter       painter
	sent          int // how much the last frame took

	// leafing through the deck instead of reading
	browse  bool
	ordered bool
	outline *outline
	shown   []Position // cards leafed past, when they come at random
	at      int
	dwell   time.Duration // turns by itself; 0 waits
	due     time.Time
	resting bool
}

func runRich(u *ui, p plan) {
	v := &richTable{u: u, s: &scene.Scene{}, begin: time.Now()}
	fresh := true
	switch p.mode {
	case modePast:
		r, ok := u.past(p)
		if !ok {
			return
		}
		v.r, fresh = r, false
		u.query = r.Query
		if r.Spread == nil {
			u.pile.reversals = r.Reversals
			u.pile.without(r.Positions)
		}
	case modeExplore, modeCarousel:
		v.browse, v.ordered = true, p.mode == modeExplore || p.ordered
		if p.mode == modeCarousel {
			v.dwell = p.dwell
		}
		v.outline = newOutline(u.deck.guide)
		v.r = &Reading{}
	case modeFreeform:
		u.pile.gather()
		v.r = &Reading{Query: u.query}
	default:
		s := spreads[string(p.mode)]
		if p.mode == mode(worldbuildingKey) {
			s = worldbuildingSpreadFor(p.trumps, p.courts)
		}
		u.pile.gather()
		v.r = newReading(u.deck, u.pile, s, u.query, nil)
		turned := 0
		if u.opts.layout {
			turned = len(v.r.Positions)
		}
		u.keep(v.r, turned)
	}
	fmt.Print("\x1b[?1049h")
	defer fmt.Print("\x1b[0m\x1b[?1049l")
	v.resize()
	if v.browse {
		v.s.Lay(scene.Places("", 0, 0, 1, false), nil, 0, v.now(), true)
		v.leaf(1)
	} else {
		v.lay(fresh)
	}
	v.run()
}

func (v *richTable) now() float64 { return time.Since(v.begin).Seconds() }

// beside reports whether there is room for the words next to a held card.
func (v *richTable) beside() bool { return v.u.t.cols >= 84 }

// resize fits the scene to the terminal; the last line is for hints.
func (v *richTable) resize() {
	cols, rows := v.u.t.cols, v.u.t.rows-1
	all := scene.Rect{W: float64(cols), H: float64(rows)}
	hand := all
	if v.beside() {
		hand.W = min(all.W*0.55, all.H*2*7/12+4)
		_, _, w, _ := v.panel()
		hand.X = max(0, (float64(cols)-hand.W-float64(w)-4)/2)
	} else {
		hand.H = all.H * 0.6
	}
	v.s.Resize(cols, rows, 2, all, hand)
	v.painter = painter{}
}

// panel is where the words go: column, row, width, height.
func (v *richTable) panel() (x, y, w, h int) {
	cols, rows := v.u.t.cols, v.u.t.rows-1
	if v.beside() {
		card := int(min(float64(cols)*0.55, float64(rows)*2*7/12+4))
		w = min(cols-card-6, wrapWidth)
		x = max(0, (cols-card-w-4)/2) + card + 2
		return x, 2, w, rows - 4
	}
	y = rows*6/10 + 1
	return 2, y, cols - 4, rows - y
}

func (v *richTable) tall() bool { return v.u.t.cols < v.u.t.rows*2 }

// places lays out the cards on the table: all of a spread, or as much of a
// free form reading as came out of one shuffle.
func (v *richTable) places() ([]scene.Slot, []int) {
	drawn := v.r.Positions
	spread, trumps, courts := string(modeFreeform), 0, 0
	if v.r.Spread != nil {
		spread = v.r.Spread.Key
		trumps, courts = pulled(v.r.Spread)
		if v.r.toSave().NPCsSecond() {
			spread = scene.NPCsSecond
		}
	} else {
		drawn = drawn[v.first():]
	}
	cards := make([]int, len(drawn))
	for i, p := range drawn {
		cards[i] = p.Card.Number
	}
	return scene.Places(spread, trumps, courts, len(cards), v.tall()), cards
}

// first is the reading's first card that is on the table.
func (v *richTable) first() int {
	if n := len(v.r.Positions); v.r.Spread == nil && n > 0 {
		return (n - 1) / deckSize * deckSize
	}
	return 0
}

func (v *richTable) lay(deal bool) {
	slots, cards := v.places()
	v.s.Lay(slots, cards, v.r.Turned-v.first(), v.now(), deal)
}

// held is the card being looked at, or nil.
func (v *richTable) held() *Position {
	i := v.s.Held()
	if i < 0 || v.first()+i >= len(v.r.Positions) {
		return nil
	}
	return &v.r.Positions[v.first()+i]
}

func (v *richTable) hold(i int) {
	v.s.Hold(i, v.now())
	v.scroll = 0
	if v.words == wordsMindful {
		v.words = wordsCard
	}
}

// next turns over the next card, or draws one, and holds it up.
func (v *richTable) next() {
	r := v.r
	if r.Spread == nil {
		card, ok := v.u.pile.Draw()
		if !ok {
			return
		}
		p := place(v.u.deck, card, nil)
		p.Draw = len(r.Positions) + 1
		r.Positions = append(r.Positions, p)
		slots, _ := v.places()
		if len(slots) == 1 {
			v.s.Lay(slots, nil, 0, v.now(), true)
		} else {
			v.s.Add(slots, v.now())
		}
	} else if r.Turned >= len(r.Positions) {
		v.said = "every card is turned: a number looks at one again, j writes in the journal, x exports"
		return
	}
	v.u.keep(r, r.Turned+1)
	i := r.Turned - 1 - v.first()
	v.s.Turn(i, r.Positions[r.Turned-1].Card.Number, v.now())
	v.hold(i)
}

// leaf goes to another card of the deck.
func (v *richTable) leaf(by int) {
	var p Position
	if v.ordered {
		v.outline.moveCard(by)
		notes := v.outline.rows[v.outline.cursor].notes
		if notes == nil {
			return
		}
		card, _ := v.u.deck.cardNamed(notes.Name)
		p = place(v.u.deck, card, nil)
	} else {
		v.at = max(v.at+by, 1)
		if v.at > len(v.shown) {
			card, _ := v.u.pile.Draw()
			v.shown = append(v.shown, place(v.u.deck, card, nil))
			v.at = len(v.shown)
		}
		p = v.shown[v.at-1]
	}
	v.show(p)
}

func (v *richTable) show(p Position) {
	v.r.Positions = []Position{p}
	v.r.Turned = 1
	v.s.Turn(0, p.Card.Number, v.now())
	v.hold(0)
	v.due = time.Now().Add(v.dwell)
}

func (v *richTable) run() {
	for {
		moving := v.s.Frame(v.now())
		lines := 0
		if p := v.held(); p != nil && !v.u.opts.bare {
			lines = v.write(*p)
		} else if !moving {
			v.captions()
		}
		v.paint()
		if v.browse && v.dwell > 0 && !v.resting && time.Now().After(v.due) {
			v.leaf(1)
			continue
		}
		wait := 120 * time.Millisecond
		if moving {
			wait = 30 * time.Millisecond
		}
		wait = pause(v.sent, moving, wait)
		key, ok, timedOut, resized := v.u.t.keyWithin(wait)
		key = v.u.t.asMenu(key)
		if !ok || key == keyQuit {
			return
		}
		if resized {
			v.resize()
			if !v.browse {
				held := v.s.Held()
				v.lay(false)
				v.s.Hold(held, v.now()-1)
			}
			continue
		}
		if timedOut {
			continue
		}
		v.said = ""
		if !v.key(key, lines) {
			return
		}
	}
}

// key answers one keypress. lines is how far the words can scroll.
func (v *richTable) key(key string, lines int) bool {
	held := v.held() != nil
	onTable := min(v.r.Turned, len(v.r.Positions)) - v.first()
	switch key {
	case "M", "w":
		to := map[string]int{"M": wordsMindful, "w": wordsWaite}[key]
		if held {
			if v.words == to {
				to = wordsCard
			}
			v.words, v.scroll = to, 0
		}
		return true
	case "t":
		v.u.opts.bare = !v.u.opts.bare
		return true
	case keyDown, "d", keyPgDn:
		if held {
			step := 1
			if key != keyDown {
				step = 8
			}
			v.scroll = min(v.scroll+step, max(lines, 0))
		}
		return true
	case keyUp, "u", keyPgUp:
		step := 1
		if key != keyUp {
			step = 8
		}
		v.scroll = max(v.scroll-step, 0)
		return true
	}
	if v.browse {
		return v.browseKey(key)
	}
	switch key {
	case keyEnter, " ", "n":
		if held && v.r.Spread != nil && v.r.Turned >= len(v.r.Positions) {
			v.hold(-1)
		} else {
			v.next()
		}
	case keyRight, keyLeft:
		// step through the cards that have been turned
		if onTable < 1 {
			break
		}
		i := v.s.Held()
		if key == keyRight {
			i++
		} else if i < 0 {
			i = onTable - 1
		} else {
			i--
		}
		if i >= onTable {
			i = -1
		}
		v.hold(i)
	case "a", keyEsc, keyBksp:
		v.hold(-1)
	case "j":
		v.journal()
	case "x":
		v.export()
	default:
		n := v.r.Turned
		if i, ok := cardKey(key, max(n, 1)); ok && i < onTable {
			v.hold(i)
		}
	}
	return true
}

func (v *richTable) browseKey(key string) bool {
	switch key {
	case keyRight, keyEnter, "n":
		v.leaf(1)
	case " ":
		if v.dwell > 0 {
			v.resting = !v.resting
			v.due = time.Now().Add(v.dwell)
		} else {
			v.leaf(1)
		}
	case keyLeft, "p":
		v.leaf(-1)
	case "+", "=":
		if v.dwell > 0 {
			v.dwell += dwellStep
		}
	case "-", "_":
		if v.dwell > 0 {
			v.dwell = max(v.dwell-dwellStep, minDwell)
		}
	case "r":
		p := v.r.Positions[0]
		v.show(place(v.u.deck, v.u.deck.reversed(p.Card, !p.Card.Reversed), nil))
	case "/":
		if !v.ordered {
			break
		}
		name, ok := v.ask(" Find a card: ", false)
		if !ok {
			return false
		}
		if i := v.outline.find(name, v.outline.cursor, 1); i >= 0 {
			v.outline.jump(i)
			card, _ := v.u.deck.cardNamed(v.outline.rows[i].notes.Name)
			v.show(place(v.u.deck, card, nil))
		} else if name != "" {
			v.said = "no card matching " + name
		}
	}
	return true
}

// ask takes the bottom line for a question.
func (v *richTable) ask(prompt string, text bool) (string, bool) {
	defer func() {
		v.painter = painter{} // whatever was typed, paint everything again
		fmt.Print("\x1b[0m\x1b[?25l\x1b[2J")
	}()
	fmt.Printf("\x1b[%d;1H\x1b[0m\x1b[2K\x1b[?25h", v.u.t.rows)
	if text {
		return v.u.t.askText(prompt)
	}
	return v.u.t.askLine(prompt)
}

func (v *richTable) journal() {
	if len(v.r.Positions) == 0 {
		return
	}
	prompt := " Journal (ctrl-e for your editor): "
	if v.r.Journal != "" {
		prompt = " Journal (blank keeps what is there, ctrl-e for your editor): "
	}
	if text, ok := v.ask(prompt, true); ok && text != "" {
		v.r.Journal = text
		v.u.keep(v.r, 0)
		v.said = "written in the journal"
	}
}

// export writes the reading out as the plain version does.
func (v *richTable) export() {
	if len(v.r.Positions) == 0 {
		v.said = "nothing drawn yet"
		return
	}
	opts := v.u.opts
	opts.color, opts.bare, opts.full = false, false, false
	path, err := exportReading(v.r, opts)
	if err != nil {
		v.said = err.Error()
		return
	}
	v.said = "written to " + path
}

// plainText spells the guide's words with the characters the scene has.
var plainText = strings.NewReplacer("—", "-", "–", "-", "…", "...", "é", "e", "ê", "e", "ē", "e", "ō", "o",
	"’", "'", "‘", "'", "“", `"`, "”", `"`, "·", "-")

// write puts the words beside the held card, and says how many lines do not
// fit.
func (v *richTable) write(p Position) (more int) {
	x, y, w, h := v.panel()
	if w < 16 || h < 3 {
		return 0
	}
	type line struct {
		text    string
		r, g, b byte
	}
	var lines []line
	add := func(text string, r, g, b byte) {
		if strings.TrimSpace(text) == "" {
			return
		}
		for _, l := range strings.Split(wrap(plainText.Replace(text), w-2), "\n") {
			lines = append(lines, line{l, r, g, b})
		}
		lines = append(lines, line{})
	}
	add(p.heading(), 255, 215, 114)
	if p.Label != "" {
		lines = lines[:len(lines)-1]
		add(p.Label, 208, 218, 213)
	}
	orientation := "Upright: "
	if p.Card.Reversed {
		orientation = "Reversed: "
	}
	switch v.words {
	case wordsMindful:
		add(p.Notes.MindfulTitle, 208, 218, 213)
		add(p.Notes.MindfulBody, 236, 228, 212)
	case wordsWaite:
		add("Waite (1911): "+p.Notes.Waite(p.Card.Reversed), 236, 228, 212)
	default:
		add(p.NoteLong, 169, 230, 187)
		add(orientation+p.Notes.Summary(p.Card.Reversed), 236, 228, 212)
		add(p.Notes.Imagery, 165, 158, 178)
		add(p.Meaning, 165, 158, 178)
	}
	lines = lines[:len(lines)-1]
	more = max(len(lines)-h, 0)
	v.scroll = min(v.scroll, more)
	blank := strings.Repeat(" ", w+2)
	show := lines[v.scroll:min(len(lines), v.scroll+h)]
	for i := -1; i <= len(show); i++ {
		v.s.Text(x-1, y+i, blank, 0, 0, 0)
	}
	for i, l := range show {
		v.s.Text(x+1, y+i, l.text, l.r, l.g, l.b)
	}
	if v.scroll < more {
		v.s.Text(x+w-6, y+len(show), "more v", 211, 173, 85)
	}
	return more
}

// captions names each place of a worldbuilding spread, and the part of the deck
// it draws from, under its card.
func (v *richTable) captions() {
	if v.browse || v.u.opts.bare || v.r.Spread == nil || v.r.Spread.Key != worldbuildingKey {
		return
	}
	spots, w, h := v.s.Under()
	// clear the cloth behind all of them first, so that no name loses a letter
	// to its neighbour's margin
	for _, clear := range []bool{true, false} {
		for i, p := range spots {
			name := positionLabel(v.r.Positions[i])
			name, _, _ = strings.Cut(name, " (") // which of several is plain to see
			rows := strings.Split(wrap(name, int(w)), "\n")
			deck := len(rows)
			rows = append(rows, strings.Split(wrap(v.r.Spread.Positions[i].deckName(), int(w)), "\n")...)
			for j, text := range rows[:min(len(rows), max(int(h), 1))] {
				c, r := int(p[0])-len(text)/2, int(p[1])+1+j
				switch {
				case clear:
					v.s.Text(c-1, r, strings.Repeat(" ", len(text)+2), 0, 0, 0)
				case j < deck:
					v.s.Text(c, r, text, 236, 228, 212)
				default:
					v.s.Text(c, r, text, 211, 173, 85)
				}
			}
		}
	}
}

func (v *richTable) hint() string {
	if v.said != "" {
		return v.said
	}
	held := v.held() != nil
	words := "M mindful, w Waite, t text, "
	switch {
	case v.browse && v.dwell > 0:
		state := fmt.Sprintf("a card every %ds", int(v.dwell.Seconds()))
		if v.resting {
			state = "resting"
		}
		return state + ": space rests, + - pace, arrows turn, " + words + "m menu, q leaves"
	case v.browse && v.ordered:
		return "arrows leaf through, / finds, r reverses, " + words + "m menu, q leaves"
	case v.browse:
		return "arrows turn, " + words + "m menu, q leaves"
	case v.r.Spread == nil && held:
		return "enter draws again, a the table, " + words + "j journal, m menu, q leaves"
	case v.r.Spread == nil:
		return fmt.Sprintf("enter draws a card (%d in the pile), j journal, x exports, m menu, q leaves", v.u.pile.Remaining())
	case v.r.Turned < len(v.r.Positions) && held:
		return "enter turns the next card, a the table, " + words + "m menu, q leaves"
	case v.r.Turned < len(v.r.Positions):
		return fmt.Sprintf("enter turns the next card (%d of %d), arrows look again, m menu, q leaves", v.r.Turned+1, len(v.r.Positions))
	case held:
		return "enter puts it down, arrows step, " + words + "j journal, x exports, m menu, q leaves"
	}
	return "a number or the arrows look at a card, j journal, x exports, m menu, q leaves"
}

// paint sends what has changed in the picture, and the hint under it.
func (v *richTable) paint() {
	text := []rune(" " + v.hint())
	out := v.painter.paint(v.s.Cells, v.s.Cols, v.s.Rows, v.u.opts.color, string(text[:min(len(text), max(v.s.Cols-1, 0))]))
	v.sent = len(out)
	os.Stdout.WriteString(out)
}
