package tui

import (
	"strings"
	"testing"

	"github.com/surajdataknight/last-ferry/internal/match"
)

func TestScreenShowsWhereTheRivalConnects(t *testing.T) {
	const url = "http://127.0.0.1:7777/mcp"
	r := newRig(t, match.Standard(1), 100, 30, match.You, match.Rival)
	r.m = r.m.WithRivalAddress(url)
	if s := r.screen(); !strings.Contains(s, "press r to start · rival: "+url) {
		t.Errorf("the header should show where the rival connects:\n%s", s)
	}
	if !r.fed("Waiting for your rival to connect at " + url) {
		t.Error("the feed should say where the rival connects")
	}
	r.press("r")
	s := r.screen()
	if !strings.Contains(s, "waiting for your rival · rival: "+url) || strings.Contains(s, "press r") {
		t.Errorf("once you are ready the screen should wait for the rival, not ask for r again:\n%s", s)
	}
	if !strings.Contains(s, "you are ready; waiting for your rival") {
		t.Errorf("the actions box should say you are ready:\n%s", s)
	}
	r.press("s")
	if !r.fed("it starts when your rival is ready") {
		t.Error("a move before the clock should say the clock waits for the rival")
	}
	if err := r.host.Joined(r.ctx, match.Rival, false); err != nil {
		t.Fatal(err)
	}
	r.rival(match.Action{Kind: match.Ready})
	if !r.fed("Your rival has joined the match.") || !r.fed("Your rival is ready.") {
		t.Error("the feed should say the rival joined and is ready")
	}
	if r.m.obs.State != match.Running {
		t.Fatal("the clock should run once both are ready")
	}
	if s := r.screen(); strings.Contains(s, "rival: http") {
		t.Errorf("the address should leave the header once the clock runs:\n%s", s)
	}
}
