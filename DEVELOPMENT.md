# Development

How to work on InkDomino from source and put it on the tablet. Every command
is PowerShell, run from the repository root unless it says otherwise. Every
script also has a twin for macOS and Linux: `test.sh`, `build.sh`,
`deploy.sh <tablet address>` and `common.sh --check`.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`) | deploying to the tablet | built into Windows 10 and 11 |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network. Deploying needs the tablet in
developer mode with xovi and AppLoad 0.6.0, reachable over SSH by key; the
shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
covers it step by step.

## Getting the source

```powershell
git clone https://github.com/oernster/InkDomino.git
```

```powershell
Set-Location InkDomino
```

It builds against the shared module, which `go.mod` reaches through a `replace`
directive pointing at `../reMarkablePro-common`. `build.ps1`, `test.ps1` and
`deploy.ps1` each run `common.ps1` first, which clones the module there when it
is missing. A copy already there is used as it is; update it yourself:

```powershell
git -C ..\reMarkablePro-common pull
```

## Testing

```powershell
.\test.ps1
```

[TESTING.md](TESTING.md) says what it runs and how to read the result.

## Building

```powershell
.\build.ps1
```

The steps are the shared module's `build-app.ps1`. In order, it:

1. Runs `test.ps1`; a failure stops the build.
2. Reads `VERSION`.
3. Empties `build\inkdomino`.
4. Builds `cmd/inkdomino` for `linux/arm64` with no C code into
   `build\inkdomino\inkdomino`.
5. Scales the logo into the launcher icon with `cmd/genicon`.
6. Writes the AppLoad manifest from `appload\external.manifest.json` plus the
   version.
7. Lists the three files.

## Deploying

Close InkDomino first, from its own menu: a running binary cannot be replaced.

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files to `/home/root/xovi/exthome/appload/inkdomino/` and
never touches what the app keeps. To be sure the tablet runs what you built,
compare the two hashes:

```powershell
(Get-FileHash build\inkdomino\inkdomino).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/inkdomino/inkdomino"
```

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad,
which hands it over through the `QTFB_KEY` variable. On the tablet it keeps:

| What | Where |
|---|---|
| The log | `/home/root/.cache/inkdomino/inkdomino.log` |
| The page showing, the look and the choices for a new match | `/home/root/.config/inkdomino/state.json` |
| The players | `/home/root/.config/inkdomino/players.json` |
| The matches, a file each | `/home/root/.config/inkdomino/games/` |
| The notes, one file for each match written about | `/home/root/.config/inkdomino/notes/` |

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/inkdomino/inkdomino.log"
```

Its pages can be drawn on a computer:

```powershell
go run ./cmd/screenshot -out build
```

## Changing the looks

The ivory, the two woods, the felt and the edge round it are made from numbers alone by a script, which needs Python with numpy
and Pillow:

```powershell
python tools\looks.py
```

It writes the sheets of `internal\ui\look\art`. Put their new checksums into [SOURCES.md](SOURCES.md); a test holds each
file to its line there. Everything else is drawn by `internal/ui/look` as the app runs. The colours it paints
with are in `internal/ui/theme`.

## Removing it

These delete the app, then everything it kept: matches, players and notes included. They cannot
be undone.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/inkdomino"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/inkdomino /home/root/.cache/inkdomino"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address |
| "Copying the app failed" | the binary is in use | close InkDomino, deploy again |
| "That could not be saved, so nothing was changed." | the file of the match could not be written | the log says why; the match stands as it was before the tap |
| "The clocks stand as they were last saved." | the app was closed or the tablet slept in a timed match | tap Go on |
| "The tablet gave no chance to shuffle with, so nothing was dealt." | the system's source of chance failed | start the match again |
| "The tablet slept with these tiles in view." | the tablet could not be held awake for the minute a hand may show | the hand is covered now; the log may say why |
| A file whose name ends in `.unread` | it was damaged and was moved aside | the rest goes on without it; the file is kept |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |

## Versioning

`VERSION` holds the only version. `files.go` embeds it for About and the log; the
build writes it into the manifest.

## Cutting a release

1. `.\build.ps1` while `VERSION` still holds the published version; read the exit code.
2. Deploy and check the change on the tablet. `deploy.ps1` refuses a version later than the
   published one, so a tablet is never ahead of what is released.
3. Bump `VERSION`. Write the release notes in `NOTES.md` (kept out of git) and add the release
   to the top of `docs/whats-new.html`, with no date.
4. `.\build.ps1` again and read the exit code.
5. Commit, tag and push.
6. Release the tag on GitHub with the app's install package, which InkFoundry's `cmd/package`
   makes from the build.

InkFoundry offers the version once it is on
[the published list](https://paperdev.ink/inkfoundry/catalogue.json), which picks up a release by
itself.

## Standing rules

- A rule the app follows is written in [REQUIREMENTS.md](REQUIREMENTS.md)
  first, with a worked example.
- A piece a second app needs moves to `reMarkablePro-common`; it is never
  copied.
- The domain and application layers stay at 100% coverage.
- A golden image is redrawn only for a deliberate change, then looked at.
- A rule of play goes into [RULES.md](RULES.md) with its source, then into the code; a test names its number. A changed value needs a
  new ID for its rule set, else matches kept by the old one are set aside.
- Whatever draws or thinks is given an observation, never the match.
- No tile game sold under a name of its own is named; a test looks for them.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[TESTING.md](TESTING.md) for the gate.
