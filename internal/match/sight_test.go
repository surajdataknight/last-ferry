package match

import (
	"strings"
	"testing"
	"time"
)

// about lists the events that show who moved or spoke.
func about(evs []Event, who string) []Event {
	var out []Event
	for _, e := range evs {
		if e.Who == who {
			out = append(out, e)
		}
	}
	return out
}

func TestWalksAndWatchesNameTheirPassage(t *testing.T) {
	g := newDuel(t, Standard(1))
	g.wait(5 * time.Second)
	g.do(Action{Kind: Move, Via: "net alley"})
	if d := g.look().Doing; d == nil || d.Via != "net alley" {
		t.Fatalf("walking: doing %+v, want the net alley", d)
	}
	seen := g.lookAs(Rival).Others
	if len(seen) != 1 || seen[0].Via != "net alley" || seen[0].Since != 5*time.Second || seen[0].Ends != 35*time.Second {
		t.Fatalf("the rival sees %+v, want the net alley walk from 0:05 to 0:35", seen)
	}
	g.do(Action{Kind: Stop})
	if seen := g.lookAs(Rival).Others; seen[0].Via != "" {
		t.Errorf("after a stop the rival still sees a walk: %+v", seen[0])
	}
	g.do(Action{Kind: Watch, Via: "inn door"})
	if d := g.look().Doing; d == nil || d.Via != "inn door" {
		t.Errorf("watching: doing %+v, want the inn door", d)
	}
	if seen := g.lookAs(Rival).Others; seen[0].Via != "" || seen[0].Watching != "inn door" {
		t.Errorf("a watch shows as a walk or not at all: %+v", seen[0])
	}
}

func TestEventsShowWhoComesGoesAndSpeaks(t *testing.T) {
	g := newDuel(t, Standard(1))
	g.doAs(Rival, Action{Kind: Move, Via: "inn door"})
	g.wait(10 * time.Second)
	g.doAs(Rival, Action{Kind: Move, Via: "inn door"})
	g.wait(10 * time.Second)
	if in := about(g.look().Events, "rival"); len(in) != 1 || in[0].Via != "inn door" || !in[0].In {
		t.Errorf("the rival coming back: %+v, want one event in by the inn door", in)
	}

	g.finish(Action{Kind: Talk, Person: "porter"})
	said := about(g.look().Events, "porter")
	if len(said) != 1 || said[0].Said == "" || !strings.Contains(said[0].Text, said[0].Said) || said[0].Via != "" {
		t.Fatalf("the porter's answer: %+v, want what he said", said)
	}

	g.waitUntil(5*time.Minute + 20*time.Second)
	gone := about(g.look().Events, "porter")
	if len(gone) != 2 || gone[1].Via != "market stairs" || gone[1].In || gone[1].Said != "" {
		t.Errorf("the porter leaving: %+v, want him out by the market stairs", gone)
	}
	for _, e := range g.look().Events {
		if e.Tone == Bell && e.Who != "" {
			t.Errorf("a bell names someone: %+v", e)
		}
	}
}
