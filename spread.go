package main

import (
	"fmt"
	"slices"
)

// PositionDef describes one slot in a spread: what it is called and what it
// signifies.
type PositionDef struct {
	Name    string
	Meaning string
	Draw    []int // upright card numbers this position may draw from; nil means anywhere in the pile
	// NoteFor, if set, looks up a spread-specific interpretation for whatever
	// card lands here (short for the tableau summary, long for its own page),
	// rather than relying on Meaning alone, which is the same for every card.
	NoteFor func(cardName string, reversed bool) (short, long string)
}

// cardRange lists upright card numbers lo through hi, inclusive.
func cardRange(lo, hi int) []int {
	r := make([]int, 0, hi-lo+1)
	for n := lo; n <= hi; n++ {
		r = append(r, n)
	}
	return r
}

// The worldbuilding spread draws each position from a specific slice of the
// deck rather than the shuffled pile at large: a suit's pip cards, the
// court cards across every suit, or the Major Arcana. See number_cards.dat
// for the numbering these ranges rely on.
//
// majorArcana runs 2-21 (The Magician through Judgement), not the full 1-22:
// the Tarot Worldbuilding Spread supplement maps the trumps to a d20 roll,
// leaving out The Fool and The World, so every Adventure Starter draw has a
// quest waiting for it in worldbuilding_notes.go.
var (
	majorArcana   = cardRange(2, 21)
	cupsPips      = cardRange(23, 32)
	pentaclesPips = cardRange(37, 46)
	swordsPips    = cardRange(51, 60)
	wandsPips     = cardRange(65, 74)
	courtCards    = append(append(append(
		cardRange(33, 36), cardRange(47, 50)...), cardRange(61, 64)...), cardRange(75, 78)...)
)

// deckName says which part of the deck a position draws from, or "" for all.
func (d PositionDef) deckName() string {
	if len(d.Draw) == 0 {
		return ""
	}
	for name, part := range map[string][]int{"Major Arcana": majorArcana, "Court Cards": courtCards,
		"Pentacles": pentaclesPips, "Swords": swordsPips, "Cups": cupsPips, "Wands": wandsPips} {
		if slices.Equal(d.Draw, part) {
			return name
		}
	}
	return ""
}

// Spread is a named layout. Freeform and explore modes use no spread at all.
type Spread struct {
	Key       string
	Title     string
	Blurb     string
	Positions []PositionDef
	Summarize bool // print a plain-text recap under the tableau grid
}

func (s *Spread) Len() int {
	if s == nil {
		return 0
	}
	return len(s.Positions)
}

// celticSpread is the ten card Celtic cross, the layout the bash version drew.
var celticSpread = &Spread{
	Key:       "celtic",
	Title:     "Celtic cross",
	Blurb:     "ten cards, the full spread",
	Summarize: true,
	Positions: []PositionDef{
		{
			Name:    "Card 1: The Present or The Self",
			Meaning: "The Present or The Self - This position illustrates the present circumstances and ongoing events. It can also paint a picture of your current mental state and provide a glimpse of you identity at the present moment.",
		},
		{
			Name:    "Card 2: The Problem",
			Meaning: "The Problem - This card symbolizes the hurdles that you are grappling with, issues which need resolving to move ahead.",
		},
		{
			Name:    "Card 3: The Past",
			Meaning: "The Past - This position gives an insight into past occurrences and their contribution to the contemporary situation. It offers clues about the past influencers that steered the present conditions.",
		},
		{
			Name:    "Card 4: The Future",
			Meaning: "The Future - This card predicts possible developments, assuming the status quo. These are generally short-term predictions and do not depict an ultimate conclusion.",
		},
		{
			Name:    "Card 5: Conscious",
			Meaning: "Conscious - This card scrutinizes what has your attention and where your thoughts lie. It could signify your objectives and wishes concerning this circumstance, as well as your expectations.",
		},
		{
			Name:    "Card 6: Unconscious",
			Meaning: "Unconscious - This card reveals the concealed underlying causes of the situation; the emotions, principles and values that the querent might still be clueless about. This card can sometimes be unexpected and signify a hidden determinant.",
		},
		{
			Name:    "Card 7: Your Influence",
			Meaning: "Your Influence - This card can be interpreted in various ways - though overall, it's about how one's self-image can potentially shape outcomes. It asks what convictions about yourself are you carrying? Are you expanding or restricting yourself?",
		},
		{
			Name:    "Card 8: External Influence",
			Meaning: "External Influence - This card portrays the external world and its impact on the situation. It might symbolize the societal and emotional milieu, along with others' perceptions.",
		},
		{
			Name:    "Card 9: Hopes and Fears",
			Meaning: "Hopes and Fears - This is a complex position to decipher, as the card can signify both: clandestine wishes and potential avoidances. It reflects the paradoxical human nature, where what we dread the most might be exactly what we have been yearning for.",
		},
		{
			Name:    "Card 10: Outcome",
			Meaning: "Outcome - This card acts as an aggregate of the preceding cards. With everything considered, what is the probable outcome of the event? If the interpretation here does not suggest a positive result, the remaining cards in the spread can help find an alternative path.",
		},
	},
}

// threeSpread is the three card reading: what the matter shows you, what it
// tells you, and what to take away from it.
var threeSpread = &Spread{
	Key:       "three",
	Title:     "Three card",
	Blurb:     "mirror, oracle, talisman",
	Summarize: true,
	Positions: []PositionDef{
		{
			Name:    "Card 1: The Mirror",
			Meaning: "The Mirror - What the matter reflects back at you: how you are showing up to it, the part of it you have authored yourself, and what you would see if you were looking from outside.",
		},
		{
			Name:    "Card 2: The Oracle",
			Meaning: "The Oracle - What the matter is telling you. The message underneath the circumstances: where this is heading, and what is being asked of you while it does.",
		},
		{
			Name:    "Card 3: The Talisman",
			Meaning: "The Talisman - What to carry out of this. The strength, caution, or charm worth keeping hold of once the situation itself has passed.",
		},
	},
}

const (
	worldbuildingKey   = "worldbuilding"
	worldbuildingTitle = "Worldbuilding spread"
	worldbuildingBlurb = "starters and NPCs over archetypes, conflicts, motivations, goals"

	minPulls = 1
	maxPulls = 3
)

// resolveCount validates a trumps/court cards count for the worldbuilding
// spread: 0 (unset, from a flag never given) defaults to one pull; anything
// else must be within the range on offer.
func resolveCount(n int) (int, error) {
	if n == 0 {
		return minPulls, nil
	}
	if n < minPulls || n > maxPulls {
		return 0, fmt.Errorf("want %d-%d, got %d", minPulls, maxPulls, n)
	}
	return n, nil
}

// worldbuildingSpreadFor builds a worldbuilding spread: trumps Adventure
// Starters off the Major Arcana and courts NPCs off the court cards, either
// side of the fixed Character Archetypes, Conflicts, National Motivations, and
// Goals & World positions. Each of trumps and courts is meant to be 1-3.
func worldbuildingSpreadFor(trumps, courts int) *Spread {
	return worldbuildingOrder(trumps, courts, false)
}

// worldbuildingOrder is that spread with the NPCs dealt last, or straight after
// the starters: the order before Christmas 2026, which saved readings from then
// are still in.
func worldbuildingOrder(trumps, courts int, npcsSecond bool) *Spread {
	type slot struct {
		label, meaning string
		draw           []int
	}
	var slots []slot
	for i := 1; i <= trumps; i++ {
		label := "Adventure Starter"
		if trumps > 1 {
			label = fmt.Sprintf("Adventure Starter (%d of %d)", i, trumps)
		}
		slots = append(slots, slot{label,
			"Drawn from the Major Arcana. Each trump names a quest seed: the force or event setting this adventure in motion, from a rogue mage reshaping reality to the dead rising to settle unfinished business.",
			majorArcana})
	}
	var npcs []slot
	for i := 1; i <= courts; i++ {
		label := "NPC"
		if courts > 1 {
			label = fmt.Sprintf("NPC (%d of %d)", i, courts)
		}
		npcs = append(npcs, slot{label,
			"Drawn from the court cards, Page through King across all four suits. A specific person in the world: an ally, rival, mentor, or enemy, whose suit colors their domain and whose reversal turns them adversarial.",
			courtCards})
	}
	if npcsSecond {
		slots = append(slots, npcs...)
	}
	slots = append(slots,
		slot{"Character Archetypes",
			"Drawn from the Pentacles, Ace through Ten. A grounded character and the setting around them: who they are in the world, and the place - crossroads, stronghold, archive, estate - where they are found.",
			pentaclesPips},
		slot{"Conflicts",
			"Drawn from the Swords, Ace through Ten. The external struggle in play: a rivalry, a betrayal, a war, a theft - whatever is pulling the party into strife.",
			swordsPips},
		slot{"National Motivations",
			"Drawn from the Cups, Ace through Ten. What drives the peoples and powers of this world from within: the longing, grief, or craving underneath their choices.",
			cupsPips},
		slot{"Goals & World",
			"Drawn from the Wands, Ace through Ten. What is being built, defended, or pursued, and the shape it gives the world around it.",
			wandsPips},
	)
	if !npcsSecond {
		slots = append(slots, npcs...)
	}

	positions := make([]PositionDef, len(slots))
	for i, s := range slots {
		positions[i] = PositionDef{
			Name:    fmt.Sprintf("Card %d: %s", i+1, s.label),
			Meaning: s.label + " - " + s.meaning,
			Draw:    s.draw,
			NoteFor: worldbuildingNote,
		}
	}
	return &Spread{
		Key:       worldbuildingKey,
		Title:     worldbuildingTitle,
		Blurb:     worldbuildingBlurb,
		Positions: positions,
		Summarize: true,
	}
}

// worldbuildingSpreadFromFlags builds a worldbuilding spread from the
// -trumps and -courts flags, validating them along the way.
func worldbuildingSpreadFromFlags(f runFlags) (*Spread, error) {
	trumps, err := resolveCount(f.trumps)
	if err != nil {
		return nil, fmt.Errorf("-trumps: %w", err)
	}
	courts, err := resolveCount(f.courts)
	if err != nil {
		return nil, fmt.Errorf("-courts: %w", err)
	}
	return worldbuildingSpreadFor(trumps, courts), nil
}

// worldbuildingSpread is the default shape offered from the mode menu: one
// Adventure Starter, one NPC. -trumps and -courts (or the prompts chooseMode
// asks) pull more of either, 1-3 each.
var worldbuildingSpread = worldbuildingSpreadFor(minPulls, minPulls)

var spreads = map[string]*Spread{
	celticSpread.Key:        celticSpread,
	threeSpread.Key:         threeSpread,
	worldbuildingSpread.Key: worldbuildingSpread,
}

// spreadOrder is how the spreads are offered, widest first.
var spreadOrder = []*Spread{celticSpread, threeSpread, worldbuildingSpread}
