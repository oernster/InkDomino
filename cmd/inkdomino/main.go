// Command inkdomino is the composition root: it builds every adapter, hands them to the run loop and owns nothing
// else.
package main

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"image"
	"os"
	"os/signal"
	"syscall"
	"time"

	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameloop"
	"remarkablepro-common/ui/screens"

	"inkdomino"
	"inkdomino/internal/application"
	"inkdomino/internal/infrastructure/kept"
	"inkdomino/internal/ui/look"
	"inkdomino/internal/ui/paint"
)

const appName = "inkdomino"

func main() {
	os.Exit(run())
}

// seed is a number of the system's own chance (FR-026), 0 where it has none to give: then nothing is dealt (FR-027).
func seed() uint64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0
	}
	return binary.NativeEndian.Uint64(b[:])
}

func run() int {
	session, ok := launch.Start(appName, inkdomino.Version, image.Pt(screens.ShortSide, screens.LongSide))
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkdomino.Manifest, Logo: inkdomino.Logo, Subtitle: application.Motto, Version: inkdomino.Version,
		Licence: inkdomino.Licence, Address: inkdomino.LicenceAddress, Credits: look.Credits,
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	art, err := look.New(fonts)
	if err != nil {
		log.Printf("%v", err) // the look that needs no picture stands in
	}
	// A clock that goes on while the tablet sleeps, which the one Go measures by does not.
	now := func() time.Time { return time.Now().Round(0) }
	desk := application.Open(kept.In(session.Config, now, seed, log))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	gameloop.New(gameloop.Tablet{
		Screen: session.Screen, Log: log, After: time.After, Awake: awake.New(appName, log).Hold, Info: info,
	}, paint.New(fonts, art, info.About).App(desk, application.NewThinker(now, time.After))).Run(ctx)
	return 0
}
