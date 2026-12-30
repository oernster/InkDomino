# InkDomino

Every tile tells a strategy: dominoes for one to four players on your eInk reMarkable Paper Pro device

![A match of All Fives in landscape: ivory tiles on green felt form a cross, the open ends add up to 15 and Player 1 has just scored them](docs/inkdomino-all-fives-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`.*

Five domino games round one tablet, for people, for the computer or for both at one table. The tiles lie on a cloth
as they would on yours and your hand stays hidden until you ask for it. A match waits for as long as you like: put the tablet down
in the middle of a deal and go on another day.

> **Commercial licences available.** InkDomino is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
likes a quiet game with no sound, no advert and no timer they did not ask for.

![The front page in landscape: a match to go on with beside New game, Games, Players, Looks and How to play](docs/inkdomino-front-landscape.png)

## Who it is not for

- An unmodified tablet.
- Anyone who wants to play somebody on another tablet: everybody sits at this one.
- Anyone who wants larger sets or games with branching trains: the set is double-six and there are five games.
- Anyone who wants to be told which tile was best. This release does not analyse a match.
- Anyone who wants to drag tiles about. The panel is slow, so a tile is tapped and then its place.
- Players who do not trust each other at all. [What the curtain cannot hide](#what-the-curtain-cannot-hide) says why.

## What it does

- **Five games:** Block, Draw, All Fives and All Threes for two to four players, Partnership for two teams of two. Each follows the
  rules of one named source as a whole; where that source is silent the page of rules says what InkDomino does.
- **People and computers** in any seat. The computer plays at three levels: Beginner plays any tile that fits, Intermediate weighs
  what it holds, Advanced plays made-up deals on. Their strength is approximate.
- **A fair deal.** The tiles are shuffled evenly from the tablet's own chance. The computer is given its own hand and what everybody
  has seen, nothing else.
- **Your hand is covered** whenever the tablet changes hands, when a menu or another page opens and after a minute without a touch.
- **All your tiles at once,** even the largest hand there can be, which is 21.
- **Try a move:** lay your own tiles on a copy of the line, then any tile you cannot see for the others. The match stays as it is.
- **Taking back:** when every other person at the table agrees and nothing was drawn since.
- **Clocks:** 10 minutes with 5 seconds added a turn or 20 minutes with 10. They start at none and stand while a hand is covered,
  unless you choose otherwise.
- **The count told in full** after each deal: every hand, its pips and the sum behind the score.
- **Rated matches** for two named people. A rated match allows no help.
- **Players** with names written by hand or typed, their matches and deals by game, a local rating.
- **Games** all kept, found by game, player and state, played through tile by tile once they are over. An unfinished one can be
  deleted; a finished one stays.
- **Four looks:** Ivory, Walnut, Plain and Colour, on green felt, dark wood or white. Figures can stand in for the pips.
- **Notes by hand** on a finished match.
- **How to play** in sixteen short pages, the rules of each game among them.
- **Turns with the tablet** between a landscape and a portrait layout; a hand in view is covered when it does.

![The end of a deal of Block with three players: each hand laid open with its pips and the sum 14 + 7 - 5 = 16](docs/inkdomino-count-landscape.png)

Every action is saved before it is shown. A clock is drawn again every few seconds, so the figure on the page may be up to 10 seconds
old; the clock itself is not. When nobody has touched the tablet for five minutes a timed match pauses.

A rating is worked out on this tablet from its own matches. It says nothing beyond them. Matches with the computer
or with more than two players change no rating.

It asks for no account, has no active AI in the software and never opens a network connection.

## What the curtain cannot hide

![A turn is over and the next hand is covered: the page names whose turn it is and offers Show my tiles](docs/inkdomino-curtain-portrait.png)

The curtain covers a hand on the page. An e-ink panel may keep a faint trace of what it showed before; how much of a hand a careful
eye can make out has not been measured and InkDomino does not clear the panel in any special way. The page that sets up a match says so.

The match is kept in a file on the tablet that holds the number its tiles were shuffled from. Whoever opens the tablet's files can work out
every hand from it.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| The computer's play | written for InkDomino, no outside engine |
| The rules | told in our own words after the pages [RULES.md](RULES.md) names |
| Tiles and tables | drawn for InkDomino; [SOURCES.md](SOURCES.md) lists every picture |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/InkDomino/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick InkDomino and press Install.
4. Open AppLoad on the tablet and start InkDomino.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/InkDomino.git
Set-Location InkDomino
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/InkDomino.git
cd InkDomino
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [RULES.md](RULES.md): the rules of the five games, each with its source
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

InkDomino takes about 10 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Your matches and notes are kept as well and grow slowly: a finished match came to between 5 and 27 kB when measured, notes by hand come on
top. It does not watch the room left, so about 50 MB free is a sensible amount.

## Supporting the project

InkDomino is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkDomino" width="120"></a>

## Licence

© Oliver Ernster. InkDomino is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts keep their own terms.
[NOTICE.md](NOTICE.md) says what each licence covers. InkDomino is not connected with any maker of dominoes or with any
page its rules were read on.
