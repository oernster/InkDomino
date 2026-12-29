package application

import (
	"fmt"
	"strconv"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	"inkdomino/internal/domain/domino"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/tiles"
)

// seatName is what a seat is called; in a match in teams its team is said too.
func seatName(at int) string { return fmt.Sprintf("Seat %d", at+1) }

func teamName(side int) string { return fmt.Sprintf("Team %d", side+1) }

// chosen is the game chosen with what is chosen for it.
func (t *Desk) chosen() (*rules.Rules, *Setup) {
	r := rules.All()[t.s.Rules]
	return &r, &t.s.Setups[t.s.Rules]
}

// taken are the seats of a match as it would begin now.
func (s *Setup) taken() []played.Seat { return gamedesk.Taken(s.Seats[:]) }

// alone reports whether one person would play computers and none that no person would play.
func (s *Setup) alone() bool { return people(s.taken()) == 1 }
func (s *Setup) none() bool  { return people(s.taken()) == 0 }

func people(of []played.Seat) int {
	return Game{Start: played.Start[Set]{Seats: of}}.People()
}

// ratable is how many seats a match has that can be rated.
const ratable = 2

// sets answers a tap on the pages before a match.
func (t *Desk) sets(a gamedesk.Act, at int) {
	r, s := t.chosen()
	switch a {
	case ChooseGame:
		if at >= 0 && at < len(t.s.Setups) {
			t.s.Rules, t.S.Page = at, Seating
		}
	case SetTarget:
		s.Target = at
	case SetClock:
		s.Clock = at
	case SetRated:
		s.Rated = at == 1
	case SetWaiting:
		s.Waiting = !s.Waiting
	case SetCurtain:
		s.Curtain = !s.Curtain
	case SetPassing:
		s.Passing = !s.Passing
	case gamedesk.Start:
		if s.stands() != "" {
			return
		}
		of := s.taken()
		set := Set{Setting: domino.Chosen(r, len(of)), Curtain: s.Curtain && s.alone(), Waiting: s.Waiting && clocks[s.Clock].Timed(), Passing: s.Passing}
		set.Target = r.Targets(len(of))[s.Target]
		t.begins(Game{Start: played.Start[Set]{Set: set, Seats: of, Teams: teams(r), Clock: clocks[s.Clock], Rated: s.rated()}})
	}
}

// rated reports whether the match would be; more than two players have no ratings.
func (s *Setup) rated() bool { return s.Rated && len(s.taken()) == ratable }

// stands is why no match can start from what is chosen; empty where one can.
func (s *Setup) stands() string {
	switch {
	case !s.rated():
		return ""
	case s.none():
		return "Computers alone play no rated match. Choose Casual."
	}
	return gamedesk.Unfit(s.taken(), true)
}

// GameView is one of the five games on the page that chooses between them.
type GameView struct {
	Name, What, Who, Target string
	// Tiles are a few to show it with; a face-down one is no tile.
	Tiles []Face
}

// Face is a tile with its first number to the left or above, else its back.
type Face struct {
	First, Second int
	Back          bool
}

// games is what is said of each of the five.
var games = []struct {
	what  string
	tiles []Face
}{
	{"Play what fits, else pass. The fewest pips left wins the deal.", []Face{{2, 5, false}, {5, 5, false}, {5, 0, false}}},
	{"When nothing fits you draw tiles until one does.", []Face{{6, 3, false}, {3, 1, false}, {Back: true}}},
	{"Score when the open ends add up to 5, 10, 15 or more fives.", []Face{{5, 6, false}, {6, 1, false}, {1, 5, false}}},
	{"Score one point for every three in the open ends.", []Face{{3, 2, false}, {2, 2, false}, {2, 6, false}}},
	{"Two teams of two. All 28 tiles are dealt.", []Face{{6, 6, false}, {6, 4, false}, {4, 0, false}}},
}

// Five are the games to choose from (FR-015).
func (t *Desk) Five() (out []GameView) {
	for i, r := range rules.All() {
		v := GameView{Name: r.Name, What: games[i].what, Tiles: games[i].tiles}
		v.Who = fmt.Sprintf("%d to %d players", r.Least, r.Most)
		if r.Least == r.Most {
			v.Who = fmt.Sprintf("%d players", r.Least)
		}
		v.Target = fmt.Sprintf("to %d", r.Target[r.Least])
		if more := r.Target[r.Most]; more != r.Target[r.Least] {
			v.Target += fmt.Sprintf(" for two, to %d for more", more)
		}
		out = append(out, v)
	}
	return out
}

// Option is a row of choices with what they ask for.
type Option struct {
	Name string
	Of   []gamedesk.Choice
	Act  gamedesk.Act
}

// Toggle is something to have or not.
type Toggle struct {
	Says string
	On   bool
	Act  gamedesk.Act
}

// SetupView is the page of who plays and what for.
type SetupView struct {
	Name    string
	Seats   []gamedesk.SeatView
	Options []Option
	Toggles []Toggle
	Note    string
	Stands  string
}

// residue is said where a hand is to be hidden from somebody: how well the panel forgets one was never measured
// (FR-098).
const residue = "Whoever looks closely may make out tiles on the panel after they are covered."

// Setup is that page as it stands.
func (t *Desk) Setup() SetupView {
	r, s := t.chosen()
	of := s.taken()
	v := SetupView{Name: r.Name, Stands: s.stands()}
	for i := range r.Most {
		name := seatName(i)
		if r.Teams {
			name += ", " + teamName(r.Side(i, r.Most))
		}
		v.Seats = append(v.Seats, t.SeatView(i, name, i >= r.Least))
	}
	var targets, times []string
	for _, n := range r.Targets(len(of)) {
		targets = append(targets, many(n, "point"))
	}
	for _, c := range clocks {
		times = append(times, clockName(c))
	}
	v.Options = []Option{
		{"Play to", gamedesk.Choices(s.Target, targets...), SetTarget},
		{"Clock for each player", gamedesk.Choices(s.Clock, times...), SetClock},
	}
	if len(of) == ratable {
		on := 0
		if s.Rated {
			on = 1
		}
		v.Options = append(v.Options, Option{"This match", gamedesk.Choices(on, "Casual", "Rated"), SetRated})
	}
	v.Toggles = t.toggles(s)
	v.Note = notes(r, len(of))
	if people(of) > 1 {
		v.Note += " " + residue
	}
	return v
}

// toggles are the choices that make sense with what else is chosen.
func (t *Desk) toggles(s *Setup) (out []Toggle) {
	out = append(out, Toggle{"Pass without a tap if you must", s.Passing, SetPassing})
	if s.alone() {
		out = append(out, Toggle{"Cover my tiles before each turn", s.Curtain, SetCurtain})
	}
	if clocks[s.Clock].Timed() {
		out = append(out, Toggle{"Run the clock while covered", s.Waiting, SetWaiting})
	}
	if of := s.taken(); len(of) == ratable && people(of) == ratable {
		out = append(out, Toggle{"Turn the page to whoever plays", t.S.Turning, gamedesk.SetTurning})
	}
	return out
}

// clockName is a clock in words.
func clockName(c gameclock.Setting) string {
	if !c.Timed() {
		return "None"
	}
	return gameclock.Said(c.Base) + " + " + gameclock.Said(c.Extra)
}

// notes says how a game begins for so many players.
func notes(r *rules.Rules, seats int) string {
	each := r.Each[seats]
	if r.Teams {
		return fmt.Sprintf("Seats 1 and 3 play together against seats 2 and 4. Each takes %d tiles; none are left over. "+
			"Whoever holds the 6-6 leads the first deal. Partners tell each other nothing.", each)
	}
	left := strconv.Itoa(tiles.Count - seats*each)
	says := capital(numbers[seats]) + fmt.Sprintf(" players take %d tiles each. ", each)
	switch {
	case r.Drawing == rules.Never:
		says += "The other " + left + " stay out of the deal."
	case r.Reserve > 0:
		says += "The other " + left + " are the boneyard; the last two of them are never drawn."
	default:
		says += "The other " + left + " are the boneyard."
	}
	return says + " Who leads first goes by lot."
}
