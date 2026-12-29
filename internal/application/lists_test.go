package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/ink"

	. "inkdomino/internal/application"
	"inkdomino/internal/application/sample"
	"inkdomino/internal/domain/opponent"
)

func words(of []ink.Words) string {
	var out strings.Builder
	for _, w := range of {
		out.WriteString(w.Typed)
	}
	return out.String()
}

// ended plays a match of a game to its end.
func ended(t *testing.T, k *sample.Kit, game int, taps ...tap.Tap) Game {
	t.Helper()
	k.Starts(game, append([]tap.Tap{tap.On(SetTarget, 0), tap.On(SetRated, 0)}, taps...)...)
	until(t, k, "its end", func() bool { return k.Kind() == Ending })
	return k.Last()
}

// many is a kit with matches of several kinds.
func several(t *testing.T) *sample.Kit {
	t.Helper()
	k := sample.New()
	ended(t, k, draw, tap.On(SetRated, 1))
	ended(t, k, draw)
	ended(t, k, fives, tap.On(SetRated, 1), tap.On(SetClock, minutes10))
	ended(t, k, block, tap.On(gamedesk.SeatNamed, 2))
	ended(t, k, partnership)
	ended(t, k, threes, tap.On(gamedesk.SeatGuest, 1))
	for level := range int(opponent.Levels) {
		ended(t, k, draw, tap.On(gamedesk.SeatMachine, 1), tap.On(gamedesk.SeatLevel, int(opponent.Levels)+level))
	}
	ended(t, k, block, tap.On(gamedesk.SeatMachine, 1), tap.On(gamedesk.SeatLevel, int(opponent.Levels)), tap.On(gamedesk.SeatMachine, 2), tap.On(gamedesk.SeatLevel, 2*int(opponent.Levels)+1))
	ended(t, k, threes, tap.On(gamedesk.SeatMachine, 1))
	k.Starts(draw, tap.On(gamedesk.SeatNamed, 1))
	k.Goes(4)
	return k
}

// FR-002 and FR-144: the list names the game, the players, the score and the day and is narrowed three ways.
func TestTheList(t *testing.T) {
	t.Parallel()
	k := several(t)
	f := k.Front()
	if f.Open == nil || !strings.HasPrefix(f.Turn[0], "Draw, deal 1, to ") || !strings.HasPrefix(f.Turn[1], "It stands at 0 to 0") || !strings.HasSuffix(f.Turn[2], " to play") || f.Turn[3] != "The tiles stay covered until you ask." {
		t.Errorf("%+v", f)
	}
	k.Do(gamedesk.GoGames, 0)
	of := k.Desk.Games(20).Rows
	if len(of) != 12 || words(of[0].How) != "Going on: 0 to 0" || words(of[0].Who) != "Player 1 and Player 2" || of[0].What != "Draw to 50, deal 1, today" {
		t.Errorf("%d rows, %q %q %q", len(of), words(of[0].How), words(of[0].Who), of[0].What)
	}
	for i, want := range map[int]string{2: "Player 1, Computer 2 and Computer 3", 3: "Player 1 and the computer, Advanced", 6: "Player 1 and a guest", 7: "Player 1, Player 2 and two others", 11: "Player 1 and Player 2"} {
		if got := words(of[i].Who); got != want {
			t.Errorf("row %d is of %q, not %q", i, got, want)
		}
	}
	if how := words(of[7].How); !strings.HasPrefix(how, "Team ") || !strings.Contains(how, " won, ") || !strings.Contains(of[11].What, ", rated, ") {
		t.Errorf("%q, %q", how, of[11].What)
	}
	if l := k.Shown(of[7].Game); l.Len() == 0 {
		t.Error("the list shows an empty table")
	}
	k.Do(gamedesk.Narrow, 0) // Block
	if v := k.Desk.Games(20); len(v.Rows) != 2 || v.Narrowed[0].Name.Typed != "Block" {
		t.Errorf("%d matches of %s", len(v.Rows), v.Narrowed[0].Name.Typed)
	}
	k.Do(gamedesk.Narrow, 0)
	k.Do(gamedesk.Narrow, 2)
	if v := k.Desk.Games(20); len(v.Rows) != 1 {
		t.Errorf("%d unfinished matches of Draw", len(v.Rows))
	}
	k.Do(gamedesk.Narrow, 2)
	k.Do(gamedesk.Narrow, 1)
	if v := k.Desk.Games(20); len(v.Rows) != 5 {
		t.Errorf("%d finished matches of Draw", len(v.Rows))
	}
}

// FR-144: the day a match began, with its year where that is another. A match of computers in the first seat.
func TestTheDayOfAMatch(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Starts(draw, tap.On(gamedesk.SeatMachine, 0))
	k.Do(gamedesk.GoGames, 0)
	for day, want := range map[string]string{"2000-01-01": "today", "2000-03-05": "5 March", "1999-12-06": "6 December 1999"} {
		g := k.Last()
		g.Set.Began = day
		if _, err := k.Book.Save(g); err != nil {
			t.Fatal(err)
		}
		r := k.Desk.Games(1).Rows[0]
		if !strings.HasSuffix(r.What, ", "+want) || words(r.Who) != "The computer, Beginner and Player 2" {
			t.Errorf("%q, %q", r.What, words(r.Who))
		}
	}
	k = sample.New()
	ended(t, k, draw, tap.On(gamedesk.SeatMachine, 1))
	for k.Last().End.Winner != 1 {
		ended(t, k, draw)
	}
	title := k.Result().Title
	k.Do(gamedesk.GoGames, 0)
	if how := words(k.Desk.Games(1).Rows[0].How); !strings.HasPrefix(how, "The computer won, ") || title != "The computer wins" {
		t.Errorf("%q", how)
	}
}

// FR-145: a finished match is gone through action by action, covered until somebody lays the hands open.
func TestLookingThrough(t *testing.T) {
	t.Parallel()
	k := sample.New()
	g := ended(t, k, draw)
	k.Do(gamedesk.OpenGame, g.ID)
	v := k.Replay()
	if k.Page() != gamedesk.Replay || v.Step != len(g.Moves) || v.Steps != v.Step || !strings.HasSuffix(v.Said, " The deal is over.") || len(v.Hands[0].Tiles)+len(v.Hands[1].Tiles) != 0 {
		t.Errorf("%+v", v)
	}
	k.Do(LayOpen, 0)
	if v = k.Replay(); len(v.Hands[0].Tiles) != v.Backs[0] || len(v.Hands[1].Tiles) != v.Backs[1] || v.Buttons[0].Label != "Cover the hands" || v.Buttons[1].Label != "The deal before" {
		t.Errorf("%+v", v)
	}
	told := map[string]bool{}
	for step := range len(g.Moves) + 1 {
		k.Do(gamedesk.Step, step)
		for _, what := range []string{"passed.", "drew a tile.", "played the", "The lot fell", "leads this deal"} {
			if strings.Contains(k.Replay().Said, what) {
				told[what] = true
			}
		}
	}
	if len(told) < 4 {
		t.Errorf("%v is told", told)
	}
	k.Do(GoDeal, -1)
	deal := k.Replay().Info
	k.Do(GoDeal, 1)
	if v = k.Replay(); v.Info == deal || !strings.HasSuffix(v.Said, " leads this deal.") {
		t.Errorf("%q after %q", v.Info, deal)
	}
	for range 40 {
		k.Do(GoDeal, -1)
	}
	if v = k.Replay(); v.Step != 0 || !strings.Contains(labels(v.Buttons), "The next deal") || v.Note != "14 tiles in the boneyard. " {
		t.Errorf("%+v", v)
	}
	k.Do(gamedesk.GoGames, 0)
	k.Starts(draw)
	k.Do(GoDeal, -1)
	if k.Page() != gamedesk.Play || k.Kind() != Playing {
		t.Error("a match that goes on is gone through")
	}
}

// FR-141 and FR-143: a player's figures equal a count of the saved matches; each kind has a rating of its own.
func TestResults(t *testing.T) {
	t.Parallel()
	k := several(t)
	won := 0
	for _, g := range k.Games.Kept {
		if g.Over() && g.Won(0) {
			won++
		}
	}
	k.Do(gamedesk.GoPlayers, 0)
	all := k.Everyone(4)
	if !strings.HasPrefix(all.Of[0].Played, "11 matches: "+map[bool]string{true: "none", false: fmt.Sprint(won)}[won == 0]+" won. ") || all.Of[2].Played[:9] != "2 matches" || all.Of[0].Rated != "1 rated" || all.Of[2].Rating != "none yet" {
		t.Errorf("%+v", all.Of)
	}
	if all.Pool != "Draw, two players, without a clock" {
		t.Errorf("%q", all.Pool)
	}
	k.Do(gamedesk.OpenPlayer, 1)
	v := k.Player()
	people, computer := v.Tables[0], v.Tables[1]
	if len(people.Rows) != 5 || people.Rows[0].Name != "Draw, two players" || people.Rows[0].Of[0] != 2 || len(computer.Rows) != 4 || !strings.HasPrefix(v.Title, "Rating at All Fives, with a clock: ") || v.Rated != 1 {
		t.Errorf("%+v", v)
	}
	sum := 0
	for _, r := range append(slices.Clone(people.Rows), computer.Rows...) {
		sum += r.Of[1]
	}
	if sum != won {
		t.Errorf("%d matches won, not %d", sum, won)
	}
	k.Do(NextPool, 0)
	k.Do(OtherFigures, 0)
	v = k.Player()
	if !strings.HasPrefix(v.Title, "Rating at Draw, without a clock: ") || strings.Join(v.Tables[0].Heads, " ") != "deals won blocked points" || !strings.Contains(labels(v.Buttons), "The matches") || !strings.Contains(v.Says, "average") {
		t.Errorf("%+v", v)
	}
	last := v.Tables[1].Rows[3]
	if last.Name != "All others" {
		t.Errorf("%+v", v.Tables[1])
	}
	k.Do(gamedesk.GoPlayers, 0)
	k.Do(gamedesk.OpenPlayer, 4)
	if v = k.Player(); v.Title != "Rating at Draw, without a clock: none yet" || strings.Contains(labels(v.Buttons), "Another rating") {
		t.Errorf("%+v", v)
	}
	k = sample.New()
	if k.Everyone(1).Of[0].Played != "no matches yet" {
		t.Error("a new player has played")
	}
}

// FR-141, FR-142: a result says what became of the ratings and why nothing did.
func TestWhatAResultSays(t *testing.T) {
	t.Parallel()
	k := sample.New()
	for want, c := range map[string]struct {
		game int
		taps []tap.Tap
	}{
		"Local ratings now: Player 1 12":            {draw, []tap.Tap{tap.On(SetRated, 1)}},
		"A casual match changes no rating.":         {draw, nil},
		"A match with the computer changes":         {draw, []tap.Tap{tap.On(gamedesk.SeatMachine, 1)}},
		"Only a match of two changes ratings.":      {partnership, nil},
		"Something was taken back, so no rating ch": {block, []tap.Tap{tap.On(gamedesk.TakeBack, 0)}},
	} {
		if len(c.taps) > 0 && c.taps[0].Do == gamedesk.TakeBack {
			k.Starts(c.game, tap.On(SetRated, 0), tap.On(gamedesk.SeatNamed, 1))
			k.Goes(1)
			k.Does(tap.On(gamedesk.TakeBack, 0), tap.On(gamedesk.Yes, 0))
			until(t, k, "its end", func() bool { return k.Kind() == Ending })
		} else {
			ended(t, k, c.game, append([]tap.Tap{tap.On(gamedesk.SeatNamed, 1)}, c.taps...)...)
		}
		if got := k.Result().Says[0]; !strings.HasPrefix(strings.Replace(got, "Player 1 11", "Player 1 12", 1), want) {
			t.Errorf("%q, not %q", got, want)
		}
	}
	// A match of many deals has room for its last ones; the first are taken together.
	k = sample.New()
	k.Starts(block, tap.On(SetTarget, 2))
	until(t, k, "its end", func() bool { return k.Kind() == Ending })
	v := k.Result()
	sum := make([]int, 2)
	for _, r := range v.Deals {
		sum[0], sum[1] = sum[0]+r.Of[0], sum[1]+r.Of[1]
	}
	if len(v.Deals) != 9 || !strings.HasPrefix(v.Deals[0].Name, "1 to ") || v.Score != fmt.Sprintf("%d to %d", max(sum[0], sum[1]), min(sum[0], sum[1])) {
		t.Errorf("%+v beside %s", v.Deals, v.Score)
	}
}
