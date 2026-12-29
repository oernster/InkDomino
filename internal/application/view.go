package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"

	"inkdomino/internal/domain/line"
	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// Kind is which of the pages of a match shows.
type Kind int

const (
	Playing  Kind = iota
	Standing      // paused, with the board covered as well
	Leaving       // the question whether to give it up
	Counting      // the count of a deal that is over
	Ending        // the result
)

// Kind is which it is now.
func (t *Desk) Kind() Kind {
	g := t.Sit.Game()
	switch {
	case g.Paused:
		return Standing
	case t.Ask == GivingUp:
		return Leaving
	case t.Ask != gamedesk.Nothing:
		return Playing
	case t.counted || !g.Over() && t.match.DealOver():
		return Counting
	case g.Over():
		return Ending
	}
	return Playing
}

// Plate is a player beside the board with two short lines. Short is the first where there is little room.
type Plate struct {
	Name             ink.Words
	Lines            [2]string
	Short            string
	Turn             bool
	Tag, Clock, Plus string
}

// Place is where the tile chosen may go, with its number where there are several.
type Place struct {
	End    line.End
	Number int
}

// Hand is what lies in the place of a hand. Tiles are faces: they are there only while the hand may be seen.
type Hand struct {
	Tiles []tiles.Tile
	Backs int
	// Up is the tile chosen and New the one just drawn.
	Up, New tiles.Hand
	// Live is whether the tiles answer a tap.
	Live bool
	// Title is said on the curtain, above the button that lifts it; Note are lines on it that need no button.
	Title string
	Note  []string
}

// Table is the page of a match that goes on. It holds no face of a covered hand, so nothing drawn from it can.
type Table struct {
	Title, Info, Said, Key, Ends string
	Plates                       []Plate
	Line                         line.Line
	// Chosen is the tile that goes to one of Places. Placed says that it lies on the only one, not yet played.
	Chosen tiles.Tile
	Places []Place
	Placed bool
	// Tried are the tiles of the line that were only tried; while there are any the last tile has no mark.
	Tried   tiles.Hand
	Hand    Hand
	Buttons []gamedesk.Button
	Tools   []gamedesk.Act
}

// About is a match in a line: its game, how far it is and what it is played to.
func (t *Desk) About(g Game) string {
	m := t.read.of(g)
	out := fmt.Sprintf("%s, deal %d, to %d", m.Rules().Name, m.Deal(), g.Set.Target)
	if g.Rated {
		out += ", rated"
	}
	return out
}

// Table is that page.
func (t *Desk) Table() Table {
	turn := t.match.Turn()
	v := Table{Title: Name, Info: t.About(t.Sit.Game()), Line: t.match.Line(), Tools: []gamedesk.Act{gamedesk.GoHome}}
	switch {
	case t.Ask != gamedesk.Nothing:
		t.asking(&v)
	case t.S.Page == gamedesk.Trying:
		t.trying(&v)
	case !t.person(turn):
		t.choosing(&v)
	case !t.open():
		t.covered(&v)
	default:
		t.choosesTile(&v)
	}
	for seat := range t.match.Setting.Seats {
		v.Plates = append(v.Plates, t.plate(seat))
	}
	v.Ends = openEnds(t.match, v.Line)
	v.Key = t.key(&v)
	return v
}

// plate is a player with what everybody may know: the points and how many tiles they hold (FR-085).
func (t *Desk) plate(seat int) Plate {
	g, r := t.Sit.Game(), t.match.Rules()
	side := r.Side(seat, len(g.Seats))
	points := t.match.Scores()[side]
	p := Plate{Name: t.sitter(g, seat), Lines: [2]string{many(points, "point"), many(t.match.Hands()[seat].Len()-t.triedBy(seat), "tile")}}
	if p.Short = p.Lines[0]; r.Teams {
		p.Short = fmt.Sprintf("%s: %d", teamName(side), points)
		p.Lines[0] = teamName(side) + ": " + p.Lines[0]
	}
	if g.Clock.Timed() {
		left, _ := g.Clock.Parts(t.Sit.Left(seat))
		p.Clock = gameclock.Shown(left)
	}
	p.Tag = "to play"
	who := t.match.Turn()
	switch {
	case len(t.asked) > 0:
		who, p.Tag = t.asked[0], "to answer"
	case t.S.Page == gamedesk.Trying:
		p.Tag = "trying" // whoever is to play tries for everybody
	}
	if p.Turn = seat == who; !p.Turn {
		p.Tag = ""
	}
	if e := t.match.Last(); e.Points > 0 && e.Seat == seat {
		p.Plus = fmt.Sprintf("+%d", e.Points)
	}
	return p
}

// key tells what each mark on the page means (FR-006).
func (t *Desk) key(v *Table) string {
	frame := "Yellow frame"
	if t.Look() == HighContrast {
		frame = "White frame"
	}
	var out []string
	switch {
	case v.Tried != 0:
		out = append(out, "Dashed frame: only tried.")
	case v.Hand.New != 0: // nobody draws before the first tile is led
		out = append(out, frame+"s: the last tile played and the tile just drawn.")
	case v.Line.Len() > 0:
		out = append(out, frame+": the last tile played.")
	}
	if v.Placed {
		out = append(out, "Dashed frame: not played yet.")
	} else if v.Hand.Up != 0 {
		chose := "the tile you chose."
		if t.match.Rules().Unit > 0 { // the sum of the ends leaves less room
			chose = "your tile."
		}
		out = append(out, "Black frame: "+chose)
	}
	if t.S.Page == gamedesk.Trying && t.trier() != t.match.Turn() {
		out = append(out, fmt.Sprintf("Below: the %s you cannot see.", many(len(v.Hand.Tiles), "tile")))
	}
	if len(out) == 1 && v.Hand.New == 0 && t.match.Rules().Unit > 0 && doubled(v.Line) {
		out = append(out, "Doubles count twice.")
	}
	return strings.Join(out, " ")
}

// doubled reports whether an open end counts twice what it shows.
func doubled(l line.Line) bool {
	counts, at := l.Counts(), 0
	for e := range line.Ends {
		if !l.Open(e) || at == len(counts) {
			continue
		}
		if counts[at] > l.Number(e) {
			return true
		}
		at++
	}
	return false
}

// faces are a hand laid out: by number, else what fits first (FR-081).
func (t *Desk) laidOut(h tiles.Hand, l line.Line) []tiles.Tile {
	if !t.s.ByFit {
		return h.Tiles()
	}
	fits := h & l.Fitting()
	return append(fits.Tiles(), (h &^ fits).Tiles()...)
}

// asking is a question with its answers; no hand is in view behind it.
func (t *Desk) asking(v *Table) {
	var shared gamedesk.Table
	turn := t.faces()
	if turn != rules.Nobody {
		v.Hand.Backs = t.match.Hands()[turn].Len()
	}
	if t.Ask == gamedesk.AskBack {
		e := t.mark()
		v.Said = fmt.Sprintf("%s asks to take back the %s. %s, do you agree?", t.start(e.Seat), e.Tile, t.start(turn))
		shared.Answers("Yes, take it back", "No, it stays")
		v.Hand.Note = []string{"Nothing has been drawn or shown since, so it can be asked.", "If you agree, then the match is marked in Games and stays unrated."}
	} else {
		t.Question(&shared)
		v.Said, v.Hand.Note = shared.Said, []string{shared.Beside}
	}
	v.Buttons = shared.Buttons
}

// choosing is the computer's turn: whoever plays it alone may look at their tiles meanwhile (FR-099).
func (t *Desk) choosing(v *Table) {
	g, turn := t.Sit.Game(), t.match.Turn()
	v.Info = fmt.Sprintf("%s, level: %s", t.match.Rules().Name, opponent.Level(g.Seats[turn].Level).Name())
	v.Said = "The computer is choosing."
	v.Hand.Backs = t.match.Hands()[turn].Len()
	switch {
	case t.Failed:
		v.Said, v.Buttons = "The computer's move could not be saved, so it was not made.", []gamedesk.Button{{Label: "Try again", Act: gamedesk.TryAgain, Strong: true}}
	case g.People() == 0:
		v.Said, v.Buttons = t.happened(), []gamedesk.Button{{Label: "Next", Act: NextAction, Strong: true}}
	case !t.private():
		me := slices.IndexFunc(g.Seats, func(s played.Seat) bool { return s.Who != played.Machine })
		v.Said += " You may look at your tiles."
		v.Hand = Hand{Tiles: t.laidOut(t.match.Hands()[me], v.Line)}
	}
	v.Tools = append(v.Tools, gamedesk.Pause, gamedesk.Resign)
}

// covered is the curtain before a person's turn (FR-090). Taking back is offered here too, since whoever has just
// played finds out then.
func (t *Desk) covered(v *Table) {
	g, turn := t.Sit.Game(), t.match.Turn()
	v.Hand.Backs, v.Hand.Title = t.match.Hands()[turn].Len(), t.start(turn)+", the tablet is yours"
	switch says := t.told(); {
	case t.why != "":
		v.Said = t.why
	case g.People() == 1:
		v.Said = says
	default:
		v.Said = says + " Hand the tablet to " + t.name(g, turn) + "."
	}
	if t.canTakeBack() {
		v.Tools = append(v.Tools, gamedesk.TakeBack)
	}
	v.Tools = append(v.Tools, gamedesk.Pause)
}

// told is what happened before a turn, with the sum of the ends where it has just scored.
func (t *Desk) told() string {
	if says := t.scored(); says != "" {
		return says
	}
	return t.happened()
}
