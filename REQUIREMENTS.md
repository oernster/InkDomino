# InkDomino: Requirements

What InkDomino does and is to do. Phase 1 is built; phases 2 and 3 are not. The rules of play and where each was read are in
RULES.md; a code such as F10 or L9 names a rule there. What was measured on a computer alone is said to be.

## 1. Introduction

### 1.1 Purpose

Dominoes for the reMarkable Paper Pro: five games for people round one tablet and against the computer. Nobody but its holder sees
a hand, the computer included. Every game is built in, with its rules, its opponents and its records.

### 1.2 Intended audience

Whoever plays on the tablet and whoever builds and maintains the app.

### 1.3 Scope

Three phases, each ending in a release. Work on one starts after the release before it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | Block, Draw, All Fives, All Threes and Partnership; 2 to 4 seats, each a person or the computer; passing the tablet with the hands covered; clocks, taking back, trying a move; saved games, results, local ratings; four looks; how to play |
| 2 | 1.1.0 | Review of a finished game, positions set up by hand, what the unseen tiles may be, the fourth computer opponent, copies out and in |
| 3 | 1.2.0 | Puzzles, lessons, reference, the probability laboratory, further games |

Won't this time:

- Mexican Train, Chicken Foot and Matador in 1.0.0 or 1.1.0: their rules have not been read and they need boards with many branches
  (FR-209 in phase 3).
- Sets above double-six before phase 3: none of the five games needs one.
- Teams in Draw or All Fives: the pages allow them but give no seat order; Partnership is the team game of 1.0.0.
- Calling out scores an opponent missed: the rules taken have no such rule and the app counts by itself (FR-055).
- Dragging a tile: a tap on the tile and a tap on the end do the same without redrawing on the way.
- Ratings for three or four players or for teams: no method was settled for them.
- Reading another program's files: no format of record for dominoes was found.

Out of scope (decided, not deferred):

- Play between two tablets or over a network; accounts, telemetry, payments, wagers.
- Official ratings, titles or a claim that a rule set is binding anywhere.
- Protection against somebody who reads the app's files: the tablet's keeper can.
- Animation of shuffling, sound, scrolling.
- Choosing the layout by hand: it follows the way the tablet is held (FR-003).
- A computer opponent that sees a hidden tile or changes a deal, at any strength.

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| Tile | Two halves, each with 0 to 6 pips; written [2-5]. A double has the same number twice |
| Set | The 28 tiles of double-six |
| Hand | The tiles one player holds |
| Boneyard | The tiles nobody holds, in an order fixed by the deal |
| Line | The tiles played, joined end to end |
| Open end | A place where a tile may be joined. Two open ends with the same number are two ends |
| Across | A double laid at right angles to its line |
| Spinner | The first double of a deal of All Fives, from which up to four arms go |
| Arm | One branch of a line with a spinner |
| Deal | One shuffle played to its end |
| Match | Deals played to a target |
| Blocked | Nobody can play |
| Rule set | One edition of one game's rules, with an ID such as `fives-pagat-1` |
| Table | Everything there is of a game: hands, boneyard and its order, line, score, clocks. Only the rules and the store read it |
| Observation | What one seat may know at one moment (FR-110) |
| Curtain | What covers a hand until its holder asks for it |
| Residue | What the panel still shows of an earlier picture |
| Cell | The side of half a tile on the board, in pixels. A tile is 2 cells by 1 |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- RULES.md, beside this file: 14 pages, their addresses, where they differ and what is taken
- The product plan InkDomino was begun from; appendix D follows its sections
- reMarkablePro-common: ARCHITECTURE.md, section 2
- InkBoard: REQUIREMENTS.md, section 2.3 (facts of the tablet), FR-030 and FR-043 (turning)

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside the other eInk apps. It takes its screen, menu, notebook, store, wake lock and test tools from
`reMarkablePro-common`, together with the pieces all five board games share: players, clocks, saved games and most of the pages round a
game. The table, the curtain, taking back among several people and trying a move are its own.

### 2.2 User classes

One to four players at one tablet. One of them may never have played; How to play serves them.

### 2.3 Operating environment

Measured, all but the last row, by the maintainer of the shared module:

| Fact | Value |
|---|---|
| Surface | 1620 x 2160 px upright, 2160 x 1620 px on its side, RGB565 |
| Processor and memory | Four Cortex-A53 cores at 1.8 GHz; 2 GB, about 1.4 GB of it free |
| Panel | A redraw of the whole surface in colour takes about 0.5 s; a black part changed without a flash |
| Sleep | Within seconds of the last touch every program stands still |
| Waking | The shared `awake.Keeper.After` woke the sleeping tablet less than a second late |
| Residue | Ink wiped less than 175 ms after it was drawn left a faint line, which drawing white over it did not clear |
| A full refresh | AppLoad has a message for it. After rubbing out it left faint marks where the picture was white. The shared `qtfb` client offers no call for it |
| What can be read of a domino hand after the curtain came down | **Not measured** (assumption A-1) |

What was measured on a computer, by laying lines out on the two boards as they are drawn (`internal/domain/laying`, with 1,000 lines of each kind). The room for the
next tile at every open end is counted in:

| Laid out | Upright board, 1540 x 1024 px, 1480 x 964 for the line | Board on its side, 1530 x 1130 px, 1470 x 1070 for the line |
|---|---|---|
| Deals of Block played at random to their end | All at 110 px a cell | All at 110 px a cell |
| Draw | 110 px 327, 100 px 380, 90 px 293 | 110 px 469, 100 px 443, 90 px 88 |
| All Threes | 110 px 630, 100 px 153, 90 px 217 | 110 px 697, 100 px 179, 90 px 124 |
| Partnership | 110 px 185, 100 px 422, 90 px 393 | 110 px 307, 100 px 572, 90 px 121 |
| All Fives, with its spinner | 110 px 31, 100 px 254, 90 px 355, 80 px 289, 70 px 67, 60 px 4 | 110 px 84, 100 px 407, 90 px 254, 80 px 197, 70 px 58 |
| Lines of all 28 tiles | 80 px at the least | 90 px at the least |
| A spinner with every other tile in one or two of its arms | 70 px at the least | 70 px at the least |

No two tiles lay over each other in any of them. Tiles changed their places at 97 of 10,219 actions of Block, 2,831 of 21,457 of Draw, 1,843 of 18,760 of All
Threes, 3,139 of 22,363 of Partnership and 4,162 of 19,930 of All Fives. The place a finger has for a tile that may be played was at least 132 px each way. Players who
choose their tiles do not play at random, so the shares are not those of real matches.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "InkDomino"; its folder is
  `/home/root/xovi/exthome/appload/inkdomino`.
- C-2: All application files live under `/home`.
- C-3: Go only: no Python, no C or C++, no web view. The computer opponents are written in Go; no outside engine is used.
- C-4: Clean architecture as in the other apps: ui -> application -> domain <- infrastructure, held by structural tests; domain and
  application at 100% coverage.
- C-5: Code another app needs too lives in `reMarkablePro-common`; nothing there is copied.
- C-6: The rules of play are pure domain code. No opponent, screen or store decides what is legal or what it scores.
- C-7: No user-specific data in source code, documentation or tests.
- C-8: No picture is released until its terms allow it to be passed on, commercially as well.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | A covered hand cannot be read from the panel (NFR-PANEL-001). Not known; the app says so (FR-098) | The maintainer, on the tablet, with three readers | Before FR-094 is built |
| A-2 | Half a tile of 70 px with pips of 13 px is told apart at arm's length | The user, on the tablet | The first drawings shown on the tablet |
| A-3 | The tablet plays on 500 made-up deals within 2 seconds, as a fifth of a computer's speed would (NFR-THINK-001) | A timing run on the tablet | The first build on the tablet |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. The number after it is the phase: 1 is 1.0.0, 2 is 1.1.0, 3 is 1.2.0.

### 3.1 Every screen

**FR-001 Front page** (Must, phase 1)
InkDomino shall show a front page with a tile for each of its parts: New game, Games, Players, Looks and How to play; from 1.1.0
Analyse; from 1.2.0 Study and Laboratory.
Acceptance: 1.0.0 shows five tiles; 1.2.0 shows eight.

**FR-002 Go on** (Should, phase 1)
Where an unfinished game is held, InkDomino shall show it above the tiles with its game, its players and its score.
Acceptance: with none held there is no such place; with two held the last one played shows.

**FR-003 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkDomino shall draw what is showing in the landscape layout for codes 1 and 2 and in the portrait
layout for codes 0 and 3, keeping the page and every entry. FR-096 says what becomes of a hand and of the tile chosen.
Acceptance: every page is drawn in both layouts; the shared run turns a page and taps a control of the new layout.

**FR-004 Corner menu** (Must, phase 1)
InkDomino shall offer in the shared corner menu: About, Licence, Close InkDomino and Back.
Acceptance: Close returns to the tablet's interface; a hand is covered before the menu shows.

**FR-005 No way to nowhere** (Should, phase 1)
If a button would lead nowhere at that moment, then InkDomino shall leave it out; an arrow at its end goes grey.
Acceptance: a test finds something behind every button of every page.

**FR-006 The key on the page** (Should, phase 1)
InkDomino shall explain each number or mark it draws on a board on the same page.
Acceptance: the total of the open ends stands beside the words "Open ends"; inspection of the golden images.

**FR-007 Saved at once** (Must, phase 1)
When the rules accept an action, InkDomino shall write it to the store before it draws what came of it.
Acceptance: the app ended after any action of a match opens with that action done.

**FR-008 Not saved** (Must, phase 1; the failure path of FR-007, FR-028 and FR-029)
If the write fails, then InkDomino shall leave the game as it was before the action and say on the screen that it could not be saved.
Acceptance: with the folder read-only a drawn tile is not shown; the same tile comes once the folder can be written.

**FR-009 Opens where it was** (Must, phase 1)
When InkDomino starts, it shall open at the page it was left on; a match opens as FR-095 says.
Acceptance: a test ends the program after each action of a match of each game; line, hands, boneyard, score and turn are the same.

**FR-010 A damaged file** (Must, phase 1; the failure path of FR-009)
If a saved match cannot be read or holds what the rules do not allow, then InkDomino shall set the file aside, say so and open the front page.
Acceptance: a file cut in half, one with an action the rules refuse and one of a rule set whose values changed are each set aside; the other matches still open.

**FR-011 Notes on a game** (Should, phase 1)
When a player taps Notes on a finished game, InkDomino shall open the shared notebook for that game.
Acceptance: a note is there after a restart. An unfinished game offers no Notes, since a note there could show one hand to another player.

**FR-012 Ink that cannot be saved** (Should, phase 1; the failure path of FR-011)
If a note cannot be saved, then InkDomino shall say so and keep the ink on the screen.
Acceptance: with the folder read-only the words are shown and the strokes stay.

### 3.2 A new game

**FR-015 Choosing a game** (Must, phase 1)
InkDomino shall list the five games on New game, each with one line of what it is, how many may play and what it is played to.
Acceptance: Partnership says 4 players; Block says 2 to 4 players, to 100 for two and to 61 for three or four.

**FR-016 Seats** (Must, phase 1)
When a player taps a seat, InkDomino shall let them put there a named player, a guest or the computer at one of its levels.
Acceptance: seats Player 1, the computer (Beginner), Player 2, the computer (Advanced) start a game of Partnership.

**FR-017 A number that does not fit** (Must, phase 1; the failure path of FR-016)
InkDomino shall offer an empty seat only where the game can be played without it.
Acceptance: the third and the fourth seat of Block may stay empty, the first and the second may not; Partnership has no empty seat. No number of players that does not fit can be
chosen.

**FR-018 Teams** (Should, phase 1)
Where the game is Partnership, InkDomino shall show on New game who plays with whom, opposite seats together.
Acceptance: seats 1 and 3 are Team 1, seats 2 and 4 are Team 2.

**FR-019 Rules as one whole** (Should, phase 1)
InkDomino shall offer a game's rule set as a whole; the target alone may be changed, to half or twice that of the rules.
Acceptance: All Fives for two offers 125, 250 and 500 and nothing for the size of a hand or the reserve.

**FR-020 As last time** (Should, phase 1)
When New game opens for a game played before, InkDomino shall fill in the seats, the target and the clock of its last match.
Acceptance: a test plays two matches of different games and finds each filled in as it was.

**FR-021 An unfinished game stays** (Must, phase 1)
When a new game begins, InkDomino shall keep every unfinished game.
Acceptance: three unfinished matches are all listed on Games after a fourth begins.

**FR-022 Rules kept with the game** (Should, phase 1)
InkDomino shall store with each match the ID of its rule set, its target and a number worked out from every value of the rules.
Acceptance: changing one value of a rule set without a new ID fails a test; a saved match opens with the rules it was begun with.

### 3.3 The set, the shuffle and the deal

**FR-025 The set** (Must, phase 1)
InkDomino shall hold each tile once, its lower number first, for any set from double-six to double-eighteen.
Acceptance: 28, 55, 91, 136 and 190 tiles for 6, 9, 12, 15 and 18; double-six holds 168 pips.

**FR-026 The shuffle** (Must, phase 1)
When a match begins, InkDomino shall take 64 bits from the system's own source of chance (Go's `crypto/rand`) and shuffle every deal of it from them: a Fisher and Yates shuffle
whose every choice is even, drawn from a generator of the app's own that those bits start.
Acceptance: with four tiles and a source that gives each of the 4 x 3 x 2 = 24 runs of choices once, all 24 orders come once each; the generator gives the numbers published for
it; a test finds that no other file asks for chance. A set has more orders than there are such starts, so not every order can come; which do is not known to favour anything.

**FR-027 No chance to be had** (Must, phase 1; the failure path of FR-026)
If the source of chance fails, then InkDomino shall deal nothing and say so.
Acceptance: a source that fails leaves no new match and the words "The tablet gave no chance to shuffle with, so nothing was dealt."

**FR-028 The deal is saved before it is shown** (Must, phase 1)
When a match begins, InkDomino shall write what its deals follow from to the store before it draws a frame of them.
Acceptance: where the match cannot be written no tile of it is shown; the app ended after the write opens on the same deal.

**FR-029 The order is fixed** (Must, phase 1)
When a player draws, InkDomino shall give them the next tile of the order the shuffle made and save the draw before the face is shown.
Acceptance: a test ends the program after every action and opens it again: the tiles are the same each time.

**FR-030 Nothing bends a deal** (Must, phase 1)
InkDomino shall give the dealer the set, the number of seats and the source of chance and nothing else.
Acceptance: a test over the dealer's signature; the levels of the opponents, the score and the players' names are not among its inputs.

**FR-031 Each tile once** (Must, phase 1)
InkDomino shall hold each tile of the set in one place after every action: one hand, the boneyard or the line.
Acceptance: 10,000 deals of each game played at random, checked after each action.

**FR-032 Who leads first** (Must, phase 1)
When the rules leave a lead to lot, InkDomino shall draw a seat evenly from the match's own chance and say on whom the lot fell.
Acceptance: rules B3, D2, F2 and T3. In Partnership's first deal the holder of [6-6] leads instead and has to lead it (L4).

**FR-033 A match given up** (Should, phase 1)
When a player gives up a match, InkDomino shall ask first, then keep it in Games as given up, with no winner.
Acceptance: "Keep playing" changes nothing; a match given up is a line in Games; it changes no rating and stands in no figures.

### 3.4 The rules every game shares

**FR-040 Joining a tile** (Must, phase 1)
When a player puts a tile on an open end, InkDomino shall join the half with the same number and make the other half the new open end.
Acceptance: [2-5] on an end of 5 leaves an end of 2; [0-3] on an end of 0 leaves 3; [4-4] on 4 leaves 4.

**FR-041 An action the rules do not allow** (Must, phase 1; the failure path of FR-040)
If an action is not among those the rules allow at that moment, then InkDomino shall refuse it and change nothing.
Acceptance: for each game, every tile at every end in 1,000 positions: just those of the list of allowed actions are taken.

**FR-042 Two ends with one number** (Must, phase 1)
InkDomino shall tell open ends apart by an ID of their own, never by their number.
Acceptance: ends 4 and 4: [4-6] offers two places and each gives a different line.

**FR-043 Passing** (Must, phase 1)
Where the rules allow a player to pass, InkDomino shall show Pass; at every other time Pass is not on the page.
Acceptance: Block with ends 3 and 5: the hand [1-2] [3-4] shows no Pass; the hand [1-2] [0-6] shows it.

**FR-044 The end of a deal** (Must, phase 1)
When a player has played every tile, when every seat has passed in turn or when no tile outside the line holds the number of any open end
and none may be drawn, InkDomino shall end the deal.
Acceptance: both ends 4 with all seven fours played ends a deal of Block at once; in Draw it goes on while more than two tiles are in the
boneyard (D8).

**FR-045 Points once** (Must, phase 1)
InkDomino shall keep each score as an entry with its deal, its action and its reason and work out every total from the entries.
Acceptance: opening a match again after any action, 100 times, leaves the totals as they were.

**FR-046 The count after a deal** (Should, phase 1)
When a deal ends, InkDomino shall show every hand with its pips and the sum that gave the score.
Acceptance: case B-3 shows "11 + 9 - 4 = 16".

**FR-047 The end of a match** (Must, phase 1)
When a seat or a team reaches the target, InkDomino shall end the match, name the winner, show what each deal brought and offer a rematch.
Acceptance: Block for two at 94 to 88: a deal worth 6 to the first ends it at 100. Four who play Partnership again begin as rule L12 says.

### 3.5 The five games

**FR-050 Block** (Must, phase 1)
InkDomino shall play Block by rules B1 to B13.
Acceptance: cases B-1 to B-5 of RULES.md give 17, 7, 16, nothing and 10; three players are dealt 5 tiles each and 13 stay out.

**FR-051 Draw** (Must, phase 1)
InkDomino shall play Draw by rules D1 to D10.
Acceptance: cases D-1 to D-5 allow just what the table names; four players are dealt 6 each and 4 make the boneyard.

**FR-052 The two tiles nobody draws** (Must, phase 1; the failure path of drawing)
If the boneyard of Draw is down to two tiles, then InkDomino shall show no Draw.
Acceptance: case D-3 shows Pass and no Draw.

**FR-053 Drawing them all** (Could, phase 1)
Where the line of Draw is blocked and more than two tiles are in the boneyard, InkDomino shall offer to draw them all with one tap.
Acceptance: case D-4: one tap draws seven tiles; the log holds seven draws.

**FR-054 The spinner** (Must, phase 1)
InkDomino shall let All Fives branch from the first double played and from no other, its two ends opening once both its long sides are covered.
Acceptance: after move 4 of the nine in RULES.md the open ends are two; after move 5 they are four; the [4-4] opens none.

**FR-055 Scoring in All Fives** (Must, phase 1)
When a tile is played in All Fives, InkDomino shall add the open ends by rules F8 to F11 and score a multiple of five at once.
Acceptance: the nine moves of RULES.md total 5, 6, 10, 5, 5, 10, 15, 5 and 8 and score 5, 0, 10, 5, 5, 10, 15, 5 and 0; a total of 0 scores nothing.

**FR-056 Drawing in All Fives and All Threes** (Must, phase 1)
While a hand has a tile that fits, InkDomino shall offer no drawing in these two games; a drawn tile that fits is the one to be played.
Acceptance: ends 1 and 6, hand [2-3], boneyard [4-5], [0-0], [6-2], [1-1]: three draws, then only [2-6] may be played; one tile is left.
The player still chooses the end where it fits two.

**FR-057 The end of a deal of All Fives** (Must, phase 1)
When a deal of All Fives ends, InkDomino shall score it by rules F12 to F17.
Acceptance: opponents left with 3 and 4 pips give 5; [1-2] alone gives 5; [1-1] alone gives 0; blocked at 4, 4 and 13 pips each of the first two scores 5.

**FR-058 The target reached in play** (Must, phase 1)
When a score in play reaches the target of All Fives or All Threes, InkDomino shall end the match there and count no tile left in a hand.
Acceptance: at 240 of 250 a total of 10 ends the match; at 58 of 61 a total of 12 ends All Threes at 62.

**FR-059 All Threes** (Must, phase 1)
InkDomino shall play All Threes by rules T1 to T11.
Acceptance: cases T-1 to T-7 score 1, 2, 0, 6, 6, 0 and 4; a blocked deal scores nothing.

**FR-060 Partnership** (Must, phase 1)
InkDomino shall play Partnership by rules L1 to L13.
Acceptance: the worked hand of RULES.md, tile by tile: every pass in it is the only action allowed, it ends blocked and Team 1 scores 46.

**FR-061 Equal teams** (Must, phase 1; the failure path of FR-060)
If a deal of Partnership is blocked with the teams' pips equal, then InkDomino shall score nothing and pass the lead to the right.
Acceptance: 12 + 9 against 20 + 1: no score.

**FR-062 Said to be own** (Should, phase 1)
Where a rule is marked Own in RULES.md, InkDomino shall say on that game's page of rules that the source leaves it open and what is played here.
Acceptance: All Threes says so of its target, of a blocked deal and of tiles left.

### 3.6 The board

Upright, the names stand at the top, then the board (1540 x 1024 px), a row for what the frames mean and the open ends, one row of buttons, the hand (1540 px wide) and the foot. On its
side, the board (1530 x 1130 px) has the hand under it; the names, what is said and the buttons are in a column at the right. The cloth goes 30 px beyond the room for the line on each side.

**FR-070 Runs** (Must, phase 1)
InkDomino shall lay a line in level runs three cells apart, from the first tile to the right and down, to the left and up.
Acceptance: 1,000 random games of each kind in both layouts: no tile lies over another and none leaves the board.

**FR-071 Doubles and bends** (Must, phase 1)
InkDomino shall lay a double across its run where at least three cells are left before the edge and the tile before it did not turn the line; elsewhere it lies along the line. Only a tile that lies along the line may turn it.
Acceptance: a double with two cells left lies along; no line leaves a double across by its short side but at the spinner. The count of a
double at an end is the same either way (rule F9).

**FR-072 Size** (Must, phase 1)
InkDomino shall draw the board at the largest cell of 110, 100, 90, 80, 70, 60 and 50 px at which every tile and the place for the next tile
at each open end fit.
Acceptance: all 28 tiles in one line fit at 80 px or more upright and at 90 px or more on its side; a spinner with every other tile in one or two arms fits at 70 px or more. A tile that
lies is looked at, not tapped; what is tapped keeps to FR-077 and FR-080.

**FR-073 Tiles stay where they are** (Should, phase 1)
While the next tile fits, InkDomino shall leave every tile of the board in its place.
Acceptance: a test compares the places of the tiles before and after each action of 1,000 games.

**FR-074 Laid anew** (Should, phase 1; the failure path of FR-073)
If the next tile does not fit, then InkDomino shall lay the whole line anew, by moving it at the same size where that is enough, else at the next size down.
Acceptance: the IDs and the numbers of the open ends are the same before and after; the last tile played carries its mark (FR-079).

**FR-075 A line with a spinner** (Must, phase 1)
While All Fives has a spinner, InkDomino shall give each of its four arms a quarter of the board: right and down, down and left, left and up, up and right.
Acceptance: as FR-070 with four arms, each up to 27 tiles long.

**FR-076 Where a tile may go** (Must, phase 1)
When a player chooses a tile, InkDomino shall draw the outline of that tile at each open end it fits, numbered where there are two or more.
A tile that fits in one place alone is laid there at once (FR-082).
Acceptance: [4-6] at ends 4 and 4 shows two outlines, 1 and 2, with one button for each number.

**FR-077 A place to touch** (Must, phase 1)
InkDomino shall take a tap within 45 px of an outline as a tap on the nearest one.
Acceptance: over deals of every game played at random, every place to touch is at least 90 px each way and no two of one tile meet; the least measured was 132 px. The numbered
buttons of FR-076 are at least 90 px high and serve where a finger is unsure.

**FR-078 The open ends in figures** (Should, phase 1)
InkDomino shall show the numbers at the open ends; where the game scores in play their total and what the last tile scored as well.
Acceptance: Draw: "Open ends: 3 and 4". All Fives after move 7 of the nine: "Open ends: 2 + 3 + 10 = 15" and "+15" beside the player.

**FR-079 The last tile** (Should, phase 1)
InkDomino shall mark the last tile played with a frame until the next is played and say so under the board.
Acceptance: one tile of the board has it, in every look: yellow within black, in Colour white within black since its tiles are yellow.

### 3.7 The hand and a turn

**FR-080 The hand** (Must, phase 1)
InkDomino shall show all tiles of the hand at once, however many there are.
Acceptance: in both layouts a row of tiles 180, 160, 140 or 120 px wide, the largest at which they fit side by side: 8 tiles at 180 px, 10 at 140, 11 at 120. More lie in rows
at 96 px. A test lays hands of 1 to 21 tiles; 21 is the most a hand can hold (RULES.md, section 6).

**FR-081 The order of a hand** (Should, phase 1)
InkDomino shall show a hand in the order of its numbers, by what fits when a player asks for that in the menu; never in the order it was dealt.
Acceptance: two deals of the same tiles in another order give the same picture.

**FR-082 Playing a tile** (Must, phase 1)
When a player has chosen a tile and an end, InkDomino shall show the tile there and offer Play and Take it up.
Acceptance: nothing is saved as played before Play; Take it up leaves the game as it was.

**FR-083 A tile that fits nowhere** (Should, phase 1; the failure path of FR-076)
If a chosen tile fits no open end, then InkDomino shall say so and name the open numbers.
Acceptance: [1-2] at ends 3 and 5 gives "The 1-2 does not fit: the ends are 3 and 5."

**FR-084 Drawing** (Must, phase 1)
Where the rules allow a player to draw, InkDomino shall show Draw with the number of tiles that may still be drawn.
Acceptance: Draw for two shows "Draw (12 left)" at the start of a deal; the other players are told only that a tile was drawn.

**FR-085 The other hands** (Must, phase 1)
InkDomino shall show of each other hand how many tiles it holds.
Acceptance: no face of another hand is drawn before the deal ends (FR-046).

**FR-086 Passing by itself** (Could, phase 1)
Where the players choose so on New game, InkDomino shall pass for a player who can do nothing else and say so on the next page.
Acceptance: off at first; on, a blocked player's turn needs no handing over. The rules make the pass public, so it tells nothing new.

### 3.8 Passing the tablet

**FR-090 The curtain** (Must, phase 1)
Where two or more people play, InkDomino shall begin each person's turn with their hand covered, their name on the cover and one button, "Show my tiles".
Acceptance: a tap anywhere else shows nothing; the board and the score stay in view, since they are public.

**FR-091 Covered before all else** (Must, phase 1)
When a person's turn ends, InkDomino shall draw the curtain over their hand in the first frame after their tap, before the computer moves and before any other page.
Acceptance: a fake screen's first frame after Play, Pass, the corner menu, Back, Notes and Close holds no tile face in the place of the hand.

**FR-092 Covered when it is left** (Must, phase 1)
When a hand has been in view for 60 seconds without a touch, InkDomino shall cover it and say why.
Acceptance: with a clock moved by hand the curtain is down after the minute, not before; a touch begins it anew. The tablet is held awake for that minute, since it sleeps
sooner and its panel keeps the picture (NFR-AWAKE-001).

**FR-093 Covered too late** (Should, phase 1; the failure path of FR-092)
If the tablet slept while a hand was in view, then InkDomino shall cover the hand at the first moment it runs again and say on the curtain that the tiles were left in view.
Acceptance: a clock that jumps by more than 65 seconds gives "The tablet slept with these tiles in view. They are covered only now."

**FR-094 Clearing the panel** (Should, phase 2)
When the curtain is drawn, InkDomino shall clear the place of the hand by the way that passed NFR-PANEL-001 and only then offer "Show my tiles".
Acceptance: the button is not on the panel before the last clearing frame was handed over. In phase 1 the curtain is drawn once over the hand and nothing more is done; FR-098 holds.

**FR-095 Never a hand first** (Must, phase 1)
When InkDomino opens or a saved game is opened, it shall show the curtain and no hand.
Acceptance: the first frame of every saved state of every game with two or more people holds no tile face outside the line.

**FR-096 Turned while a hand shows** (Must, phase 1)
If the tablet is turned while a hand is in view and two or more people play, then InkDomino shall draw the new layout with the hand covered.
Acceptance: a test turns a fake screen; the next frame holds the curtain and the tile chosen is no longer.

**FR-097 Nothing kept of a hand** (Must, phase 1)
InkDomino shall keep the tiles of a hand and the order of the boneyard out of its log, the list of games, its state and every picture it draws while they are covered.
Acceptance: two matches with other hands that look the same from outside give frames equal pixel for pixel, equal logs and equal files but for the number the deals follow from, which is in the
match's own file.

**FR-098 What the panel may still show** (Must, phase 1)
Until a way of clearing has passed NFR-PANEL-001, InkDomino shall say on the page that sets up a match of two or more people that whoever looks closely may make out tiles after they
are covered.
Acceptance: the words show with two people and not with one; How to play says that it was not measured.

**FR-099 One person at the table** (Should, phase 1)
Where one person plays against the computer, InkDomino shall show their hand without a curtain unless they ask for one on New game.
Acceptance: no tap is needed between the computer's turn and their own.

**FR-100 Two people facing** (Could, phase 1)
Where two people choose "Turn the page to whoever plays", InkDomino shall draw each turn upright for the one whose turn it is.
Acceptance: the second player's page is the first's turned by 180 degrees, taps with it; it is a choice, beside FR-003.

### 3.9 What a player at the table may see

The boundary has three walls, each with a test that fails when it is broken.

**FR-110 The observation** (Must, phase 1)
InkDomino shall give for a seat an observation made of nothing but: the rule set, the target, the scores, the seat, the seats' order and teams, whose turn it is, the
line with its open ends, the seat's own hand, the number of tiles in each hand and in the boneyard, the actions that seat may take
now and the public events of the match.
A public event names a lead by lot, a tile and its end, a pass, that a tile was drawn, the score of a deal and the hands laid open at a deal's end. The faces a seat drew
itself are in its hand; the event says only that it drew.
Acceptance: the first wall. A test goes through the type: it holds only numbers, words, truth values, lists and structs of these, never a pointer, a
function, an interface, a channel or a map; no field has a type of the package that holds the table.

**FR-111 An opponent is given that alone** (Must, phase 1)
When it is a computer's turn, InkDomino shall ask it with the observation of its seat, a level, a seed and a budget and nothing else.
Acceptance: the second wall. A structural test: the package of the opponents imports neither the package of the table, the dealer, the store nor the screens, directly or through
another; planting one such import fails it.

**FR-112 Twins** (Must, phase 1)
InkDomino shall choose the same action for the same observation, seed and number of samples, whatever the hidden tiles are.
Acceptance: the third wall. For each game and each level, 1,000 positions: the test swaps tiles at random among the other hands and the boneyard, keeping how many each
holds. The two observations are equal; the actions are equal; the estimates are equal. A planted opponent that is handed one hidden tile
fails the test. The budget is counted in samples there, not in time, so a slower run changes nothing.

**FR-113 Nothing between partners** (Must, phase 1)
Where two computers or a person and a computer are partners, InkDomino shall give neither anything of the other's hand.
Acceptance: FR-112 with the partner's tiles swapped as well; no text on a page tells one partner what the other thinks.

**FR-114 What an action proves** (Must, phase 1)
InkDomino shall take from a pass or a draw only what the rule set makes certain (RULES.md, section 9), about the tiles a hand held at that moment.
Acceptance: Block, ends 3 and 5, Player 2 passes: Player 2 holds none of the 13 tiles with a 3 or a 5 for the rest of the deal. All Threes, ends 3 and 5, Player 2 draws three tiles and
plays the third: the first two drawn hold neither 3 nor 5. Draw, ends 3 and 5, Player 2 draws once and plays [3-6]: nothing is known of the hand before the draw. All Fives, Player 2 passed
and draws later: a tile drawn since may hold a 3.

**FR-115 Made-up deals** (Must, phase 1)
When an opponent weighs an action, InkDomino shall deal the unseen tiles anew among the hidden places in keeping with FR-114 and play those made-up deals on.
Acceptance: over 10,000 samples of a position with 4 unseen tiles, each deal that FR-114 allows comes and no other; each comes within 5% of an even share. Every made-up player goes by its own hand and by
what the table shows.

**FR-116 No deal possible** (Should, phase 1; the failure path of FR-115)
If no deal of the unseen tiles is in keeping with what was seen, then InkDomino shall choose as Intermediate does. Whether there is one is counted, not tried for.
Acceptance: a planted contradiction in the events; the choice is legal and the log says that it fell back, without a tile.

### 3.10 The computer opponents

**FR-117 Three levels** (Must, phase 1)
InkDomino shall offer Beginner, which chooses evenly among its actions; Intermediate, which weighs points, pips, the numbers it keeps and what the next player lacks; Advanced, which
plays made-up deals on (FR-115).
Acceptance: over 2,000 deals each of Block, Draw and All Fives for two, seats changed after each, Intermediate scores more than Beginner and Advanced more than Intermediate, each by more than two standard
errors. `tests/strength` holds it on every run of the gate with fewer samples.

Measured on a computer over 2,000 deals each with 500 made-up deals for each choice: points a deal the higher level scored more, with the standard error. With three or more players the
two levels sit in turn and change seats with the same deal:

| Game, players | Intermediate against Beginner | Advanced against Intermediate |
|---|---|---|
| Block, 2 | 4.10 (0.18) | 1.25 (0.15) |
| Block, 3 | 4.42 (0.38) | 0.16 (0.29); over 40,000 deals 0.74 (0.07) |
| Block, 4 | 6.36 (0.58) | 1.97 (0.52) |
| Draw, 2 | 20.50 (0.49) | 9.78 (0.52) |
| Draw, 3 | 20.86 (0.57) | 4.58 (0.57) |
| Draw, 4 | 16.13 (0.67) | 5.36 (0.66) |
| All Fives, 2 | 32.07 (0.66) | 16.92 (0.71) |
| All Fives, 3 | 30.92 (0.77) | 8.92 (0.81) |
| All Fives, 4 | 24.67 (0.90) | 7.23 (0.85) |
| All Threes, 2 | 4.84 (0.14) | 3.19 (0.16) |
| All Threes, 3 | 3.52 (0.15) | 1.24 (0.14) |
| All Threes, 4 | 3.97 (0.14) | 1.68 (0.15) |
| Partnership, 4 | 6.91 (0.43) | 5.60 (0.41) |

In Block with three players Advanced is the stronger only by a little: 2,000 deals did not show it, 40,000 did. How any level does against people was not measured.

**FR-118 Strength in words** (Should, phase 1)
InkDomino shall say wherever a level is chosen that its strength is approximate and that every level sees only what a player may see.
Acceptance: inspection of the golden images; no level carries a rating number.

**FR-119 Checked like anybody** (Must, phase 1)
When an opponent answers, InkDomino shall pass its action through the same rules as a person's.
Acceptance: an opponent that answers with a tile it does not hold is refused (FR-041) and FR-120 follows.

**FR-120 No answer** (Must, phase 1; the failure path of FR-111)
If an opponent gives no allowed action within 5 seconds, then InkDomino shall play for it what Intermediate would and write in the log that it did.
Acceptance: an opponent that never answers and one that answers wrongly: the game goes on in each case.

**FR-121 Stopped** (Must, phase 1)
When the match is left, taken back or changed while an opponent thinks, InkDomino shall stop it within 200 ms and drop its answer.
Acceptance: an answer that carries the number of an earlier state changes nothing.

**FR-122 No hint in the time taken** (Could, phase 1)
InkDomino shall show a computer's action no sooner than 1 second after its turn began, whether it had one action or many.
Acceptance: a test with a fake clock over a forced action and a free one.

**FR-123 Computers alone** (Could, phase 1)
Where every seat is a computer, InkDomino shall play on one action for each tap on Next, with every hand covered.
Acceptance: a match of four computers ends with a winner and changes no rating.

**FR-124 Expert** (Should, phase 2)
InkDomino shall offer a fourth level, called experimental, that weighs what each player could know at each later turn rather than made-up deals played as if all lay open.
Acceptance: as FR-117 against Advanced; if it is not stronger, then it is not released.

### 3.11 Clocks, taking back, trying

**FR-125 Clocks** (Should, phase 1)
Where the players choose a clock on New game, InkDomino shall give each seat a time for the match: 10 minutes with 5 seconds added for each turn or 20 minutes with 10; at first there is none.
Acceptance: 10 minutes with 5 seconds added: a turn of 20 seconds leaves 9 minutes 45 seconds.

**FR-126 When a clock runs** (Should, phase 1)
InkDomino shall run a person's clock from "Show my tiles" to the tap that ends the turn, draws included; the players may choose on New game that it runs from the moment
the tablet is theirs.
Acceptance: no clock runs behind the curtain, between deals or while a taking back is being asked.

**FR-127 Time out** (Should, phase 1)
When a clock runs out, InkDomino shall end the match as lost for that seat and its team, with no points made up.
Acceptance: with three or four single players the match ends with the scores as they stand; the highest of the others wins; where two of them share it nobody does.

**FR-128 Closed or asleep** (Should, phase 1; the failure path of FR-125)
If the app was closed or the tablet slept while a clock ran, then InkDomino shall stand paused at the last saved time and say so.
Acceptance: a test with a clock that jumps by 90 seconds.

**FR-130 Taking back** (Should, phase 1)
When a player of a casual game asks to take back their last action, InkDomino shall ask every other person whose turn has come since and undo it if all agree.
With nobody to ask it is undone at once.
Acceptance: line, hands, score, turn and clocks are as before; the question names the tile that was played and no other.

**FR-131 What cannot be taken back** (Should, phase 1; the failure path of FR-130)
If a tile was drawn or a hand laid open since the action, then InkDomino shall offer no taking back.
Acceptance: a draw cannot be undone; after a draw of any player no earlier action can. The boneyard keeps its order.

**FR-132 Told apart** (Should, phase 1)
When an action was taken back, InkDomino shall mark the match as one with takings back and leave it out of the ratings.
Acceptance: the mark is on its line in Games; a computer asked again is given the observation of the earlier moment, which holds nothing of what was taken back.

**FR-133 Trying a move** (Should, phase 1)
When a player taps Try a move, InkDomino shall let them lay tiles on a copy of the line, headed "Trying": first one of their own, then for each player after them any tile they cannot see or a pass.
Acceptance: the app proposes no tile for another player; a tile of the boneyard and one of another hand are offered alike; where somebody would have no tiles left the trying ends. "Back to the
game" shows the match as it was.

**FR-134 From trying to playing** (Should, phase 1)
When a player taps Play on a tried line, InkDomino shall play its first tile in the match.
Acceptance: the button names that tile; nothing else that was tried is played. The match cannot have gone on meanwhile, since whatever changes it ends the trying.

**FR-135 Rated matches stand alone** (Should, phase 1)
While a rated match is under way, InkDomino shall offer neither Try a move nor taking back; it may be made casual for good from the menu, after a question.
Acceptance: neither button is on the page; after the change the match changes no rating. The tablet cannot tell who answers the question.

### 3.12 Players, results, games

**FR-140 Players** (Must, phase 1)
InkDomino shall keep the players by the shared list of players, with a guest for whoever wants no entry.
Acceptance: Player 1 renamed keeps every result; a guest has none.

**FR-141 Ratings** (Should, phase 1)
When a rated match of two named people ends, InkDomino shall change both ratings by the shared method, one for each game, timed and untimed apart.
Acceptance: 1200 each: 1216 and 1184; a second result opened again changes nothing. The page says that a rating holds on this tablet only.

**FR-142 What is not rated** (Should, phase 1; the failure path of FR-141)
If a match had a guest, a computer, more than two seats, a taking back or no finish, then InkDomino shall leave the ratings alone and say why.
Acceptance: a test for each of the five. A match of more than two seats offers no choice of rated.

**FR-143 Results** (Should, phase 1)
InkDomino shall show for each player, by game and number of players: matches, wins, deals, deals won, deals blocked and points a deal; matches with the
computer by its level, apart.
Acceptance: the numbers equal a count of the saved matches.

**FR-144 Games** (Must, phase 1)
InkDomino shall list the saved games, the latest first, to be chosen by game, by player and by finished or not.
Acceptance: a line names the game, the players, the score and the day it began; nothing of a hand (FR-097). A line has room for three names: of four players it names two "and two others".

**FR-145 Looking through a finished match** (Should, phase 1)
When a player opens a finished match, InkDomino shall show it action by action with arrows, from deal to deal with buttons, every hand covered until they tap "Lay the hands open".
Acceptance: the head counts the actions of the deal showing; an unfinished match offers none of it.

**FR-146 Taking a match away** (Should, phase 1)
When a player asks in the menu to delete an unfinished match, InkDomino shall ask first. A finished match and a player stay: every figure and rating is worked out from them.
Acceptance: "No, keep it" leaves every file as it was.

### 3.13 Looks

**FR-150 Four looks** (Must, phase 1)
InkDomino shall offer four sets of tiles: Ivory with a back of dark wood and a brass pin, Walnut, Plain and Colour.
Acceptance: Plain has pips in a pure colour for each number; Colour is blue pips on yellow with a black border, on a white table, with no picture. A test draws every one of the 28 tiles both
ways round in each.

**FR-151 The pips are drawn, not painted** (Must, phase 1)
InkDomino shall draw the pips by code over a face without any.
Acceptance: a test counts the pips of every half of every tile in every look at every size from the drawn frame.

**FR-152 One back** (Must, phase 1)
InkDomino shall draw the back of every tile of a look from one picture, with the same shadow and place.
Acceptance: the backs of all 28 tiles are equal pixel for pixel.

**FR-153 Told without colour** (Should, phase 1)
InkDomino shall tell a chosen tile, a place to play and the last tile apart by border, dashes and number.
Acceptance: review of the golden images in greyscale.

**FR-154 Numbers for pips** (Should, phase 1)
Where a player chooses Numbers in Looks, InkDomino shall draw a figure on each half in place of its pips, .78 of the half in size.
Acceptance: at a cell of 50 px, the smallest there is, the text is 39 px; every figure lies inside its half.

**FR-155 Tables** (Should, phase 1)
InkDomino shall offer the table in green felt, dark wood and plain white, apart from the tiles. Colour always lies on white.
Acceptance: in each of the nine pairs a tile stands out from its table by its edge; seen on a computer, not yet on the tablet.

**FR-156 A picture that is missing** (Should, phase 1; the failure path of FR-150)
If a picture of a look or a table cannot be read, then InkDomino shall draw Colour tiles on white and write it in the log.
Acceptance: with each picture taken away the match goes on and every pip can be counted.

**FR-157 Seen before it is chosen** (Could, phase 1)
InkDomino shall show on Looks a line of nine tiles in the look and on the table chosen, with each other look beside it.
Acceptance: inspection of the golden images.

### 3.14 How to play

**FR-160 The rules of each game** (Must, phase 1)
InkDomino shall give for each game its rules in plain words with drawn examples, reached from New game and from the board.
Acceptance: each drawn example is made from a position the rules code plays; from the board the hand is covered first (FR-091).

**FR-161 Whose rules** (Should, phase 1)
InkDomino shall name in How to play the source of the rules and its address; it says that others play otherwise.
Acceptance: the page names Pagat and the three differences players of All Fives meet most: tiles for two, the reserve, the spinner.

**FR-162 First steps** (Should, phase 1)
InkDomino shall tell on one page each what a tile, a blank, a double, an end, a pass, the boneyard and a spinner are.
Acceptance: eight pages, each with a drawing: one for each and one for a turn.

**FR-163 About this app's fairness** (Should, phase 1)
InkDomino shall say in How to play how tiles are shuffled, what the computer sees and what the curtain can and cannot hide, the app's files included.
Acceptance: the words match FR-026, FR-110 and FR-098; they say that whoever opens the match's file can work out every hand.

### 3.15 Phase 2: review and positions

**FR-170 Review of a match** (Must, phase 2)
When a player opens a finished match in Analyse, InkDomino shall show each decision with what that seat could see then.
Acceptance: FR-112 holds for the review: swapping hidden tiles changes no figure of it.

**FR-171 Two ways of looking** (Must, phase 2)
InkDomino shall mark every page of Analyse either "As seen then" or "All hands open".
Acceptance: no figure of the first is on a page of the second.

**FR-172 The choices weighed** (Must, phase 2)
InkDomino shall list for a decision each allowed action with its points at once, the pips it sheds and what made-up deals gave on average, with their number and
standard error.
Acceptance: two actions closer than two standard errors are called "about the same".

**FR-173 Cut short** (Must, phase 2; the failure path of FR-172)
If a review is stopped, then InkDomino shall keep what is finished and leave the rest as "not weighed".
Acceptance: stopped after 3 of 9 decisions: three have figures.

**FR-174 The tiles of the set** (Should, phase 2)
InkDomino shall show the 28 tiles as a triangle, each played, held, unseen or shut out for a named seat (FR-114).
Acceptance: after a pass at 3 and 5 thirteen tiles are shut out for that seat, less those in view.

**FR-175 What a pass told** (Should, phase 2)
InkDomino shall say in words what each pass and draw made certain and what it only suggests.
Acceptance: in Draw a draw is said to make nothing certain.

**FR-176 A position set up** (Must, phase 2)
When a player sets up a position, InkDomino shall take a game, a line, a hand, the numbers of tiles of the others and the score.
Acceptance: the position plays on by the rules and can be weighed.

**FR-177 A position that cannot be** (Must, phase 2; the failure path of FR-176)
If a tile stands twice, an end does not match or the numbers do not add up to 28, then InkDomino shall say which and keep what was set.
Acceptance: a test for each.

**FR-178 A whole copy** (Should, phase 2)
When a player asks for a whole copy, InkDomino shall write every match with its deals to one file on the tablet, named "private", in a format with a version.
Acceptance: read back, every match is byte for byte the same.

**FR-179 A copy to show others** (Should, phase 2)
When a player asks for a copy to show, InkDomino shall write one match without hands nobody laid open and without the order of the boneyard.
Acceptance: an unfinished match gives none; a test finds no unseen tile in the file.

**FR-180 Bringing a copy in** (Should, phase 2)
When a player brings a whole copy in, InkDomino shall check its version, every action by the rules and FR-031 before it writes anything.
Acceptance: matches brought in change no rating.

**FR-181 A copy that is refused** (Should, phase 2; the failure path of FR-180)
If a check fails, then InkDomino shall leave all it holds as it was and name the first fault.
Acceptance: a file over 20 MB, a tile twice, an unknown rule set and a path outside the folder.

**FR-182 Results as a table** (Could, phase 2)
InkDomino shall write the results of FR-143 as a CSV file when asked.
Acceptance: the sums equal the page.

### 3.16 Phase 3: study, laboratory, further games

**FR-190 Puzzles** (Must, phase 3)
InkDomino shall show puzzles, each marked "All hands open" or "Your hand only", with its rules, its goal and an explanation.
Acceptance: a test plays every answer by the rules; an open puzzle's answer is proved by trying every line of play.

**FR-191 Several good answers** (Must, phase 3; the failure path of FR-190)
If more than one answer reaches the goal, then InkDomino shall accept each.
Acceptance: the data name them all; a test finds no other.

**FR-192 Lessons** (Should, phase 3)
InkDomino shall offer lessons on counting numbers, keeping numbers, blocking, scoring in fives, passing and partners, each played on a board.
Acceptance: each ends in a position the reader plays.

**FR-193 Own puzzles and marks** (Could, phase 3)
When a reader keeps a decision of a review, InkDomino shall put it among their own puzzles with their notes.
Acceptance: it is there after a restart.

**FR-194 Reference** (Should, phase 3)
InkDomino shall tell of Chinese dominoes, of European sets, of the games of the Caribbean and Latin America and of what tiles were made of, in the sentences of named sources.
Acceptance: a test compares each sentence with its recorded source; a legend is called one; Chinese sets are not said to follow the rule of FR-201.

**FR-200 How likely** (Must, phase 3)
When a reader sets the unseen tiles N, those that would do K and the tiles taken h, InkDomino shall show the chance of at least one as 1 - C(N - K, h) / C(N, h).
Acceptance: 21, 4 and 7 give 0.832749, the same as by counting all 116,280 hands; 14, 3 and 1 give 0.214286; K of 0 or h of 0 gives 0; K = N gives 1 for h of 1 or more.

**FR-201 The set in numbers** (Should, phase 3)
InkDomino shall show for a set up to double-n its tiles (n + 1)(n + 2) / 2, those with one number n + 1 and those with either of two numbers 2(n + 1) - 1.
Acceptance: 28, 7 and 13 for double-six; 91, 13 and 25 for double-twelve.

**FR-202 Out of range** (Must, phase 3; the failure path of FR-200)
If K or h is above N, then InkDomino shall leave the setting at N and say so.
Acceptance: a test on each.

**FR-203 Hands hang together** (Should, phase 3)
InkDomino shall work out the chances of two hands at once by dealing both, never by multiplying the chance of each.
Acceptance: 4 unseen tiles, 1 of them wanted, two hands of 2: the chance that neither holds it is 0; the product would say 0.25.

**FR-204 Trying it many times** (Should, phase 3)
When a reader runs a trial, InkDomino shall show the share, the number of deals, the standard error and the seed and stop when asked.
Acceptance: the same seed gives the same share; its chance comes from a source of its own, never the dealer's (FR-026).

**FR-205 Dominoes as a graph** (Could, phase 3)
InkDomino shall show the tiles as lines between seven numbers and a line of dominoes as a walk along them.
Acceptance: all 28 tiles of double-six make one closed line; double-five, whose numbers each meet an odd number of others, does not.

**FR-206 Jamaican Partner** (Should, phase 3)
InkDomino shall offer Partner dominoes as played in Jamaica, to six wins against none.
Acceptance: read again on its page and laid down as rules with worked cases before it is built.

**FR-207 Fives and Threes** (Should, phase 3)
InkDomino shall offer Fives and Threes, to exactly 61.
Acceptance: 15 at the ends scores 8; at 58 a score of 4 counts nothing.

**FR-208 Larger sets** (Could, phase 3)
Where a game uses a set above double-six, InkDomino shall lay it out by FR-070 to FR-077 or turn the board in pages, each open end named on every page.
Acceptance: worked out first as section 2.3 does; no such figure exists yet.

**FR-209 Mexican Train, Chicken Foot, Matador** (Could, phase 3)
InkDomino shall offer each of these once a rule set for it is chosen, read and laid down with worked cases.
Acceptance: none is on New game before that.

### 3.17 Non-functional requirements

| ID | Priority, phase | Requirement | Measured by |
|---|---|---|---|
| NFR-SPEED-001 | Must, 1 | From a tap to the frame handed to AppLoad takes at most 1 second on every page of a game; the panel's own redraw is not counted | A timing run on the tablet, five times a page |
| NFR-CURTAIN-001 | Must, 1 | From the tap that ends a turn to the frame that covers the hand takes at most 0.5 second | The same |
| NFR-HANDOVER-001 | Should, 2 | From that tap to "Show my tiles" on the panel takes at most 3 seconds, clearing included | A film of the tablet, ten handovers |
| NFR-PANEL-001 | Must, 2 | A covered hand cannot be read: of 420 guesses at most 21 are right | The measurement below |
| NFR-THINK-001 | Must, 1 | Beginner and Intermediate have chosen within 0.5 second, Advanced within 2 seconds; FR-122 holds an answer back for the rest of a second | `tests/speed` on the tablet |
| NFR-CORES-001 | Should, 1 | An opponent uses one core | Its code starts nothing beside itself |
| NFR-MEMORY-001 | Should, 1 | The app holds at most 150 MB, an opponent thinking | Read on the tablet after 100 deals |
| NFR-START-001 | Should, 1 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-AWAKE-001 | Must, 1 | The tablet is held awake only while an opponent thinks, a clock runs or a hand that is to be covered is in view, which is a minute after the last touch at most; a timed match pauses after five minutes without one | The shared `awake` and `ui/gameloop` tests; `TestLeftInView` |
| NFR-DATA-001 | Must, 1 | Losing power during a save leaves the match as it was before or after the action | The shared atomic write's test |
| NFR-DATA-002 | Should, 1 | A file of an older version opens in a newer one | A stored file of each release, opened by a test |
| NFR-RULES-001 | Must, 1 | Every rule of RULES.md has a test that names it | A test that reads the numbers in RULES.md and in the tests |
| NFR-NET-001 | Must, 1 | The app opens no connection | A structural test over everything the program is built from |
| NFR-LEGIBLE-001 | Must, 1 | Sentences, buttons and figures are at least 34 px, labels and credits at least 30 px | The shared pages' sizes; a word that would be smaller counts as cut and fails `tests/fit` |
| NFR-TOUCH-001 | Must, 1 | Every place to touch is at least 90 x 90 px; places do not overlap | `tests/fit` over every page and whole matches; a test of hands of 1 to 21 tiles |
| NFR-COLOUR-001 | Must, 1 | Every mark drawn is in ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff, 8000ff, black or white; tiles and tables are pictures and keep their own | The shared theme's test; one home for the painted colours |
| NFR-LOG-001 | Should, 1 | Failures go to a log under `/home`, capped as the other apps' is, that names no tile but those played | The shared runtime's test; FR-097 |
| NFR-REVIEW-001 | Should, 2 | A decision is weighed within 10 seconds | A timing run on the tablet |

**What was measured, on a computer alone** (a desktop processor; a core of the tablet is taken to have about a fifth of its speed). An action of Advanced with 500 made-up deals took 1.0 ms in Block, 6.5
in Draw, 9.3 in All Fives, 3.6 in All Threes and 3.8 in Partnership; one of Intermediate about 0.02 ms. An opponent told to stop did so within 0.8 ms. A page took 8 to 45 ms from the tap to the frame; the first time a
table is drawn after the start it took up to 250 ms, since what is kept of it is then made. At a fifth of the speed that would be just over a second, once. None of this was run on the tablet.

**The measurement of NFR-PANEL-001.** It has not been made. It comes before FR-094 is built, since that rests on it; until then FR-098 holds.

- *What is not known:* whether a hand can still be made out after a new picture has been drawn over it, for how long, in which look and
  which way of clearing removes it. That the panel can keep a trace is known from ink (section 2.3); of tiles nothing is known.
- *What is compared:* (a) the curtain drawn once; (b) black, then white, then the curtain; (c) the curtain with a pattern of pips over every half, the same each time, so
  that a trace has nothing to stand out from; (d) each of these with AppLoad's full refresh, which the shared client does not offer and which made matters worse after
  rubbing out.
- *How:* Plain tiles with numbers, since black on white leaves the strongest trace, 7 in the hand in view for 5 seconds and again for 60 seconds, then covered. Photographs from above and at a
  low angle in daylight and under a lamp after 1, 5, 30 and 300 seconds. The same at a cold panel (about 10 °C) if it can be had.
- *Pass:* three readers who did not see the hands each name the tile in each of 140 places (20 hands of 7), looking at the tablet from 30 cm. By blind chance 15 of 420 are right;
  21 is the most that chance gives 95 times in 100 (binomial, 420 tries at 1 in 28).
- *Also noted:* what is left on the panel after Close, after a crash and in sleep, since the panel holds its picture without power.
- *Then:* the first way that passes within 3 seconds is taken. If none does, then the longest that passes is offered as a choice and FR-098 holds.

### 3.18 External interfaces

**The opponent.** One function of the domain with three levels in 1.0.0, a fourth in 1.1.0.

| It is given | It gives back |
|---|---|
| An observation by value (FR-110), the level | One of the actions the observation lists |
| A seed, worked out for that action from the match's number | An estimate for each action it weighed |
| A question it asks between two made-up deals: whether to stop | How many samples it used; whether it fell back (FR-116) |

It is asked for 500 made-up deals within 2 seconds or an eighth of the time its clock has left, whichever ends first.

No outside program can take this place: it would need the same proof that it sees no hidden tile. None was looked for.

- AppLoad's qtfb protocol, the wake lock and the marker's device through the shared module.
- A way to ask for a full refresh is not in the shared `qtfb` client; whether it is wanted follows from NFR-PANEL-001.

### 3.19 Data requirements

- **A match:** its rule set with the number of FR-022, target, seats, teams, clock, casual or rated, the day it began, how often something was taken back, how it ended and the number its deals follow from.
- **A deal:** nothing of its own. The order of the set, who leads and why follow from the match's number.
- **An action:** its text and the clocks after it. What was drawn is not in it.

- **Scores:** worked out from the actions (FR-045); ratings and figures from the matches.
- **Private and public:** the match's number is private: every hand can be worked out from it. No list, picture or line of the log holds it.
- **State kept:** matches, players, looks and choices stay; an unfinished match goes when a player deletes it. No update removes them and there is no limit of storage.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. The rules are told in words of its own; the pages they were read on are named and nothing is copied from them. Tiles and boards are drawn by code or made for
this app; each picture is listed in SOURCES.md with its maker and its terms. The game is dominoes, a common name; no maker's name, artwork or interface is used.

### 4.2 Localisation

English only, in British spelling. Names of games from other languages keep their accents.

### 4.3 Risk

A game for one table; FMEA is disproportionate. The main risk is a hand that can still be read from the panel: FR-098 says so until NFR-PANEL-001 is measured and FR-094 built. The next is an opponent that sees what it
should not: FR-110 to FR-113. The next is a deal that could be had anew by ending the app: FR-028 and FR-029. The next is a rule told wrongly: RULES.md with its worked cases.

## Appendix A: Where this differs from the plan

| Plan | Here | Why |
|---|---|---|
| Continue, Tile sets, Reference, Settings as parts of their own | Go on stands on the front page; Looks; How to play; no page of settings | Each choice is made where it matters |
| Hand size, draw and pass rules chosen one by one | A rule set as a whole | The plan itself warns of combinations that do not fit |
| Muggins calls as a challenge | Won't | The rule set taken has none |
| Unlimited teams and seats for each game | Four players in teams in Partnership alone | The other pages give no order of seats for teams |
| Undo with consent across anything | None after a draw or an opened hand | What was seen cannot be unseen |
| Sampled replies while trying a move | The player chooses them | In a live game the app must not seem to know; sampled deals come in review (FR-172) |
| Pan and zoom | None | The whole set fits in one line at 80 px a cell or more |
| A drawn tile kept as a choice in All Fives | It is played | Rule F7 |

## Appendix B: Open questions

| ID | Question | Who | By |
|---|---|---|---|
| Q-3 | If no way of clearing the panel passes within 3 seconds: a longer handover or a shorter one with a warning? Recommended: the longer, with the shorter as a choice | The user | After NFR-PANEL-001 is measured |
| Q-5 | A hand left in view is covered after 60 seconds. Is that long enough to think? | The user | The first build on the tablet |
| Q-6 | How many made-up deals does Advanced play in 2 seconds on this processor? | A timing run on the tablet | The first build on the tablet |
| Q-7 | Does the tablet's own sleep picture cover the app or does the panel keep the hand? | The maintainer, on the tablet | With NFR-PANEL-001 |

## Appendix C: Traceability

`domain/` and `application/`, `infrastructure/` and `ui/` are folders of `internal/`; `tests/` holds those that cross layers. The golden images are those of `tests/fit`: `TestEveryPageFits`.

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001, FR-002 | `application`: `TestTheList`; the shared `application/gamedesk` tests; the golden images |
| FR-003 | the golden images in both layouts; the shared `ui/gameloop` tests |
| FR-004, FR-005 | `application`: `TestTheRulesOfAGame`; `tests/run`: `TestTheCurtainOnTheScreen`; the golden images |
| FR-006 | the golden images |
| FR-007, FR-008 | `application`: `TestSavedBeforeShown`, `TestAMoveOfTheComputerNotSaved` |
| FR-009, FR-010 | `infrastructure/kept`: `TestEndedAtEveryAction`, `TestADamagedFile`; `application`: `TestGamesTheRulesDoNotKnow`; `domain/domino`: `TestTextsThatAreNoMatch` |
| FR-011, FR-012 | the `ui/writing` and `application/notebook` tests, in reMarkablePro-common |
| FR-015 to FR-020 | `application`: `TestTheFiveGames`, `TestSeats`, `TestAnotherPlayer`, `TestAStateOfNonsense` |
| FR-021, FR-022 | `application`: `TestTheList`, `TestGamesTheRulesDoNotKnow`; `domain/rules`: `TestTheNumberOfARuleSet` |
| FR-025 | `domain/tiles`: `TestTheSets` |
| FR-026, FR-027, FR-030 | `domain/dealing`: `TestEveryOrderOnce`, `TestWhatTheDealerIsGiven`; `domain/chance`: `TestThePublishedNumbers`, `TestEvenChoices`; `application`: `TestNoChance`; `tests/structural`: `TestOneSourceOfChance` |
| FR-028, FR-029 | `application`: `TestSavedBeforeShown`; `infrastructure/kept`: `TestEndedAtEveryAction` |
| FR-031 | `domain/domino`: `TestEachTileOnce` |
| FR-032, FR-033 | `domain/domino`: `TestWhoLeads`; `application`: `TestGivenUp` |
| FR-040 to FR-044 | `domain/line`: `TestJoining`, `TestTwoEqualEnds`; `domain/domino`: `TestRefused`; `domain/deal`: `TestPassing`, `TestTheEndOfADeal` |
| FR-045 to FR-047 | `domain/domino`: `TestAMatchComesBackFromItsTexts`, `TestTheEndOfAMatch`; `domain/rules`: `TestTheCountInWords`; `application`: `TestWhatAResultSays` |
| FR-050 | `domain/rules`: `TestTilesAndTargets`, `TestTheCountInWords` (cases B-1 to B-5); `domain/deal`: `TestPassing` |
| FR-051 to FR-053 | `domain/deal`: `TestDraw` (cases D-1 to D-5), `TestDrawingThemAll`; `application`: `TestDrawingAndPassing`, `TestDrawingThemAll` |
| FR-054 to FR-058 | `domain/line`: `TestNineMoves`, `TestASpinnerThatIsLed`; `domain/deal`: `TestDrawnAndPlayed`; `domain/rules`: `TestScoresInPlay`, `TestTheCountInWords`; `domain/domino`: `TestTheTargetInPlay` |
| FR-059 | `domain/deal`: `TestAllThrees` (cases T-1 to T-7) |
| FR-060, FR-061 | `domain/domino`: `TestTheWorkedHand`; `domain/rules`: `TestTheCountInWords` |
| FR-062 | `application`: `TestEveryExampleIsPlayed`; the golden images |
| FR-070 to FR-075 | `domain/laying`: `TestNoTileOverAnother`, `TestDoublesAndBends`, `TestTheSizes`, `TestTilesStay`, `TestFourArms` |
| FR-076 to FR-079 | `domain/laying`: `TestWhereATileMayGo`, `TestAPlaceToTouch`; `application`: `TestTheOpenEnds`, `TestTheEndsInWords`; `tests/fit`: `TestEveryPlaceOfAMatchFits`; the golden images |
| FR-080, FR-081 | `ui/paint`: `TestHandsOfOneToTwentyOne`; `application`: `TestTheOrderOfAHand`, `TestSortingAHand` |
| FR-082 to FR-086 | `application`: `TestPlayingATile`, `TestDrawingAndPassing`, `TestWhatIsNotAllowed`, `TestPassingByItself` |
| FR-090, FR-091, FR-095, FR-096 | `application`: `TestTheCurtain`, `TestTurnedIsCovered`; `tests/run`: `TestTheCurtainOnTheScreen`, `TestTurnedWithAHandInView` |
| FR-092, FR-093 | `application`: `TestLeftInView` |
| FR-097 | `tests/privacy`: `TestNoViewTellsOfAHiddenTile`, `TestAPlantedTileIsFound`, `TestTwoTablesWithOtherHandsLookTheSame` |
| FR-098 | `application`: `TestSeats` |
| FR-099, FR-100 | `application`: `TestOnePerson`, `TestFacing` |
| FR-110 | `tests/structural`: `TestAnObservationIsPlain`; `domain/domino`: `TestWhatASeatSees` |
| FR-111 | `tests/structural`: `TestWhatOpponentsImport`; `application`: `TestWhatTheComputerIsGiven` |
| FR-112, FR-113 | `domain/domino`: `TestTwins` |
| FR-114 to FR-116 | `domain/belief`: `TestWhatAPassProves`, `TestMadeUpDeals`, `TestNoDealFits`, `TestTheTrueDealIsPossible`; `domain/opponent`: `TestWhatAMadeUpPlayerGoesBy`, `TestNoDealFound` |
| FR-117, FR-118 | `tests/strength`: `TestTheLevels`; `domain/opponent`: `TestBeginner`, `TestIntermediate`, `TestAdvancedCountsItOut`; the golden images |
| FR-119 to FR-123 | `application`: `TestNoAnswer`, `TestTheLeastTime`, `TestComputersAlone`; `domain/opponent`: `TestStopped`; `tests/run`: `TestTheComputerAnswers` |
| FR-125 to FR-128 | `application`: `TestWhenAClockRuns`, `TestTimeOut`, `TestTooLate`, `TestAClockThatJumps`, `TestAComputerWithAClock`; `tests/fit`: `TestEveryClockFits` |
| FR-130 to FR-135 | `application`: `TestTakingBack`, `TestEverybodyIsAsked`, `TestNotAfterADraw`, `TestTakingBackFromTheComputer`, `TestTrying`, `TestTryingAtBothEnds`, `TestTryingToTheEnd`, `TestRatedStandsAlone` |
| FR-140 to FR-142 | the shared tests of players and ratings; `application`: `TestWhatIsRated`, `TestANameByHand` |
| FR-143 to FR-146 | `application`: `TestResults`, `TestTheList`, `TestTheDayOfAMatch`, `TestLookingThrough`; `tests/fit`: `TestEveryKindOfFigureFits`; the shared `application/gamedesk` tests |
| FR-150 to FR-153 | `ui/look`: `TestCountingThePips`, `TestOneBack`; the golden images |
| FR-154 to FR-157 | `ui/look`: `TestNumbers`, `TestATileStandsOut`, `TestAPictureThatIsMissing`; `application`: `TestLooks`; the golden images |
| FR-160 to FR-163 | `application`: `TestEveryExampleIsPlayed`, `TestTheRulesOfAGame`; the golden images |
| FR-094, FR-124 | named when phase 2 is drawn |

| FR-170 to FR-177 | `application/review`: a test for each, named when phase 2 is drawn |
| FR-178 to FR-182 | `infrastructure/copies`: a test for each, named when phase 2 is drawn |
| FR-190 to FR-209 | named when phase 3 is drawn; FR-200 to FR-203 with the values given above |
| NFR-SPEED-001, NFR-CURTAIN-001, NFR-THINK-001, NFR-REVIEW-001 | `tests/speed`, made to run on the tablet; not yet run there |
| NFR-HANDOVER-001, NFR-PANEL-001, NFR-START-001, NFR-MEMORY-001 | on the tablet, each with a record; none made yet |
| NFR-CORES-001 | reading `domain/opponent` |
| NFR-AWAKE-001, NFR-DATA-001 | the `awake`, `gameloop` and `atomic` tests, in reMarkablePro-common; `application`: `TestLeftInView` |
| NFR-DATA-002 | `infrastructure/kept`: `TestFilesOfEveryRelease` |
| NFR-LOG-001 | the shared `runtime` tests; `infrastructure/kept`: `TestTheLogNamesNobody`; `tests/privacy` |
| NFR-RULES-001 | `tests/structural`: `TestEveryRuleHasATest` |
| NFR-NET-001 | `tests/structural`: `TestNoNetwork` |
| NFR-LEGIBLE-001, NFR-TOUCH-001, NFR-COLOUR-001 | `tests/fit`; the shared `ui/theme` tests; `tests/structural`: `TestTheTreeKeepsEveryInvariant` |

## Appendix D: Where each part of the plan went

| Plan | Part | Where |
|---|---|---|
| 1 | Go, the shared module, British English, built in, no accounts, no wagers | C-3 to C-5, NFR-NET-001, 1.3, 4.2 |
| 1 | Icon with three ivory tiles and brass pins | The repo holds it (`assets/app-icon.png`); FR-150 |
| 1 | Nothing claimed of the device before it is measured | 2.3, 2.5, NFR-SPEED-001, NFR-THINK-001, NFR-PANEL-001 |
| 2 | Home | FR-001, FR-002 |
| 2 | New game, steps 1 to 7 | FR-015 to FR-021, FR-125, FR-150 to FR-157 |
| 2 | Seats at random | Left out: the lot of FR-032 decides who leads, which is what the seat matters for |
| 3 | Block, Draw, All Fives, All Threes, Partnership | FR-050 to FR-062, RULES.md |
| 3 | Mexican Train, Chicken Foot, Matador | FR-209, phase 3: their rules are not read yet |
| 3 | Rule sets with an edition and a fingerprint | FR-022 |
| 4 | Tiles, set counts, state, open ends, conservation, ledgers | FR-025, FR-031, FR-040 to FR-047 |
| 4 | Trains, markers, debts | FR-209 |
| 5 | Fair dealing | FR-026 to FR-030 |
| 5 | Four kinds of state | Table and observation: 1.4, FR-110. Public observation: FR-097, FR-179. Belief: FR-114, FR-115 |
| 5 | Pass and play | FR-090 to FR-100, NFR-PANEL-001 |
| 5 | Full reveal | FR-046, FR-145, FR-171 |
| 6 | Seats, touch, phases of a turn | FR-016, FR-076 to FR-086 |
| 6 | Drag and drop | Won't: 1.3 |
| 6 | Taking back, trying | FR-130 to FR-135 |
| 7 | Beginner, Intermediate, Advanced | FR-117 |
| 7 | Expert | FR-124, phase 2: it shares its work with the review and has to prove itself stronger |
| 7 | Beliefs, budgets, stopping, falling back | FR-114 to FR-116, FR-120, FR-121, 3.18 |
| 8 | Clocks | FR-125 to FR-128; there is no limit for a single turn |
| 9 | Looks, boards, pips, backs, missing pictures | FR-150 to FR-157 |
| 9 | Marble, jade, ceramic, leather, parchment | Won't in the three phases: four sets and three boards first, more once those read well on the panel |
| 9 | Layout of the board | FR-070 to FR-079, 2.3 |
| 9 | Pan and zoom | Left out: appendix A |
| 10 | Analysis | FR-170 to FR-177, phase 2 |
| 10 | Personal puzzles from analysis | FR-193, phase 3, with the other puzzles |
| 11 | Probability laboratory | FR-200 to FR-205, phase 3 |
| 11 | Expected value, histograms of random deals | FR-172 for a decision; histograms go with FR-204 |
| 12 | Beginner guides | FR-160 to FR-163, phase 1 |
| 12 | Exercises, puzzles, history, collections | FR-190 to FR-194, phase 3 |
| 12 | Glossary | FR-162 for the words of play; the rest with FR-194 |
| 13 | Profiles, ratings, figures | FR-140 to FR-143 |
| 13 | Graphs of a rating | Left to the shared pages of players |
| 13 | Ratings for teams | Won't: 1.3 |
| 14 | Saving, resuming, list, replay | FR-007 to FR-010, FR-095, FR-144, FR-145 |
| 14 | Tags | Left out: notes by hand (FR-011) and the choices of FR-144 serve that |
| 14 | Copies out and in, CSV | FR-178 to FR-182, phase 2 |
| 15 | Packages | C-4; names follow the other apps rather than the plan's list, as the plan itself asks |
| 16 | E-ink | FR-070 to FR-080, FR-094, FR-153, NFR-PANEL-001, NFR-LEGIBLE-001 |
| 16 | Heat and battery | Not required yet |
| 17 | Milestones 1 to 5 | Phase 1. Milestone 2 first: two people, Block and Draw, the deal saved, the curtain |
| 17 | Milestones 6 to 8 | Phases 2 and 3; privacy audit and packaging with each release |
| 18 | Acceptance tests | Each stands at its requirement; appendix C |
| 19 | Order of work, scope | 1.3; the boundary (FR-110 to FR-113) before any opponent |
