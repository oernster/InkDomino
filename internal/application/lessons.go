package application

import (
	"fmt"
	"strings"

	"inkdomino/internal/domain/deal"
	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// example is a deal played by the rules as far as a page needs it, so that no page shows a position that cannot be
// (FR-160).
type example struct {
	rules, bone, plays string
	hands              []string
	leader             int
}

// The deals the pages are drawn from.
var (
	middle = example{rules: "draw-pagat-1", hands: []string{"0-2 0-5 0-6 1-5 2-2 4-5 4-6", "1-3 2-3 2-4 2-6 3-6 5-6 6-6"},
		bone:  "0-0 0-4 0-3 3-4 1-4 1-1 3-5 1-6 4-4 0-1 1-2 2-5 5-5 3-3",
		plays: "lead 4-6, play 2-6 right, play 4-5 left, play 2-4 right, play 1-5 left, play 1-3 left, draw, draw, play 0-4 right, play 3-6 left"}
	stuck = example{rules: "draw-pagat-1", hands: []string{"0-6 1-5 2-3 2-5 2-6 3-3 6-6", "0-5 1-2 1-4 2-2 3-4 3-6 4-4"},
		bone:  "5-5 0-1 5-6 4-6 0-0 3-5 0-2 0-4 2-4 1-6 4-5 0-3 1-3 1-1",
		plays: "lead 1-5, play 0-5 right, play 0-6 right, play 1-4 left, play 2-6 right, play 1-2 right, draw"}
	shut = example{rules: "block-pagat-1", hands: []string{"0-0 1-2 1-3 1-4 2-2", "0-1 0-2 0-5 0-6 2-3", "0-4 3-4 3-6 4-4 5-5"},
		plays: "lead 1-4, play 0-1 left, play 3-4 right, play 1-3 right, play 0-5 left, play 5-5 left, play 1-2 right, play 0-2 right, play 0-4 right, pass, pass, play 4-4 right"}
	fives = example{rules: "fives-pagat-1", hands: []string{"0-6 1-2 1-3 1-4 3-5 3-6 4-4 4-6 5-5", "0-4 0-5 1-1 1-5 2-3 2-5 2-6 3-4 5-6"},
		bone:  "1-6 0-0 4-5 0-1 0-2 6-6 3-3 0-3 2-4 2-2",
		plays: "lead 1-4, play 1-1 left, play 4-4 right, play 3-4 right, play 1-2 left, play 1-5 up, play 5-5 up"}
	threes = example{rules: "threes-pagat-1", hands: []string{"0-0 0-5 3-3 2-2 4-4 4-5 4-6", "0-4 0-6 1-4 1-5 3-5 3-6 6-6"},
		bone:  "1-6 0-2 3-4 1-3 2-4 2-5 5-6 0-3 0-1 2-6 5-5 2-3 1-1 1-2",
		plays: "lead 4-6, play 0-4 left, play 0-0 left, play 6-6 right, play 0-5 left, play 3-5 left, play 3-3 left"}
	partnered = example{rules: "latin-pagat-1", leader: 1,
		hands: []string{"0-5 1-3 1-4 2-2 3-4 4-4 5-6", "0-0 0-1 0-6 1-1 1-6 2-3 2-6", "0-2 2-4 2-5 3-3 3-6 4-5 4-6", "0-3 0-4 1-2 1-5 3-5 5-5 6-6"},
		plays: "lead 1-1, pass, play 1-5 left, play 1-4 right, pass, play 4-5 left, play 0-4 left, play 0-5 left, pass, play 2-5 left, play 1-2 left, play 4-4 right, " +
			"play 0-1 left, play 0-2 left, pass, play 2-2 left, play 2-6 left, play 4-6 left, pass, play 3-4 left, play 2-3 left, play 2-4 left"}
	blank   = example{rules: "block-pagat-1", hands: []string{"0-3 0-5 1-1", "0-0 2-2"}, plays: "lead 0-3, play 0-0 left, play 0-5 left"}
	doubles = example{rules: "block-pagat-1", hands: []string{"2-4 1-4 0-0", "4-4 2-2"}, plays: "lead 2-4, play 4-4 right, play 1-4 right"}
	twoEnds = example{rules: "block-pagat-1", hands: []string{"1-3 3-5 0-0", "1-5 2-2"}, plays: "lead 1-3, play 1-5 left"}
	nothing = example{rules: "block-pagat-1", hands: []string{"1-3 0-6 1-2 2-4", "1-5 2-2"}, plays: "lead 1-3, play 1-5 left"}
	begun   = example{rules: "draw-pagat-1", hands: []string{"0-1 2-6 3-5 4-4 5-5 0-6 2-3", "1-6 1-1 0-2 3-4 5-6 0-4 1-4"},
		bone: "0-0 0-3 0-5 1-2 1-3 1-5 2-2 2-4 2-5 3-3 3-6 4-5 4-6 6-6", plays: "lead 2-6"}
)

// played is the deal of an example as its last action left it, with whether every action was allowed.
func (e example) played() (deal.Deal, bool) {
	r, _ := rules.ByID(e.rules)
	var hands []tiles.Hand
	for _, h := range e.hands {
		hands = append(hands, tiles.Holding(some(h)...))
	}
	d, sound := deal.New(r, hands, some(e.bone), e.leader), true
	for _, text := range strings.Split(e.plays, ", ") {
		a, err := rules.Read(text)
		allowed := false
		for _, can := range d.Legal(nil) {
			allowed = allowed || can == a
		}
		if sound = sound && err == nil && allowed; allowed {
			d.Play(a)
		}
	}
	return d, sound
}

// some are the tiles of a list of them.
func some(of string) (out []tiles.Tile) {
	for _, word := range strings.Fields(of) {
		t, _ := tiles.Read(word)
		out = append(out, t)
	}
	return out
}

// Lesson is a page of how to play. Its picture is the whole set, else a line with whatever is chosen, held or
// face down below it.
type Lesson struct {
	Title, Says, Under string
	Whole              bool
	Line               line.Line
	Chosen             tiles.Tile
	Places             []Place
	Hand               []tiles.Tile
	Backs              int
	// Curtain has the button over the backs that lifts it.
	Curtain bool
}

// both are the places at the two ends of a line.
var both = []Place{{End: line.Left, Number: 1}, {End: line.Right, Number: 2}}

// rulesFrom is the page the first of the five games is on.
const rulesFrom = 8

// lessonOf is the page of a game's rules, by its place among the five.
func lessonOf(game int) int { return rulesFrom + game }

// lessons are the pages in their order (FR-160 to FR-163). Each number in a sentence about a drawn line is worked
// out from that line.
var lessons = []func() Lesson{
	func() Lesson {
		return Lesson{Title: "The tiles", Whole: true,
			Says:  "A set has 28 tiles. Each half shows 0 to 6 pips, the dots; a half with none counts 0. Every pair of numbers is there once.",
			Under: "The first tile of each row is a double: the same number on both halves. A tile is named by its numbers: the 2-5 is the same tile as the 5-2."}
	},
	func() Lesson {
		d, _ := middle.played()
		return Lesson{Title: "A turn", Line: d.Line, Chosen: tiles.Of(0, 6), Places: both,
			Says: "Tap a tile of yours, then a numbered place, then Play. A tile goes on where its number is the same as the open end beside it.",
			Under: "Until you tap Play nothing is played: Take it up puts the tile back in your hand. A double lies across the line. " +
				"The line turns at the edge of the table; that changes nothing in the game."}
	},
	func() Lesson {
		d, _ := blank.played()
		return Lesson{Title: "A blank", Line: d.Line,
			Says:  "A half without pips is a blank. It is a number like the others and counts 0.",
			Under: "A blank goes beside a blank, as a 5 goes beside a 5. It stands for no other number: nothing in the set does. Seven tiles have a blank; the 0-0 has two."}
	},
	func() Lesson {
		d, _ := doubles.played()
		return Lesson{Title: "A double", Line: d.Line,
			Says:  "A tile with the same number on both halves is a double. It lies across the line, so it is seen at once.",
			Under: "Close to the edge of the table a double may lie along the line; that means nothing. After a double the number stays what it was: here a 4 follows the 4-4. There are seven doubles, 0-0 to 6-6."}
	},
	func() Lesson {
		d, _ := twoEnds.played()
		return Lesson{Title: "An open end", Line: d.Line, Chosen: tiles.Of(3, 5), Places: both,
			Says: "An open end is a place where the next tile may go. A line has two of them. Here " + ends(d.Line) + ".",
			Under: "The 3-5 fits at both, so its two places are numbered. Which one you take decides what is left open: at place 1 a 3, at place 2 a 5. " +
				"The numbers at the ends stand beside the board."}
	},
	func() Lesson {
		d, _ := nothing.played()
		return Lesson{Title: "To pass", Line: d.Line, Hand: d.Hands[0].Tiles(),
			Says:  "A player with no tile that fits passes: they play nothing and the next one is to play. Here " + ends(d.Line) + " and none of the tiles below has either.",
			Under: "Pass is on the page only when the rules allow it. Everybody sees that you passed, so they know what you do not have. Where there is a boneyard you draw first."}
	},
	func() Lesson {
		d, _ := begun.played()
		return Lesson{Title: "The boneyard", Line: d.Line, Backs: d.Boneyard(),
			Says:  "The tiles nobody was dealt lie face down: the boneyard. In Draw, All Fives and All Threes a player who cannot play draws from it.",
			Under: "Draw takes one tile; the page says how many may still be drawn. Its order was fixed when the tiles were shuffled, so nobody's choice changes what comes next. The others are told that you drew, never what."}
	},
	func() Lesson {
		nine := fives
		nine.plays += ", play 0-5 up, play 1-3 down"
		d, _ := nine.played()
		return Lesson{Title: "The spinner", Line: d.Line,
			Says: "In All Fives the first double played is the spinner, here the 1-1. Tiles may go on all four of its sides, the two long sides first.",
			Under: "So the line grows into a cross with up to four open ends. Its two short ends open once both long sides have a tile. " +
				"No later double does this. The other four games have no spinner."}
	},
	func() Lesson {
		d, _ := shut.played()
		p := d.Pips()
		return Lesson{Title: "Block", Line: d.Line,
			Says: "Two players take 7 tiles each, three or four take 5. Play a tile that fits; pass only if none does. The deal ends when one player has no tiles left or nobody can play.",
			Under: fmt.Sprintf("The fewest pips left wins and scores the others' pips less their own. Here three players are blocked with %d, %d and %d pips: %s. "+
				"If the lowest is shared, then nobody scores. Two play to 100, three or four to 61. ", p[0], p[1], p[2], d.Rules.Counted(d.Out(), p).Sum) + ownOut}
	},
	func() Lesson {
		d, _ := stuck.played()
		return Lesson{Title: "Draw", Line: d.Line, Backs: d.Boneyard(),
			Says: "As Block, with a boneyard: the tiles left over, face down. When nothing fits you draw until something does. You may also draw when you could play. Two or three players take 7 tiles, four take 6.",
			Under: "The last two tiles are never drawn. Once only they are left, a player with nothing to play passes. The count is that of Block. " +
				"If a player draws, that tells you little; if they pass, they had nothing that fits. " + ownOut}
	},
	func() Lesson {
		d, _ := fives.played()
		return Lesson{Title: "All Fives", Line: d.Line,
			Says: "After every tile the open ends are added up. If the sum is 5, 10, 15 or any more fives, then you score it at once. Here: " + adding(d.Line) + ". A double at an end counts both halves.",
			Under: "The first double, here the 1-1, is the spinner. Two players take 9 tiles, three 7, four 5. When nothing fits, draw until something does. " +
				"Going out scores the others' pips to the nearest five; so do the fewest pips in a blocked deal. Two play to 250, more to 200. " +
				"This app's own rule, where the source is silent: if two of three share the fewest pips, then each scores half, brought down to a five; if all three do, then nobody scores."}
	},
	func() Lesson {
		d, _ := threes.played()
		return Lesson{Title: "All Threes", Line: d.Line,
			Says: "One line. After every tile its two ends are added up; each three in the sum scores 1 point, so 3 scores 1, 6 scores 2 and 18 scores 6. A double at an end counts both halves.",
			Under: fmt.Sprintf("Here the ends are %s: %d points. Whoever plays their last tile scores 1 more. Two players take 7 tiles, more take 5. When nothing fits, draw until something does. "+
				"Three rules are this app's own, for the source leaves them open: the match goes to 61, a blocked deal scores nothing and tiles left cost nothing. A sum of 0 scores nothing either.", adding(d.Line), d.Rules.Scores(d.Line.Total()))}
	},
	func() Lesson {
		d, _ := partnered.played()
		p := d.Pips()
		return Lesson{Title: "Partnership", Line: d.Line,
			Says: "Four players, two teams: seats 1 and 3 against seats 2 and 4. All 28 tiles are dealt, 7 each. Play if you can, else pass. Partners tell each other nothing.",
			Under: fmt.Sprintf("The deal ends when a player has no tiles left or nobody can play. The team that went out scores all the pips left with the other team; if nobody can play, then the team with fewer pips does. "+
				"Here all seven fours are played: blocked. Team 1 has %d pips, Team 2 has %d, so Team 1 scores %d. The match goes to 100.", p[0]+p[2], p[1]+p[3], d.Rules.Pays(d.Out(), p)[0])}
	},
	func() Lesson {
		d, _ := middle.played()
		return Lesson{Title: "Passing the tablet", Line: d.Line, Backs: d.Hands[0].Len(), Curtain: true,
			Says:  "One tablet serves everyone. After each turn the hand is covered and the page names who is next. Hand the tablet over; only then does that player tap " + Show + ".",
			Under: "The board, the scores and how many tiles each player holds are always in view. A hand left alone for a minute is covered again. With one person and the computer nothing needs covering; you can ask for it when a match is set up."}
	},
	func() Lesson {
		d, _ := begun.played()
		return Lesson{Title: "Is it fair?", Line: d.Line, Backs: d.Boneyard(),
			Says: "The tiles are shuffled evenly from a number of the tablet's own chance, drawn once for each match. Nothing else goes into it: no name, no score, no level.",
			Under: "The computer is given its own tiles and what everybody at the table has seen, nothing more. It has no other way to the hidden tiles. " +
				"The curtain covers a hand on the page. What a careful eye can still make out on the panel after it was not measured. " +
				"The match is kept in a file on this tablet: whoever opens that file can work out every hand."}
	},
	func() Lesson {
		d, _ := partnered.played()
		return Lesson{Title: "Whose rules?", Line: d.Line,
			Says: "All five games are played as the card and tile game pages of Pagat describe them: www.pagat.com. Dominoes has no one book of rules, so others play otherwise.",
			Under: "In All Fives you may meet three differences: 7 or 5 tiles for two players where these pages have 9, a boneyard whose last one or two tiles stay and a game without a spinner. " +
				"Where the pages leave something open this app decides and its page of that game says so. Agree before you play."}
	},
}

// ownOut is the rule of Block and Draw their source does not settle (B13).
const ownOut = "This app's own rule, where the source is silent: whoever plays every tile wins the deal, even if another has only the 0-0 left."

// Lessons is how many pages there are.
var Lessons = len(lessons)

// Lesson is the page of how to play that shows. Back is whether it was opened from a match or from the seats, so that
// the way back is offered.
func (t *Desk) Lesson() (l Lesson, at int, back bool) {
	return lessons[t.S.Told](), t.S.Told, t.back != 0
}
