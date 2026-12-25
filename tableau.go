package main

import (
	"fmt"
	"slices"
	"strings"
)

// slot is where a position sits in the tableau grid.
type slot struct{ row, col int }

// layouts place each position of a spread on a grid. The Celtic cross keeps its
// traditional shape: the cross on the left, the staff climbing on the right.
//
//	     [5]          [10]
//	[3] [1][2] [4]    [9]
//	     [6]           [8]
//	                   [7]
//
// A three card spread is simply a row.
var layouts = map[string][]slot{
	"celtic": {
		{1, 1}, // 1 the present, at the centre
		{1, 2}, // 2 crossing it
		{1, 0}, // 3 to the left
		{1, 3}, // 4 to the right
		{0, 1}, // 5 above
		{2, 1}, // 6 below
		{3, 4}, // 7 the foot of the staff
		{2, 4}, // 8
		{1, 4}, // 9
		{0, 4}, // 10 the head of the staff
	},
	"three": {{0, 0}, {0, 1}, {0, 2}},
}

// worldbuildingLayout places a worldbuilding spread: however many Adventure
// Starters were pulled along the top left, however many NPCs along the top
// right, and the fixed Character Archetypes, Conflicts, National Motivations, and
// Goals & World row underneath. The top row widens to fit both groups without
// them overlapping when more than one of either was pulled.
func worldbuildingLayout(s *Spread) []slot {
	var trumps, courts int
	for _, def := range s.Positions {
		switch {
		case slices.Equal(def.Draw, majorArcana):
			trumps++
		case slices.Equal(def.Draw, courtCards):
			courts++
		}
	}
	places := make([]slot, 0, len(s.Positions))
	starter, npc, suit := 0, max(4, trumps+courts)-courts, 0
	for _, def := range s.Positions { // in whichever order they were dealt
		switch {
		case slices.Equal(def.Draw, majorArcana):
			places = append(places, slot{0, starter})
			starter++
		case slices.Equal(def.Draw, courtCards):
			places = append(places, slot{0, npc})
			npc++
		default:
			places = append(places, slot{1, suit})
			suit++
		}
	}
	return places
}

// layoutFor returns the tableau slots for a spread: the fixed table above for
// most spreads, or a shape computed on the spot for the worldbuilding spread,
// whose position count varies with how many trumps and court cards were
// pulled.
func layoutFor(s *Spread) []slot {
	if s.Key == worldbuildingKey {
		return worldbuildingLayout(s)
	}
	return layouts[s.Key]
}

const (
	tableauGap = 2
	minCellArt = 4
	maxCellArt = 14
)

// hasLayout reports whether a spread can be laid out as a tableau.
func hasLayout(s *Spread) bool {
	if s == nil {
		return false
	}
	l := layoutFor(s)
	return l != nil && len(l) >= len(s.Positions)
}

// tableau draws the whole reading at once, every card pictured in its place.
func tableau(r *Reading, opts options) string {
	if !hasLayout(r.Spread) {
		return " That reading has no layout to show.\n"
	}
	return header(r) + tableauGrid(r, opts)
}

// tableauGrid is the grid alone, with no header: the export builds its own
// header once for the whole file, ahead of the journal entry and the layout
// alike, so the two never print one twice between them.
func tableauGrid(r *Reading, opts options) string {
	places := layoutFor(r.Spread)

	rows, cols := 0, 0
	for i := range r.Positions {
		rows = max(rows, places[i].row+1)
		cols = max(cols, places[i].col+1)
	}

	height := cellHeight(opts)
	cells := make(map[slot][]string, len(r.Positions))
	width := 0
	for i, p := range r.Positions {
		cell := cellFor(i, p, height, opts)
		cells[places[i]] = cell
		width = max(width, columnWidth(cell))
	}

	var sb strings.Builder
	for row := range rows {
		// Every column takes the same width whether or not a card sits there,
		// so the cross keeps its shape around the empty middle.
		height := 0
		for col := range cols {
			height = max(height, len(cells[slot{row, col}]))
		}
		band := make([]string, height)
		for col := range cols {
			cell := cells[slot{row, col}]
			for i := range band {
				var seg string
				if i < len(cell) {
					seg = cell[i]
				}
				if col > 0 {
					band[i] += strings.Repeat(" ", tableauGap)
				}
				band[i] += seg + strings.Repeat(" ", max(width-visibleWidth(seg), 0))
			}
		}
		for i, l := range band {
			band[i] = strings.TrimRight(l, " ")
		}
		sb.WriteString(indent(strings.Join(band, "\n"), " ") + "\n \n")
	}
	if r.Spread.Summarize {
		sb.WriteString(summaryBlock(r))
	}
	sb.WriteString(divider + "\n")
	return sb.String()
}

// summaryBlock is a plain-text recap of every position and what landed there,
// for a spread whose tableau is meant to be read at a glance rather than
// walked through card by card.
func summaryBlock(r *Reading) string {
	var sb strings.Builder
	sb.WriteString(" Summary:\n")
	for i, p := range r.Positions {
		line := fmt.Sprintf("%d. %s: %s", i+1, positionLabel(p), p.title())
		if note := summaryNote(p); note != "" {
			line += " - " + note
		}
		sb.WriteString(indent(wrap(line, wrapWidth), "  ") + "\n")
	}
	sb.WriteString(" \n")
	return sb.String()
}

// summaryNote is a tableau summary line's one-line interpretation: the
// spread's own hook if it has one (worldbuilding, from worldbuilding_notes.go
// — the fuller version of it sits on the card's own page), or else the
// opening sentence of the same guide summary explore mode shows.
func summaryNote(p Position) string {
	if p.NoteShort != "" {
		return p.NoteShort
	}
	if p.Notes == nil {
		return ""
	}
	return firstSentence(p.Notes.Summary(p.Card.Reversed))
}

// positionLabel strips the "Card N: " prefix a position's label carries,
// leaving just what it signifies ("Adventure Starter", "NPC", ...).
func positionLabel(p Position) string {
	if _, label, ok := strings.Cut(p.Label, ": "); ok {
		return label
	}
	return p.Label
}

// cellHeight picks the picture size for a tableau. Every spread uses the size a
// three card row would take, so a card is the same size in the Celtic cross as
// it is in a three card reading; a cross that will not fit is scrolled instead
// of shrunk.
func cellHeight(opts options) int {
	screenCols, screenRows := opts.cols, opts.rows
	if screenCols <= 0 {
		screenCols = defaultCols
	}
	if screenRows <= 0 {
		screenRows = 24
	}
	const acrossThree = 3
	// A card picture is about 1.14 columns wide per row of height.
	byWidth := int(float64((screenCols-tableauGap*(acrossThree-1)-2)/acrossThree) / 1.14)
	// One band of cards, its caption, and the reading's banner.
	byHeight := screenRows - 12
	return min(max(min(byWidth, byHeight), minCellArt), maxCellArt)
}

// cellFor is one card of the tableau: its picture, numbered underneath, with
// the position it landed in named alongside it.
func cellFor(i int, p Position, height int, opts options) []string {
	art := photoLines(p, options{art: artPhoto, height: height, color: opts.color})
	if len(art) == 0 {
		art = sketchLines(p, options{art: artSketch})
	}
	width := max(columnWidth(art), 8)
	caption := fmt.Sprintf("%d. %s (%s)", i+1, p.Card.Name, positionLabel(p))
	if p.Card.Reversed {
		caption += " (rev)"
	}
	// Card names outrun a narrow cell, so let the caption take a second line
	// rather than truncating it.
	return append(art, strings.Split(wrap(caption, width), "\n")...)
}
