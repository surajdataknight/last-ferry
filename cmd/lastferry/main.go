// Command lastferry runs a match of Last Ferry in the terminal or in a browser
// page: against a scripted practice rival, alone, or against a rival that
// connects over MCP.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/surajdataknight/last-ferry/internal/match"
	"github.com/surajdataknight/last-ferry/internal/rival"
	"github.com/surajdataknight/last-ferry/internal/seat"
	"github.com/surajdataknight/last-ferry/internal/tui"
	"github.com/surajdataknight/last-ferry/internal/web"
)

func main() {
	minutes := flag.Int("minutes", 15, "minutes from the start of the clock to departure (4 to 60)")
	quick := flag.Bool("quick", false, "quick play: the ferry sails after 6 minutes")
	seed := flag.Int64("seed", 0, "picks the relic's hiding place; 0 picks a random seed")
	against := flag.String("rival", "practice",
		"who you play against: practice (a scripted rival), none (alone) or mcp (a rival that connects over MCP)")
	port := flag.Int("port", 7777, "with -rival mcp: the port the rival connects to on 127.0.0.1")
	ui := flag.String("ui", "terminal",
		"where you play: terminal (this window) or browser (a page on 127.0.0.1; the link is shown here)")
	flag.Parse()
	if err := run(*minutes, *quick, *seed, *against, *port, *ui); err != nil {
		fmt.Fprintln(os.Stderr, "lastferry:", err)
		os.Exit(1)
	}
}

func run(minutes int, quick bool, seed int64, against string, port int, ui string) error {
	if ui != "terminal" && ui != "browser" {
		return fmt.Errorf("-ui %q: want terminal or browser", ui)
	}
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
	var page net.Listener
	if ui == "browser" {
		var err error
		if page, err = web.Listen(); err != nil {
			return fmt.Errorf("cannot open a port for the browser page: %w", err)
		}
		defer page.Close()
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
	var rivalAt string
	var wg sync.WaitGroup
	switch against {
	case "practice":
		wg.Go(func() { rival.Play(ctx, host, match.Rival, rival.NewPractice(match.HidingPlace(seed)), tui.Refresh) })
	case "mcp":
		s := seat.New(ctx, host, match.Rival, cfg)
		wg.Go(func() { s.Serve(ctx, l) })
		rivalAt = seat.URL(l)
	}
	if ui == "browser" {
		info := web.Info{Match: fmt.Sprintf("%d-minute match", int(cfg.Length/time.Minute)), RivalAt: rivalAt}
		if quick {
			info.Match = "quick match"
		}
		switch against {
		case "practice":
			info.Against = "against the practice rival"
		case "none":
			info.Against, info.Solo = "alone against the clock", true
		case "mcp":
			info.Against = "against a rival over MCP"
		}
		inBrowser(ctx, host, page, info, &wg)
	} else {
		screen := tui.New(ctx, host, match.You)
		if rivalAt != "" {
			screen = screen.WithRivalAddress(rivalAt)
		}
		_, err = tea.NewProgram(screen, tea.WithContext(ctx)).Run()
	}
	cancel()
	wg.Wait()
	<-host.Done()
	if errors.Is(err, tea.ErrInterrupted) {
		return nil
	}
	return err
}

// inBrowser serves the page on l and shows its link, then waits for Ctrl+C.
// The page is the only place that takes your actions.
func inBrowser(ctx context.Context, host *match.Host, l net.Listener, info web.Info, wg *sync.WaitGroup) {
	srv := web.New(host, match.You, info)
	wg.Go(func() { srv.Serve(ctx, l) })
	fmt.Printf("Last Ferry is running. Play it in your browser:\n\n  %s\n\n", srv.URL(l))
	if info.RivalAt != "" {
		fmt.Printf("Your rival connects at %s\n", info.RivalAt)
	}
	fmt.Println("Ctrl+C to quit.")
	stop, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer cancel()
	<-stop.Done()
}
