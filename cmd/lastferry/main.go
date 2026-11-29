// Command lastferry runs the Last Ferry terminal dashboard.
package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/surajdataknight/last-ferry/internal/town"
	"github.com/surajdataknight/last-ferry/internal/tui"
)

func main() {
	p := tea.NewProgram(tui.New(town.Port(), town.Market))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "lastferry:", err)
		os.Exit(1)
	}
}
