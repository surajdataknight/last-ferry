// Command lastferry runs a solo practice match of Last Ferry in the terminal.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/surajdataknight/last-ferry/internal/match"
	"github.com/surajdataknight/last-ferry/internal/tui"
)

func main() {
	minutes := flag.Int("minutes", 15, "minutes from the start of the clock to departure (4 to 60)")
	quick := flag.Bool("quick", false, "quick play: the ferry sails after 6 minutes")
	seed := flag.Int64("seed", 0, "picks the relic's hiding place; 0 picks a random seed")
	flag.Parse()
	if err := run(*minutes, *quick, *seed); err != nil {
		fmt.Fprintln(os.Stderr, "lastferry:", err)
		os.Exit(1)
	}
}

func run(minutes int, quick bool, seed int64) error {
	if seed == 0 {
		seed = rand.Int64N(9999) + 1
	}
	cfg := match.Standard(seed)
	cfg.Length = time.Duration(minutes) * time.Minute
	if quick {
		cfg = match.Quick(seed)
	}
	m, err := match.New(cfg, match.RealClock{})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	host := match.Run(ctx, m)
	_, err = tea.NewProgram(tui.New(ctx, host, match.You), tea.WithContext(ctx)).Run()
	cancel()
	<-host.Done()
	if errors.Is(err, tea.ErrInterrupted) {
		return nil
	}
	return err
}
