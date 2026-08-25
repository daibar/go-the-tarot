package main

// This file holds the Tarot Worldbuilding Spread supplement's own
// interpretations, distinct from the general card guide (tarot-notes.md):
// a quest hook for a trump, an archetype/conflict/motivation/goal for a pip,
// or an NPC sketch, upright or reversed, for a court card.

// worldbuildingMajor is a trump's adventure-starter entry: the premise
// setting the scene, and the quest it hands the party.
type worldbuildingMajor struct{ Premise, Quest string }

// worldbuildingMajors covers The Magician through Judgement. The supplement
// maps the trumps to a d20 roll, so it leaves out The Fool and The World;
// majorArcana (spread.go) is restricted to this same 20-card range so every
// Adventure Starter draw has an entry here.
var worldbuildingMajors = map[string]worldbuildingMajor{
	"The Magician": {
		"Rogue mages reshape reality at whim with experimental magic.",
		"Track down a renegade wizard whose spells are wreaking havoc. Pull a court card to know who has assigned you this quest.",
	},
	"The High Priestess": {
		"Secret cult controls forbidden knowledge.",
		"Infiltrate a hidden temple to steal or destroy a dangerous artifact.",
	},
	"The Empress": {
		"Wild magic forests are threatening civilization.",
		"Escort settlers to a druidic glade and convince a druid to provide help to the town.",
	},
	"The Emperor": {
		"An expanding empire is enforcing harsh law through military occupation.",
		"Smuggle a prisoner out of a heavily guarded city.",
	},
	"The Hierophant": {
		"A powerful religious order (or cult) has risen to power.",
		"Rescue a dissenter who is in jail and restore them to power in the order.",
	},
	"The Lovers": {
		"Two siblings from the ruling family are jostling for power.",
		"Align yourself with one of them and help establish their authority.",
	},
	"The Chariot": {
		"A war hero has returned undefeated but his victories seem supernatural and possibly threatening as a result.",
		"Uncover the force ensuring his triumph - is it good or evil? If evil, find out what it wants and decide whether to give it.",
	},
	"Strength": {
		"Monstrous beast(s) terrorize the wilderness and do so by charming the people.",
		"Find and kill the beast(s) or discover their magical power over people and destroy it.",
	},
	"The Hermit": {
		"A reclusive sage holds the secrets to protecting the village from impending danger.",
		"Find him and extract enough information to save the town.",
	},
	"Wheel of Fortune": {
		"Over time, the land prospers and suffers with increasing chaos.",
		"Find the magic artifact or power causing these wild fluctuations of fortune and tame it.",
	},
	"Justice": {
		"People are being struck down by a self-appointed judge from the depths below the castle.",
		"Enter the dungeons, find the person issuing the decrees and stop them.",
	},
	"The Hanged Man": {
		"A mysterious figure appears on a mountaintop, seemingly suspended in midair. A quiet descends on the land.",
		"Determine who sent this icon and what it is for.",
	},
	"Death": {
		"In the bowels of a necrotic dungeon, a rotting monster is slowly regenerating itself.",
		"Stop it.",
	},
	"Temperance": {
		"A mystical being maintains harmony in the land but something threatens it.",
		"Find and destroy the source of the threat.",
	},
	"The Devil": {
		"A powerful figure will grant any wish but binds souls in unseen ways.",
		"Destroy this agent of the underworld and free people from deals with the devil.",
	},
	"The Tower": {
		"A great tower collapses in the North, revealing monstrous secrets.",
		"Explore the ruins and stop whatever was sealed below it from spreading chaos.",
	},
	"The Star": {
		"A fallen star grants hope but also attracts dangerous forces of evil who seek to control it, destroying innocents in the way.",
		"Protect the star and harness its power before others claim it.",
	},
	"The Moon": {
		"Strange illusions and transformation plague a region under constant moonlight.",
		"Restore the natural order of day and night to the land.",
	},
	"The Sun": {
		"Radiance brings joy but blinds people to a creeping danger.",
		"Discover and root out the danger.",
	},
	"Judgement": {
		"The dead begin to rise to settle unfinished business.",
		"Confront the zombie hoard, and help the spirits find closure.",
	},
}

// worldbuildingPips covers the Pentacles (character archetypes), Swords
// (conflicts), Cups (internal motivations/goals), and Wands (goals), Ace
// through Ten.
var worldbuildingPips = map[string]string{
	"Ace of Pentacles":   "A novice, heir, or young wanderer. An opportunity for riches. Questing will yield prosperity and growth.",
	"Two of Pentacles":   "The juggler of different paths. A merchant or vagabond perhaps at a crossroads or place of transition (docks, entrance to another world such as a dungeon); a character who will be challenged with maintaining balance between competing demands. Survival will depend on flexibility. A character with high AGI stat.",
	"Three of Pentacles": "A skilled apprentice working with a mentor; a youth in search of mentorships.",
	"Four of Pentacles":  "The Keeper of the Hoard. A guarded ruler, or a guard to a ruler, likely in a fortified city, vault, or stronghold.",
	"Five of Pentacles":  "Outcasts, injured companions, or those fallen from fortune - or perhaps encountering some in need. Location of a desolate street or ruined temple or storm-beaten wilderness.",
	"Six of Pentacles":   "Patron, benefactor, noble or, perhaps you are the one in need. Setting could be a marketplace, court, or communal gathering place; power dynamics are in play in this world.",
	"Seven of Pentacles": "A farmer, alchemist, tradesperson, or planner assessing progress; setting could be farmland or anywhere that long-term building and growth is taking place.",
	"Eight of Pentacles": "A craftsperson, monk or scholar devoted to mastery and measured study and discipline. Setting could be quiet workshop, library, or archive. Discipline and repetition will lead to success. Growth through focused effort. Fortitude may be a high value.",
	"Nine of Pentacles":  "An independent noble, seasoned adventurer, or refined magician. Setting is a private estate, cultivated sanctuary of some sort, or a vineyard. This person has already achieved success through their own efforts.",
	"Ten of Pentacles":   "A family founder, a keeper of legacy, or one who has built a castle or ancestral home. Wealth and tradition have been established.",

	"Ace of Swords":   "A discovery or revelation exposes a hidden enemy - the truth, revealing it will cause chaos.",
	"Two of Swords":   "Rival factions stand at the brink of war. You/your party is in the middle - perhaps serving as diplomatic go-betweens or are just caught in the middle. You don't have to know what's going on.",
	"Three of Swords": "A powerful alliance has been broken by a betrayal, leaving the region in chaos.",
	"Four of Swords":  "The recent death of a beloved warrior has left a void in leadership. There may be struggles among those vying for power.",
	"Five of Swords":  "You/your party has been recently defeated in battle, humbled, but not without some losses.",
	"Six of Swords":   "Refugees flee and seek safe passage. You may help them find sanctuary or ignore them but either way you will be impacted.",
	"Seven of Swords": "A theft abounds! Something has been stolen from one of your belongings, you may or may not know it, or what it was.",
	"Eight of Swords": "Someone near to you (or you) has been captured and imprisoned!",
	"Nine of Swords":  "A curse spreads through the land, leaving you/your party driven toward madness.",
	"Ten of Swords":   "A sudden and devastating defeat or betrayal is at hand. You/your party faces a painful ending that leaves you vulnerable and exposed, forced to recover from rock bottom.",

	"Ace of Cups":   "This character seeks emotional fulfillment - belonging, spiritual awakening, after emptiness or loss.",
	"Two of Cups":   "This character craves connection with another - any sort of bond (can be through business, friendship, love, etc.).",
	"Three of Cups": "This character craves membership in a community.",
	"Four of Cups":  "This character struggles with isolation and separation and disillusionment.",
	"Five of Cups":  "This character is haunted by grief over past loss, and may be motivated by revenge.",
	"Six of Cups":   "This character longs for simpler times, old relationships, or a past version of themselves.",
	"Seven of Cups": "Overwhelmed by possibilities, this character struggles to commit to any one thing.",
	"Eight of Cups": "This character abandons what they once had to go on a quest for inner meaning.",
	"Nine of Cups":  "This character pursues satisfaction and comfort above all.",
	"Ten of Cups":   "This character is at the brink of getting all they've ever wanted, but does something stand in the way?",

	"Ace of Wands":   "A spark of something new, to create something from nothing.",
	"Two of Wands":   "Personal expansion. Explore. Chart the uncharted territories.",
	"Three of Wands": "Launch and oversee growth. Found a village or colony, then protect it.",
	"Four of Wands":  "Build a place of celebration; make a sacred site that is hallowed.",
	"Five of Wands":  "Compete and prove dominance. Outmatch a rival; vie for resources in a contested place.",
	"Six of Wands":   "Achieve victory that is widely acknowledged. Defeat a nemesis and return in triumph, earning reputation and rewards.",
	"Seven of Wands": "Defend what they have created/built. Hold ground against challengers; take what they have claimed and protect it.",
	"Eight of Wands": "Deliver urgent messages, deploy forces quickly.",
	"Nine of Wands":  "Endure and fortify; survive; push through exhaustion.",
	"Ten of Wands":   "Assume burdens of others, be the one everyone relies on; take responsibility for a massive undertaking.",
}

// worldbuildingCourt is a court card's NPC sketch, upright and reversed.
type worldbuildingCourt struct{ Upright, Reversed string }

// worldbuildingCourts covers all sixteen court cards, Page through King
// across the four suits.
var worldbuildingCourts = map[string]worldbuildingCourt{
	"Page of Pentacles": {
		"A young herbalist, squire, or scholar of practical magic. Often encountered in libraries, gardens, village workshops. May bring news of a quest or opportunity involving a tangible reward.",
		"Someone who may waste your time, steal your resources, lead you astray.",
	},
	"Knight of Pentacles": {
		"A steadfast guard and protector. Often encountered on roads and border areas, farmlands, or outposts. Reliable and potentially a solid ally (but must be paid).",
		"A stubborn, resistant NPC methodically blocking your progress to any goal, especially those involving material rewards.",
	},
	"Queen of Pentacles": {
		"A matron or noblewoman, often associated with earth/nature. Often found in fertile estates, sanctuaries, and forest groves. In a positive role, offering sanctuary, guidance, resources, shelter, and aid.",
		"Possessive royal captor who may instruct others to imprison you/your party.",
	},
	"King of Pentacles": {
		"A wealthy ruler, guild master, patron, or merchant lord. Often encountered in thriving cities, treasuries, guilds, wealthy estates, and trade-oriented port towns. May be generous with resources and guidance.",
		"Greedy, corrupt leader who will seek to control you/your party.",
	},
	"Page of Swords": {
		"A spy, messenger, go-between. May be found in towers, libraries, wandering shadowy streets looking for information. Can be bought for the right price. Can bring vital information and accurate warning.",
		"Trickster, intrusive, may spread misinformation and unnecessarily complicate things.",
	},
	"Knight of Swords": {
		"A relentless warrior. May be a savior in war-torn lands, may signal respite from strife, cuts through indecision with action.",
		"Aggressive, will attack without reason, chaotic.",
	},
	"Queen of Swords": {
		"A sharp-minded ruler, judge, or strategist. Perceptive, will be welcoming to those of clear mind and honest thought. May rule over an icy citadel.",
		"A bitter and harsh critic full of judgment.",
	},
	"King of Swords": {
		"A master tactician who may also be a lawgiver, symbolizing order and rationality, often found in places of power. Rules with a logical mind and enforces law and truth and order. May be the source of deep wisdom and guidance.",
		"A tyrannical, calculating person in power who uses intellect to dominate or deceive. Watch out around him because he will get you one way or the other!",
	},
	"Page of Cups": {
		"Mystic youth, bard, sorcerer-in-training. May be found anywhere but especially on the borders of magical places. The page is imaginative, kind, giving of low-level spells and advice, perhaps the bearer of unexpected messages.",
		"Someone for whom deceit is a game, untrustworthy person who will take from you and not give it a second thought.",
	},
	"Knight of Cups": {
		"Romantic knight in the traditional sense; someone just back from a quest; maybe found anywhere but especially in kingdoms, entrances of cities and villages; idealistic and offers alliances and quests; a good hireling or guide.",
		"Manipulative knight who offers promises they can't keep, won't keep, and will lead you astray.",
	},
	"Queen of Cups": {
		"A healer, psychic, or spiritual guide. Found often by sacred pools or places of magic, hidden sanctuaries or moonlit groves. May be the sign of magic yet to come. She is compassionate, and intuitive; can offer deep emotional or mystical guidance.",
		"Emotionally unstable, secretive, may set traps and mislead through subtle distortion.",
	},
	"King of Cups": {
		"A calm ruler, elder sage or wizard, often found in magical towers, coastal cities, courts. He is wise and balanced and resolver of conflict. Can signal that a recent conflict has come to a happy ending.",
		"Exploiter of others without batting an eye.",
	},
	"Page of Wands": {
		"A young adventurer, full of promise. Encountered in taverns or signaling you will travel to wild frontiers, deserts, and unexplored lands. The page is curious, enthusiastic and brings many rumors (or news?) of new quests and discoveries.",
		"You have met someone who has already led you astray, chasing a false rumor or some such.",
	},
	"Knight of Wands": {
		"A bold warrior, thrill-seeking companion or potential ally who is courageous and charismatic. Often encountered at or near sites of battle, war camps, major routes between major cities or outposts.",
		"A hot-headed NPC who leaves destruction in his wake and may be aggressive for no reason.",
	},
	"Queen of Wands": {
		"Charismatic leader, may be a queen, a witch, or muse. May be found leading nomadic or druidic peoples, at courts of artists, or anywhere there are complicated rites of emotion or creativity. She is magnetic, and if you charm her, she may lead you to greatness.",
		"A jealous, captivating, and manipulative and domineering person in control. You may be detained by her just on her whim.",
	},
	"King of Wands": {
		"A visionary leader - one with quiet confidence. Ruler of an expansive empire, he is strategic and fiery and command powerful groups, including you. May offer refuge and help.",
		"Overbearing tyrant who is impulsive and fiery who may decide on a whim to hurt you and yours.",
	},
}

// worldbuildingNote looks up a card's worldbuilding-specific interpretation:
// short is a one-line hook for the tableau summary, long is the fuller
// passage shown on the card's own page. Both are "" for a card the spread
// never draws.
func worldbuildingNote(name string, reversed bool) (short, long string) {
	if court, ok := worldbuildingCourts[name]; ok {
		text := court.Upright
		if reversed {
			text = court.Reversed
		}
		return firstSentence(text), text
	}
	if major, ok := worldbuildingMajors[name]; ok {
		return "Quest: " + major.Quest, major.Premise + " Quest: " + major.Quest
	}
	if pip, ok := worldbuildingPips[name]; ok {
		return firstSentence(pip), pip
	}
	return "", ""
}
