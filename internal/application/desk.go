package application

import (
	"slices"
	"strings"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/played"

	"inkdomino/internal/domain/domino"
	"inkdomino/internal/domain/opponent"
	"inkdomino/internal/domain/rules"
	"inkdomino/internal/domain/seen"
	"inkdomino/internal/domain/tiles"
)

// Keeper is where the state is kept.
type Keeper interface {
	Read() (State, error)
	Write(State) error
}

// What a tap asks for besides what it asks for in every game's app.
const (
	ChooseGame gamedesk.Act = gamedesk.Own + iota // by its place among the five
	SetTarget
	SetClock
	SetRated // 1 for rated
	SetWaiting
	SetCurtain
	SetPassing
	ShowTiles
	TapTile // a tile by its place in the whole set
	TapPlace
	PlayIt
	TakeUp
	DrawOne
	DrawAll
	PassNow
	NextDeal
	NextAction // of computers alone
	SeeResult
	SortHand
	TryPass
	GoRules
	GoBack
	LayOpen
	GoDeal // of a match played through
	NextPool
	OtherFigures
	SetCloth
	SetFigures // 1 for numbers
)

// Show is the button that asks for ShowTiles.
const Show = "Show my tiles"

// Index is a tile as TapTile names it.
func Index(t tiles.Tile) int { return slices.Index(tiles.All.Tiles(), t) }

// Seating is the page of who plays, after the game was chosen.
const Seating = gamedesk.OwnPage

// GivingUp is the question whether to give a match up.
const GivingUp = gamedesk.OwnAsk

// Desk is the app as it runs. Only the run loop uses it.
type Desk struct {
	*gamedesk.Desk[Set]
	state Keeper
	log   logging.Logger
	s     State
	read  *reader
	match domino.Match // the one open, as it stands

	curtain
	choice
	tried []rules.Action
	// asked are the seats that have to agree before something is taken back, the next first.
	asked []int
	// counted shows the count of the last deal of a match before its result.
	counted bool
	// sees is what the computer to play sees; steps says that one action of computers alone is wanted.
	sees  *seen.Observation
	steps bool
	// laid says that the hands lie open while a match is played through.
	laid bool
	// back is the page the rules were opened from.
	back gamedesk.Page
	// shows is which ratings of a player show; deals shows the figures of their deals.
	shows  int
	deals  bool
	sums   map[int]account
	chance func() uint64
	next   uint64
}

// choice is what a player has done with their hand before anything is played.
type choice struct {
	tile   tiles.Tile
	picked bool
	place  rules.Action
	placed bool
	// fresh is the tile drawn last in this turn.
	fresh tiles.Tile
	drew  bool
}

// Open is the app as it was left.
func Open(d gamedesk.Deps[Set], state Keeper) *Desk {
	t := &Desk{state: state, log: d.Log, read: new(reader), chance: d.Seed, sums: map[int]account{}}
	s, err := state.Read()
	t.s = s
	d.Seed = func() uint64 { return t.next }
	t.Desk = gamedesk.Open(t.made(), d, t, &t.s.State)
	t.sound()
	t.Settle(err)
	return t
}

// made is how the app is made up of what is shared.
func (t *Desk) made() gamedesk.Set[Set] {
	var levels []gamedesk.Level
	for l := range opponent.Levels {
		levels = append(levels, gamedesk.Level{Name: l.Name()})
	}
	return gamedesk.Set[Set]{
		Name: Name, Noun: "match", Pages: int(Seating) + 1, Looks: int(Looks), Lessons: Lessons, Levels: levels,
		Rules: sitting.Rules[Set]{
			Turn:  func(g Game) int { return t.read.of(g).Turn() },
			Late:  func(g Game, seat int) *played.End { return late(t.read.of(g), seat) },
			Still: func(g Game) bool { return t.read.of(g).Turn() == rules.Nobody },
		},
		Narrowings: narrowings(), Kin: kin, Pool: usual.has, PoolName: strings.Replace(usual.name(), ",", ", two players,", 1),
		Steps: func(g Game) int { return len(g.Moves) }, Row: t.row, Someone: t.someone,
	}
}

// Seats, Remember, Opened, Side and About are what the shared desk asks of this app.
func (t *Desk) Seats() []played.Seat { return t.s.Setups[t.s.Rules].Seats[:] }
func (t *Desk) Remember() error      { return t.state.Write(t.s) }
func (t *Desk) Side(at int) string   { return seatName(at) }

// Opened covers whatever hand was in view: a page never begins with one (FR-095).
func (t *Desk) Opened() {
	t.match = t.read.of(t.Sit.Game())
	t.asked, t.tried, t.sees = nil, nil, nil
	t.laid, t.counted, t.steps = false, false, false
	t.choice, t.curtain = choice{}, curtain{way: t.way, touched: t.touched}
	if seat := t.match.Turn(); seat != rules.Nobody && t.Sit.Game().Seats[seat].Who == played.Machine {
		o := t.match.Observe(seat)
		t.sees = &o
	}
	t.covers()
}

// Look is the look of the tiles in use and Cloth what they lie on; High contrast is always on white.
func (t *Desk) Look() Look { return Look(t.S.Look) }
func (t *Desk) Cloth() Cloth {
	if t.Look() == HighContrast {
		return White
	}
	return t.s.Cloth
}

// Figures reports whether the tiles have numbers in place of pips.
func (t *Desk) Figures() bool { return t.s.Figures }

// Do does what a tap asks and remembers it.
func (t *Desk) Do(a gamedesk.Act, at int) {
	t.Touched()
	t.touched = t.Now()
	switch {
	case a == GoBack:
		t.goesBack()
	case a == GoRules:
		t.goesToRules()
	case a == gamedesk.OpenPlayer:
		if t.Does(a, at); t.S.Page == gamedesk.New { // a seat was waiting for them
			t.S.Page = Seating
		}
	case a == gamedesk.Start || a >= ChooseGame && a <= SetPassing:
		t.sets(a, at)
	case a == SetCloth:
		t.s.Cloth = Cloth(at)
	case a == SetFigures:
		t.s.Figures = at == 1
	case a == NextPool:
		t.shows++
	case a == OtherFigures:
		t.deals = !t.deals
	case a == gamedesk.GoPlayers || a == gamedesk.GoHow:
		t.shows, t.deals, t.back = 0, false, gamedesk.Front
		t.Does(a, at)
	case t.Sit != nil && plays(a):
		t.plays(a, at)
	default:
		t.Does(a, at)
	}
	t.runs()
	t.Keep()
}

// goesToRules opens the page of the rules of the match that is open or of the game being set up.
func (t *Desk) goesToRules() {
	from, game := Seating, t.s.Rules
	if t.Sit != nil {
		from, game = gamedesk.Play, place(t.Sit.Game().Set.Rules)
	}
	t.Does(gamedesk.GoHow, 0)
	t.back, t.S.Told = from, lessonOf(game)
}

// goesBack leaves it for where it was opened from.
func (t *Desk) goesBack() {
	if t.back == gamedesk.Play {
		if g, ok := t.Book.Game(t.S.Game); ok {
			t.Opens(g)
		}
		return
	}
	t.S.Page = t.back
}

// place is where a game stands among the five.
func place(id string) int {
	return slices.IndexFunc(rules.All(), func(r rules.Rules) bool { return r.ID == id })
}

// Extras are the acts of a match of its own in the corner menu, with their labels.
func (t *Desk) Extras() (acts []gamedesk.Act, labels []string) {
	acts, labels = t.Desk.Extras()
	if len(acts) == 0 {
		return acts, labels
	}
	sort := "Sort the tiles by what fits"
	if t.s.ByFit {
		sort = "Sort the tiles by number"
	}
	return append([]gamedesk.Act{GoRules, SortHand}, acts...), append([]string{"The rules of " + t.match.Rules().Name, sort}, labels...)
}

// Turned reports whether the page is to be shown the other way up, for the second of two people (FR-100).
func (t *Desk) Turned() bool {
	if !t.S.Turning || t.S.Page != gamedesk.Play || t.Sit == nil {
		return false
	}
	g := t.Sit.Game()
	return !g.Over() && !g.Paused && len(g.Seats) == 2 && g.People() == 2 && t.faces() == 1
}

// faces is the seat the page speaks to; rules.Nobody where it speaks to all.
func (t *Desk) faces() int {
	if len(t.asked) > 0 {
		return t.asked[0]
	}
	return t.match.Turn()
}

// Tick looks at the clock and at a hand left in view. It answers whether more than the clock's own figure is
// different now.
func (t *Desk) Tick() (changed bool) {
	if t.Sit != nil && t.Sit.Running() {
		changed = t.Desk.Tick()
	}
	if t.exposed() && t.stays() <= 0 {
		if t.why = coveredAlone; t.Now().Sub(t.touched) > inView+tardy {
			t.why = coveredLate
		}
		changed = true
		t.covers()
	}
	return changed
}

// Clocked is how long until the clock or a hand in view has to be looked at again; 0 for never.
func (t *Desk) Clocked() time.Duration {
	wait := t.Desk.Clocked()
	if t.exposed() {
		if stays := max(time.Millisecond, t.stays()); wait == 0 || stays < wait {
			wait = stays
		}
	}
	return wait
}
