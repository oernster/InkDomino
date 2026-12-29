package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"

	. "inkdomino/internal/application"
	"inkdomino/internal/application/sample"
	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
)

// on is the choice of a row that is taken and names all there are.
func on(of []gamedesk.Choice) string {
	for _, c := range of {
		if c.On {
			return c.Name.Typed
		}
	}
	return ""
}

func names(of []gamedesk.Choice) string {
	var out []string
	for _, c := range of {
		out = append(out, c.Name.Typed)
	}
	return strings.Join(out, ", ")
}

func says(v SetupView) string {
	var out []string
	for _, t := range v.Toggles {
		out = append(out, fmt.Sprint(t.Says, " ", t.On))
	}
	return strings.Join(out, "; ")
}

// FR-015: the five games with who may play and what to.
func TestTheFiveGames(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoNew, 0)
	of := k.Five()
	if len(of) != 5 || of[block].Who != "2 to 4 players" || of[block].Target != "to 100 for two, to 61 for more" || of[partnership].Who != "4 players" || of[partnership].Target != "to 100" {
		t.Errorf("%+v", of)
	}
	k.Do(ChooseGame, 9)
	if k.Page() != gamedesk.New {
		t.Error("there is a sixth game")
	}
}

// FR-016 to FR-019: seats, teams, targets and what can be chosen beside them.
func TestSeats(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoNew, 0)
	k.Do(ChooseGame, draw)
	v := k.Setup()
	if v.Name != "Draw" || len(v.Seats) != 4 || on(v.Seats[1].Who) != "Player 2" || on(v.Seats[2].Who) != "Nobody" || len(v.Seats[0].Who) != 4 || v.Stands != "" {
		t.Errorf("%+v", v)
	}
	if names(v.Options[0].Of) != "50 points, 100 points, 200 points" || on(v.Options[0].Of) != "100 points" || names(v.Options[1].Of) != "None, 10 min + 5 s, 20 min + 10 s" || on(v.Options[2].Of) != "Casual" {
		t.Errorf("%+v", v.Options)
	}
	if !strings.HasPrefix(v.Note, "Two players take 7 tiles each. The other 14 are the boneyard; the last two of them are never drawn. Who leads first goes by lot.") || !strings.Contains(v.Note, "after they are covered") {
		t.Errorf("%q", v.Note)
	}
	if says(v) != "Pass without a tap if you must false; Turn the page to whoever plays false" {
		t.Errorf("%q", says(v))
	}
	k.Do(gamedesk.SeatMachine, 1)
	k.Do(gamedesk.SeatLevel, 1*int(opponent.Levels)+int(opponent.Advanced))
	k.Do(SetClock, minutes10)
	k.Do(SetCurtain, 0)
	k.Do(SetWaiting, 0)
	v = k.Setup()
	if on(v.Seats[1].Levels) != "Advanced" || strings.Contains(v.Note, "covered") || !strings.HasSuffix(says(v), "Cover my tiles before each turn true; Run the clock while covered true") {
		t.Errorf("%q, %q", says(v), v.Note)
	}
	k.Do(gamedesk.SeatNamed, 2)
	if v = k.Setup(); names(v.Options[0].Of) != "30 points, 61 points, 122 points" || len(v.Options) != 2 || !strings.HasPrefix(v.Note, "Three players") {
		t.Errorf("%+v", v)
	}
	k.Do(SetTarget, 2)
	k.Do(gamedesk.Start, 0)
	if g := k.Last(); len(g.Seats) != 3 || g.Set.Target != 122 || g.Set.Curtain || !g.Set.Waiting || g.Clock.Base == 0 {
		t.Errorf("%+v", g.Start)
	}
	// FR-020: as last time.
	k.Do(gamedesk.GoNew, 0)
	k.Do(ChooseGame, block)
	k.Do(gamedesk.Start, 0)
	k.Do(gamedesk.GoNew, 0)
	k.Do(ChooseGame, draw)
	if v = k.Setup(); on(v.Options[0].Of) != "122 points" || on(v.Seats[1].Who) != "Computer" || on(v.Seats[2].Who) != "Player 3" {
		t.Errorf("%+v", v)
	}
	k.Do(gamedesk.GoNew, 0)
	k.Do(ChooseGame, partnership)
	v = k.Setup()
	if v.Seats[2].Side != "Seat 3, Team 1" || v.Seats[3].Side != "Seat 4, Team 2" || len(v.Seats[3].Who) != 4 || !strings.HasPrefix(v.Note, "Seats 1 and 3 play together") {
		t.Errorf("%+v", v)
	}
	k.Do(ChooseGame, fives)
	if v = k.Setup(); !strings.Contains(v.Note, "The other 10 are the boneyard. Who") || names(v.Options[0].Of) != "125 points, 250 points, 500 points" {
		t.Errorf("%+v", v)
	}
	k.Do(ChooseGame, block)
	if v = k.Setup(); !strings.Contains(v.Note, "stay out of the deal") {
		t.Errorf("%+v", v)
	}
}

// FR-016: another player is chosen for a seat from the list, which comes back to the seats.
func TestAnotherPlayer(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoNew, 0)
	k.Do(ChooseGame, draw)
	k.Do(gamedesk.SeatAnother, 1)
	if title := k.Everyone(4).Title; title != "Who plays seat 2?" {
		t.Errorf("%q", title)
	}
	k.Do(gamedesk.OpenPlayer, 4)
	if k.Page() != Seating || on(k.Setup().Seats[1].Who) != "Player 4" {
		t.Errorf("page %v with %s", k.Page(), on(k.Setup().Seats[1].Who))
	}
	k.Do(gamedesk.GoPlayers, 0)
	k.Do(gamedesk.OpenPlayer, 4)
	if k.Page() != gamedesk.Player {
		t.Errorf("page %v", k.Page())
	}
}

// FR-142: what cannot be rated is not begun as rated.
func TestWhatIsRated(t *testing.T) {
	t.Parallel()
	for want, taps := range map[string][]tap.Tap{
		"":                 nil,
		"A guest cannot":   {tap.On(gamedesk.SeatGuest, 1)},
		"The computer":     {tap.On(gamedesk.SeatMachine, 1)},
		"Nobody can play":  {tap.On(gamedesk.SeatAnother, 1), tap.On(gamedesk.OpenPlayer, 1)},
		"Computers alone ": {tap.On(gamedesk.SeatMachine, 0), tap.On(gamedesk.SeatMachine, 1)},
	} {
		k := sample.New()
		k.Starts(draw, append(taps, tap.On(SetRated, 1))...)
		if v := k.Setup().Stands; !strings.HasPrefix(v, want) || (want == "") != (v == "") || (len(k.Games.Kept) == 1) != (want == "") {
			t.Errorf("%q, not %q, with %d matches", v, want, len(k.Games.Kept))
		}
	}
	k := sample.New()
	k.Starts(draw, tap.On(SetRated, 1), tap.On(gamedesk.SeatNamed, 2))
	if k.Last().Rated {
		t.Error("a match of three is rated")
	}
}

// FR-160: the rules are opened from the seats and from the board and lead back there.
func TestTheRulesOfAGame(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Do(gamedesk.GoHow, 0)
	if _, at, back := k.Lesson(); at != 0 || back {
		t.Error("the first page leads back")
	}
	k.Do(gamedesk.GoNew, 0)
	k.Do(ChooseGame, fives)
	k.Do(GoRules, 0)
	if l, _, back := k.Lesson(); l.Title != "All Fives" || !back || k.Page() != gamedesk.How {
		t.Errorf("%q", l.Title)
	}
	k.Do(GoBack, 0)
	if k.Page() != Seating {
		t.Errorf("page %v", k.Page())
	}
	k.Do(gamedesk.Start, 0)
	k.Lifts()
	acts, labels := k.Extras()
	if !slices.Contains(acts, GoRules) || !slices.Contains(labels, "The rules of All Fives") {
		t.Errorf("%q", labels)
	}
	k.Do(GoRules, 0)
	k.Do(gamedesk.Turn, 2)
	k.Do(GoBack, 0)
	if k.Page() != gamedesk.Play || !covered(k) {
		t.Error("it does not lead back to the match, covered")
	}
	k.Do(GoRules, 0)
	k.Games.Kept = nil
	k.Restart()
	k.Do(GoBack, 0)
	if k.Page() != gamedesk.Front {
		t.Errorf("page %v", k.Page())
	}
	if acts, _ := k.Extras(); len(acts) != 0 {
		t.Error("the front page has acts of a match")
	}
}

// NFR-DATA-001 and FR-140: what is read from a file and cannot be is put right.
func TestAStateOfNonsense(t *testing.T) {
	t.Parallel()
	k := sample.New()
	if n := len(k.Book.Players()); n != rules.MostSeats {
		t.Errorf("%d players at first", n)
	}
	k.Do(gamedesk.GoHome, 0)
	k.State.State.Rules, k.State.State.Cloth, k.State.State.Look = 9, 9, 9
	k.State.State.Setups[draw].Seats[1].Player = 77
	k.State.State.Setups[block].Clock = 2
	k.Restart()
	k.Do(gamedesk.GoNew, 0)
	k.Do(ChooseGame, draw)
	if on(k.Setup().Seats[1].Who) != "Player 1" || k.Cloth() != Felt || k.Look() != Ivory {
		t.Errorf("%+v", k.Setup())
	}
	k.State.State.Setups[block].Clock = 55
	k.Restart()
	k.Do(ChooseGame, block)
	if on(k.Setup().Options[1].Of) != "None" {
		t.Error("a clock there is none of")
	}
	k = sample.New()
	k.Games.People, k.State.State = k.Games.People[:1], State{}
	k.Games.Err = errDisk
	k.Restart()
	if len(k.Book.Players()) != 1 {
		t.Errorf("%d players with a full disk", len(k.Book.Players()))
	}
	k.State.Err = errDisk
	k.Restart()
	if k.Page() != gamedesk.Front || k.Note() == "" {
		t.Error("nothing says that the state could not be read")
	}
	k.Do(gamedesk.GoLooks, 0)
	if k.Note() != gamedesk.NotKept {
		t.Errorf("%q", k.Note())
	}
}

// FR-154 and FR-155: looks, tables and numbers are chosen apart; High contrast is always on white.
func TestLooks(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Does(tap.On(gamedesk.SetLook, int(Walnut)), tap.On(SetCloth, int(Wood)), tap.On(SetFigures, 1))
	if k.Look() != Walnut || k.Cloth() != Wood || !k.Figures() {
		t.Error("what was chosen is not in use")
	}
	k.Starts(draw)
	k.Lifts()
	k.Steps()
	if !strings.HasPrefix(k.Table().Key, "Yellow frame:") {
		t.Errorf("%q", k.Table().Key)
	}
	k.Do(gamedesk.SetLook, int(HighContrast))
	if k.Cloth() != White || !strings.HasPrefix(k.Table().Key, "White frame:") {
		t.Errorf("%v, %q", k.Cloth(), k.Table().Key)
	}
}

// FR-004: a name written by hand gives way to its seat in a sentence.
func TestANameByHand(t *testing.T) {
	t.Parallel()
	k := sample.New()
	written := ink.Words{Strokes: []ink.Stroke{{}}}
	for _, p := range k.Book.Players() {
		if err := k.Book.Rename(p.ID, written); err != nil {
			t.Fatal(err)
		}
	}
	k.Starts(partnership)
	if v := k.Table(); !strings.Contains(v.Said, "Seat ") || !strings.HasPrefix(v.Hand.Title, "Seat ") || len(v.Plates[0].Name.Strokes) != 1 || v.Plates[1].Lines[0] != "Team 2: 0 points" {
		t.Errorf("%+v", v)
	}
	if k.Last().Seats[0].Who != played.Named {
		t.Error("the seat is another's")
	}
}
