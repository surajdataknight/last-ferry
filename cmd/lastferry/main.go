// Command lastferry runs a practice match of Last Ferry in the terminal,
// against a scripted rival or alone.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/surajdataknight/last-ferry/internal/match"
	"github.com/surajdataknight/last-ferry/internal/rival"
	"github.com/surajdataknight/last-ferry/internal/tui"
)

func main() {
	minutes := flag.Int("minutes", 15, "minutes from the start of the clock to departure (4 to 60)")
	quick := flag.Bool("quick", false, "quick play: the ferry sails after 6 minutes")
	seed := flag.Int64("seed", 0, "picks the relic's hiding place; 0 picks a random seed")
	against := flag.String("rival", "practice", "who you play against: practice (a scripted rival) or none (alone)")
	flag.Parse()
	if err := run(*minutes, *quick, *seed, *against); err != nil {
		fmt.Fprintln(os.Stderr, "lastferry:", err)
		os.Exit(1)
	}
}

func run(minutes int, quick bool, seed int64, against string) error {
	players := []match.PlayerID{match.You}
	switch against {
	case "practice":
		players = append(players, match.Rival)
	case "none":
	default:
		return fmt.Errorf("-rival %q: want practice or none", against)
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
	var wg sync.WaitGroup
	if against == "practice" {
		wg.Go(func() { rival.Play(ctx, host, match.Rival, rival.NewPractice(match.HidingPlace(seed)), tui.Refresh) })
	}
	_, err = tea.NewProgram(tui.New(ctx, host, match.You), tea.WithContext(ctx)).Run()
	cancel()
	wg.Wait()
	<-host.Done()
	if errors.Is(err, tea.ErrInterrupted) {
		return nil
	}
	return err
}
