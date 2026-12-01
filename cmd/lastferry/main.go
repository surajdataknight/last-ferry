// Command lastferry runs a match of Last Ferry in the terminal: against a
// scripted practice rival, alone, or against a rival that connects over MCP.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"net"
	"os"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/surajdataknight/last-ferry/internal/match"
	"github.com/surajdataknight/last-ferry/internal/rival"
	"github.com/surajdataknight/last-ferry/internal/seat"
	"github.com/surajdataknight/last-ferry/internal/tui"
)

func main() {
	minutes := flag.Int("minutes", 15, "minutes from the start of the clock to departure (4 to 60)")
	quick := flag.Bool("quick", false, "quick play: the ferry sails after 6 minutes")
	seed := flag.Int64("seed", 0, "picks the relic's hiding place; 0 picks a random seed")
	against := flag.String("rival", "practice",
		"who you play against: practice (a scripted rival), none (alone) or mcp (a rival that connects over MCP)")
	port := flag.Int("port", 7777, "with -rival mcp: the port the rival connects to on 127.0.0.1")
	flag.Parse()
	if err := run(*minutes, *quick, *seed, *against, *port); err != nil {
		fmt.Fprintln(os.Stderr, "lastferry:", err)
		os.Exit(1)
	}
}

func run(minutes int, quick bool, seed int64, against string, port int) error {
	players := []match.PlayerID{match.You}
	switch against {
	case "practice", "mcp":
		players = append(players, match.Rival)
	case "none":
	default:
		return fmt.Errorf("-rival %q: want practice, none or mcp", against)
	}
	var l net.Listener
	if against == "mcp" {
		var err error
		if l, err = seat.Listen(port); err != nil {
			return fmt.Errorf("cannot open port %d for the rival (is another match still running?); pick another with -port: %w", port, err)
		}
		defer l.Close()
	}
	if seed == 0 {
		seed = rand.Int64N(9999) + 1
	}
	cfg := match.Standard(seed)
	cfg.Length = time.Duration(minutes) * time.Minute
	if quick {
		cfg = match.Quick(seed)
	}
	m, err := match.New(cfg, match.RealClock{}, players...)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	host := match.Run(ctx, m)
	screen := tui.New(ctx, host, match.You)
	var wg sync.WaitGroup
	switch against {
	case "practice":
		wg.Go(func() { rival.Play(ctx, host, match.Rival, rival.NewPractice(match.HidingPlace(seed)), tui.Refresh) })
	case "mcp":
		s := seat.New(ctx, host, match.Rival, cfg)
		wg.Go(func() { s.Serve(ctx, l) })
		screen = screen.WithRivalAddress(seat.URL(l))
	}
	_, err = tea.NewProgram(screen, tea.WithContext(ctx)).Run()
	cancel()
	wg.Wait()
	<-host.Done()
	if errors.Is(err, tea.ErrInterrupted) {
		return nil
	}
	return err
}
