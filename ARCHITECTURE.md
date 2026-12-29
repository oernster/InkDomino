# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md), the rules of the five games with their sources in [RULES.md](RULES.md). The
approved screens are the golden images in `tests/fit/testdata`, one for each layout.
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md) says what was chosen, over what and at what cost.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | Every mark is in the pure hues of the shared `ui/theme`; the colours the tiles and tables are painted with have one home, `internal/ui/theme` | the same guard; the shared `ui/theme` tests |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | What a seat may see is plain data: no pointer, function, interface, channel or map in it and no type of the package that holds the table | `TestAnObservationIsPlain` in `tests/structural` |
| I-7 | The computer's players reach neither the table, the dealer, the store nor the screens, directly or through another package | `TestWhatOpponentsImport` in `tests/structural` |
| I-8 | The same observation, seed and number of samples give the same action, whatever the hidden tiles are | `TestTwins` in `internal/domain/domino`, with an opponent that peeks and is caught |
| I-9 | No view, frame, line of the log or kept text gives away a hand that is not on show; only the seed in the match's own file does | `tests/privacy`; two tables with other hands give equal frames, equal logs and equal files but for the seed |
| I-10 | Each tile is in one place after every action | `TestEachTileOnce` in `internal/domain/domino` |
| I-11 | A match comes back from its seed and the texts of its actions alone | `TestAMatchComesBackFromItsTexts` in `internal/domain/domino`; `TestEndedAtEveryAction` in `internal/infrastructure/kept` |
| I-12 | The rules say what is legal and what it scores; an answer of the computer goes through them like anybody's | `TestRefused` in `internal/domain/domino`; `TestNoAnswer` in `internal/application` |
| I-13 | An action is saved before it is shown; one that cannot be saved did not happen | `TestSavedBeforeShown` in `internal/application`; the shared `application/sitting` tests |
| I-14 | One file asks for chance: the composition root, once for each match | `TestOneSourceOfChance` in `tests/structural` |
| I-15 | Every rule of RULES.md is named by a test | `TestEveryRuleHasATest` in `tests/structural` |
| I-16 | Ratings and results are worked out from the matches kept, never stored beside them | the shared `application/gamebook` tests; `TestResults` in `internal/application` |
| I-17 | Every page draws as its golden image; no word is cut; every place that answers a tap is large enough and lies on no other | `tests/fit` |
| I-18 | InkDomino opens no network connection | `TestNoNetwork` in `tests/structural`, over everything the binary is built from |
| I-19 | No tile game sold under a name of its own is named in the source, an asset or a document | `TestNoTradeName` in `tests/structural` |
| I-20 | The log names no player | `TestTheLogNamesNobody` in `internal/infrastructure/kept` |

## 2. Layers

```
internal/domain/
  tiles                     a tile, a set of tiles, a hand as a set of bits
  chance                    numbers from a seed, the same on every machine
  dealing                   the shuffle: given the set and a source of chance, nothing else
  line                      what lies on the table: ends, the spinner, their sum
  rules                     the five games as values: how many tiles, who draws, what scores
  deal                      one deal as the rules have it: what is allowed and what an action does
  domino                    a match: deals to a target. It alone holds the hidden tiles
  seen                      the observation: what one seat may know at one moment
  belief                    what passes and draws prove; made-up deals in keeping with it
  opponent                  the three levels, each given an observation
  versus                    the levels against each other
  laying                    where each tile of a line goes on a table and where the next may go
internal/application        what the app does: the Desk, which answers a tap and gives each page as a view
  sample                    the desk over stores in memory, for the tests and the pictures
internal/infrastructure/
  kept                      where matches, players, notes and state are kept
internal/ui/
  theme                     the colours of the painted tiles and tables
  look                      the four looks: tiles, backs and tables at any size
  paint                     the table and the pages that are this game's own, in both layouts, on the shared pages
  shot                      one of each kind of page, for the golden images and the pictures
cmd/inkdomino               the composition root
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the pages as pictures
tools/looks.py              makes the sheets that tiles and tables are cut from
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
tests/fit                   every page in both layouts, held to its golden image; whole matches walked through
tests/privacy               nothing gives away a hand
tests/run                   the whole app on a fake screen
tests/speed                 the pages and the computer's actions timed, run on the tablet
tests/strength              each level against the one below it
tests/structural            the shared guards over this tree, with the walls round the observation
```

## 3. How it runs

### 3.1 A match is a seed and a list of texts

A match keeps what was chosen, one number of the system's chance and the text of every action, such as `play 2-5 left`. From these the
rules work out every state again: hands, boneyard, line, scores. So a deal is fixed and saved before a tile of it is shown; closing the app gives nobody another
one. A rule set is kept by its ID with a number worked out from all its values: a match whose number does not fit is set aside
rather than played on by other rules.

The number is the match's secret. Whoever reads the file can work out every hand, which the page on fairness says.

### 3.2 The three walls round a hidden tile

`domino.Match.Observe` makes the observation of a seat: its own hand, the line, the scores, how many tiles everybody has, what was done in the
open and what the seat may do now. It is a value with nothing in it that leads back to the table. The opponents are given that, a level, a
seed and a budget. Their package cannot import the table. A test swaps the hidden tiles and finds the same answer.

The pages go through the same door: the page of a turn is a view made for the person whose turn it is, the hand in it empty while the
curtain is down.

### 3.3 The curtain

`internal/application/curtain.go` decides whether a hand is in view. It comes down when a turn ends, when a menu, another page or a question comes between,
when the tablet is turned and after a minute without a touch. The hand's own time limit goes through the same tick as the clocks, so the tablet is held
awake for up to a minute while a hand is in view. If it slept all the same the hand is covered at the first moment the app runs again and the
curtain says so. Nothing is done to clear the panel of what it showed before.

### 3.4 Laying the line

`laying.Lay` places a line tile by tile as it was played. While the next tile fits, all stay where they are; else the whole line is moved
or laid anew a size smaller. The same line lies the same way every time, since the answer follows from the line and the board alone. A line with a
spinner has a quarter of the board for each arm.

### 3.5 The computer's players

Beginner takes any allowed action. Intermediate adds up points, pips and the numbers it keeps, less what the next player may do with it. Advanced
deals the unseen tiles anew in keeping with every pass and draw, plays each such deal to its end with every seat playing as Intermediate would from
its own observation and takes the action that came out best on average. Its deals are made one after another on one core.

When it is a computer's turn the loop asks the desk for a `Job` and has it looked for on a goroutine of its own. Its answer
comes back through a channel with the job it belongs to; one that is no longer wanted is dropped. The budget is 500 made-up deals, 2
seconds or an eighth of the time left on its clock, whichever ends first. Every answer is held back until a second has passed, so the time taken tells
nothing. Where no allowed answer comes within 5 seconds, Intermediate's choice is played and the log says so.

### 3.6 A tap

One goroutine, the shared `ui/gameloop`, owns the desk and the screen. A frame records the places on it that answer as it is drawn, so what is
drawn and what answers cannot differ. `Desk.Do` takes the act, the shared `sitting` saves what came of it, then the page is drawn from a
fresh view.

### 3.7 Clocks

A clock is worked out from the time a turn began; nothing counts down. It runs while a person sees their tiles or while the computer
chooses. It stands behind the curtain, between deals, during a question and while another page shows; players may choose that it runs while their hand is
covered. After five minutes without a touch the match pauses.

### 3.8 What is kept

| File | Holds |
|---|---|
| `~/.config/inkdomino/state.json` | the page showing, the choices for a new match, the look and the table |
| `~/.config/inkdomino/players.json` | the players with their names, handwriting included |
| `~/.config/inkdomino/games/` | a file for each match: who sat where, what was chosen, the seed, every action with the clocks after it, how it ended |
| `~/.config/inkdomino/notes/` | one file for the notes on each match |

Every file is written whole or not at all. One that cannot be read or that holds what the rules do not know is moved aside and
kept, its name ending in `.unread`; the front page says so.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/played`, `infrastructure/gamefiles` | a match as it is kept, whatever its rules; the files of matches and players |
| `application/gamebook`, `domain/rating` | the players with their ratings, worked out from the matches |
| `application/sitting`, `domain/gameclock` | a match being played: clocks, taking back, pausing, every action saved first |
| `application/gamedesk` | what every board game's app does the same: its pages, players, names, seats, lists, questions and what it remembers |
| `ui/gameroom`, `ui/gamepage`, `ui/spots` | every page that is the same in such an app; the head and foot of a page, seats, buttons, signs, the menu; what is drawn is what answers |
| `ui/gameloop` | the run: turns, taps, the pen, the clock and the computer beside them |
| `application/notebook`, `ui/writing`, `domain/ink`, `infrastructure/notebooks` | notes by hand; names written by hand |
| `ui/keys`, `domain/letters` | a name typed |
| `infrastructure/launch`, `statefile`, `awake`, `genicon`, `pngfile` | the start, the state kept, staying awake while a clock runs or a hand is in view, the launcher icon, the pictures |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, About and the licence |
| `testkit`, `testkit/deskkit`, `archtest` | golden images, the fake screen with a whole app on it, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| What is kept of a deal | the seed of the match | every hand and the order of the boneyard | one number cannot disagree with itself and no list or page can show a hand by accident |
| Chance | one number a match from the system, then a generator of the domain's own | the system asked for every tile | every state can be worked out again; the shuffle can be tested over every order |
| What an opponent is given | a value with no way back | the match with a promise not to look | a promise cannot be tested |
| Advanced | made-up deals played on | looking ahead with every hand open | it would play as if it saw all tiles |
| A made-up player | plays as Intermediate from its own observation | plays the best with all in view | nobody at a table plays so |
| Threads of an opponent | one | three of the four cores | taps and drawing keep the others; 500 deals were enough |
| A hand of many tiles | smaller tiles, then rows | scrolling | every tile is in sight at once |
| The table's page | the hand under the board in both layouts | the hand beside the board | a hand grows sideways |
| A look whose picture is missing | High contrast on white stands in | the app stops | a match can go on without ivory |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
