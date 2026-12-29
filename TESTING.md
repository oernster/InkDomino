# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. The formatting is checked
first and stops it; the rest run at the same time, each told in this order. Any
failure fails the gate:

1. `gofmt -l` over `cmd`, `internal` and `tests`: nothing may be listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor and naming every
   function short of it.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain`, `internal/application` | 100% | reachable with no device, no disk and no clock |
| `internal/infrastructure` | none | it joins the shared stores to the app; the disk's own faults are the shared module's |
| `internal/ui` | none | the drawing is proved by the golden images in `tests/fit`, the run by `tests/run` and by the shared `ui/gameloop` tests |

## What each suite proves

`internal/domain/tiles`, `line`, `rules`, `deal`: the worked cases of RULES.md, each rule by its number; the nine moves of All Fives; what is allowed
when a player is stuck; the count in words.

`internal/domain/chance`, `dealing`: published numbers of the generator; every order of four tiles once; what the dealer is given and nothing else.

`internal/domain/domino`: 10,000 deals of each game at random with every tile in one place after each action; every action there is tried in 1,000 positions a game;
matches brought back from their texts; the worked hand of Partnership tile by tile; who leads; targets reached in play; the third wall, which swaps
hidden tiles and compares what every level answers.

`internal/domain/belief`: what passes and draws prove; made-up deals each as likely as another; the true deal always among them.

`internal/domain/opponent`, `versus`: the levels in positions whose best action is known; whole matches of every game; a search that is stopped.

`internal/domain/laying`: lines of every game on every board, no tile over another and none off the board; the size a full set comes down to; four long arms;
places large enough for a finger.

`internal/application`: every page and every act on it through the desk, over stores in memory with a clock that a test moves. The curtain, playing,
drawing, passing, taking back, trying, clocks, time running out, the count, the figures, the list with each of its choices, answers of the
computer that come late, wrongly or never. Every example of How to play is played by the rules.

`internal/infrastructure/kept`: the app ended after every action of a match and opened again; damaged files set aside; the files of every
release so far opened; a log that names nobody.

`internal/ui/look`: the pips of every tile counted in the drawn picture, in every look at several sizes; one back for all tiles; figures inside
their halves; tiles that stand out from each table; a picture that is missing; every picture in SOURCES.md with its checksum.

`internal/ui/paint`: hands of one to 21 tiles in both layouts, each tile large enough and none over another.

`tests/fit`: every kind of page in both layouts is held to its golden image, with no word cut and every place that answers large enough
for a finger and clear of the others. Matches of every game are walked through for their places, with a clock beside every player and to
each kind of result and figure.

`tests/privacy`: no view tells of a hidden tile, held by a tile that is planted and found. Two tables whose hands differ and which look the same from outside give
frames that are equal pixel for pixel, equal logs and equal files but for the seed.

`tests/run`: the whole app on a fake screen: the curtain between two turns, the tablet turned with a hand in view, the computer's answer.

`tests/strength`: each level against the one below it, each game with the fewest players it takes.

`tests/structural` runs the shared guards over this tree and its own: the shape of the observation, what the opponents import, one source of chance, a test for
every rule, no network, no trade name. The word guards are proved by planted violations.

## What the tests never do

They never reach the network, the tablet or the wall clock. They do not say how a level fares against a person, how fast the tablet is or
what its panel keeps of a hand after it was covered.

How the colours, the tiles and the text read on the panel is seen on a real tablet alone.

## Long runs

These take minutes. The first plays every contest with every number of players. The second lays 1,000 lines of each kind on each board:

```powershell
go test ./tests/strength -v -timeout 0 -args -deals 2000 -samples 500 -every
```

```powershell
go test ./internal/domain/laying -v -timeout 30m -args -lines 1000
```

## Golden images

A deliberate change to a page is drawn again with `-update`, then each image
in `tests/fit/testdata` is looked at before it is kept. They are a fifth of the page's size.

```powershell
go test ./tests/fit/ -update
```

## Timing on the tablet

`tests/speed` times each page and an action of each level. It holds no checks: read the times against
NFR-SPEED-001 and NFR-THINK-001 of REQUIREMENTS.md. Close every other app first. Now and then the tablet runs up to five times slower for two or three
seconds, whatever it is asked, so run it several times and tell a slow moment from a slow page.

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

## Running part of the suite

```powershell
go test ./internal/application/...
```

```powershell
go test -run TestNineMoves ./internal/domain/line/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
