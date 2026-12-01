package seat

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/surajdataknight/last-ferry/internal/match"
)

// rig is a match with a fake clock, the rival's seat served over HTTP, and
// the human player moved by hand through the host.
type rig struct {
	t      *testing.T
	clock  *match.FakeClock
	host   *match.Host
	url    string
	stop   context.CancelFunc // ends the match and the seat
	cursor int                // the human's events read so far
}

func newRig(t *testing.T) *rig {
	t.Helper()
	clock := match.NewFakeClock()
	cfg := match.Standard(1)
	m, err := match.New(cfg, clock, match.You, match.Rival)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	host := match.Run(ctx, m)
	s := New(ctx, host, match.Rival, cfg)
	s.poll = 5 * time.Millisecond
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(func() {
		cancel()
		srv.Close()
	})
	return &rig{t: t, clock: clock, host: host, url: srv.URL, stop: cancel}
}

// connect opens a new client session, as a fresh Claude Code or Codex would.
func (r *rig) connect() *mcp.ClientSession {
	r.t.Helper()
	c := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0"}, nil)
	cs, err := c.Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: r.url}, nil)
	if err != nil {
		r.t.Fatal(err)
	}
	r.t.Cleanup(func() { cs.Close() })
	return cs
}

func call(cs *mcp.ClientSession, name string, args map[string]any) (View, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if args == nil {
		args = map[string]any{}
	}
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		return View{}, err
	}
	if res.IsError {
		var msg []string
		for _, c := range res.Content {
			if t, ok := c.(*mcp.TextContent); ok {
				msg = append(msg, t.Text)
			}
		}
		return View{}, errors.New(strings.Join(msg, " "))
	}
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		return View{}, err
	}
	var v View
	return v, json.Unmarshal(b, &v)
}

func (r *rig) must(cs *mcp.ClientSession, name string, args map[string]any) View {
	r.t.Helper()
	v, err := call(cs, name, args)
	if err != nil {
		r.t.Fatalf("%s %v: %v", name, args, err)
	}
	return v
}

// human asks for an action for the human player.
func (r *rig) human(a match.Action) match.Result {
	r.t.Helper()
	res, err := r.host.Do(context.Background(), match.You, a)
	if err != nil {
		r.t.Fatal(err)
	}
	return res
}

// humanSees is the human's observation with the events since the last look.
func (r *rig) humanSees() match.Observation {
	r.t.Helper()
	o, err := r.host.Observe(context.Background(), match.You, r.cursor)
	if err != nil {
		r.t.Fatal(err)
	}
	r.cursor = o.Cursor
	return o
}

// start readies both players through their own interfaces.
func (r *rig) start(cs *mcp.ClientSession) {
	r.t.Helper()
	if v := r.must(cs, "ready", nil); v.Result != "accepted" {
		r.t.Fatalf("ready: %s", v.Reason)
	}
	if !r.human(match.Action{Kind: match.Ready}).OK {
		r.t.Fatal("the human could not get ready")
	}
}

func heard(news []News, text string) bool {
	return slices.ContainsFunc(news, func(n News) bool { return strings.Contains(n.Text, text) })
}

func told(o match.Observation, text string) bool {
	return slices.ContainsFunc(o.Events, func(e match.Event) bool { return strings.Contains(e.Text, text) })
}

func TestToolsAreListedWithTheirMarks(t *testing.T) {
	r := newRig(t)
	cs := r.connect()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"board", "intercept", "move", "observe", "ready", "search", "stop", "take", "talk", "wait_for_event"}
	var got []string
	for _, tool := range res.Tools {
		got = append(got, tool.Name)
		a := tool.Annotations
		switch {
		case tool.Description == "":
			t.Errorf("%s has no description", tool.Name)
		case a == nil || a.OpenWorldHint == nil || *a.OpenWorldHint:
			t.Errorf("%s should be marked closed world", tool.Name)
		case tool.Name == "observe" || tool.Name == "wait_for_event":
			if !a.ReadOnlyHint {
				t.Errorf("%s should be marked read-only", tool.Name)
			}
		case a.ReadOnlyHint || a.DestructiveHint == nil || *a.DestructiveHint:
			t.Errorf("%s should be marked not destructive", tool.Name)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("tools %v, want %v", got, want)
	}
	if !r.humanSeesNothingYet() {
		t.Error("listing the tools should not take the seat")
	}
}

// humanSeesNothingYet is true while the human has not been told the rival
// joined.
func (r *rig) humanSeesNothingYet() bool {
	o, err := r.host.Observe(context.Background(), match.You, 0)
	if err != nil {
		r.t.Fatal(err)
	}
	return !told(o, "Your rival has joined")
}

func TestRivalJoinsAndReadiesUp(t *testing.T) {
	r := newRig(t)
	cs := r.connect()
	v := r.must(cs, "observe", nil)
	if v.Match != "waiting" || v.Room != "Fish Market" || len(v.Actions) != 1 || v.Actions[0].Tool != "ready" {
		t.Fatalf("before the clock: match %q in %q, actions %+v", v.Match, v.Room, v.Actions)
	}
	if !heard(v.News, "Last night a courier hid a stolen relic") || len(v.Journal) != 1 {
		t.Errorf("the rival should get the opening news and the first clue: %+v %+v", v.News, v.Journal)
	}
	if o := r.humanSees(); !told(o, "Your rival has joined the match.") {
		t.Errorf("the human should hear the rival joined: %+v", o.Events)
	}
	r.start(cs)
	if o := r.humanSees(); !told(o, "Your rival is ready.") || o.State != match.Running {
		t.Errorf("the human should hear the rival is ready and the clock start: %s %+v", o.State, o.Events)
	}
	v = r.must(cs, "observe", nil)
	if v.Match != "running" || v.Clock != "0:00" || v.FerrySails != "15:00" || !heard(v.News, "The clock is running.") {
		t.Errorf("after both are ready: %q at %s, sails %s, news %+v", v.Match, v.Clock, v.FerrySails, v.News)
	}
	if heard(v.News, "Last night a courier") {
		t.Error("news already handed over should not come again")
	}
}

func TestRivalFollowsTheSameRulesAsTheTerminal(t *testing.T) {
	r := newRig(t)
	cs := r.connect()
	r.start(cs)

	if v := r.must(cs, "move", map[string]any{"entrance": "The Inn Door"}); v.Result != "accepted" {
		t.Fatalf("move by a name written with capitals: %s", v.Reason)
	}
	again := r.must(cs, "move", map[string]any{"entrance": "inn door"})
	r.human(match.Action{Kind: match.Move, Via: "inn door"})
	human := r.human(match.Action{Kind: match.Move, Via: "inn door"})
	if again.Result != "refused" || again.Reason != human.Reason {
		t.Errorf("a repeated move: rival %q %q, human %q", again.Result, again.Reason, human.Reason)
	}
	if again.Doing == nil || again.Doing.Action != "move" || again.Doing.SecondsLeft != 10 {
		t.Errorf("the walk in progress: %+v", again.Doing)
	}
	if len(again.Actions) != 1 || again.Actions[0].Tool != "stop" {
		t.Errorf("while busy only stop is offered: %+v", again.Actions)
	}

	r.clock.Advance(10 * time.Second)
	v := r.must(cs, "observe", nil)
	if v.Room != "Lantern Inn" || v.CameInBy != "inn door" || !heard(v.News, "You come in by the inn door") {
		t.Fatalf("after the walk: in %q by %q, news %+v", v.Room, v.CameInBy, v.News)
	}
	r.clock.Advance(10 * time.Second)
	if v := r.must(cs, "observe", nil); v.Room != "Lantern Inn" {
		t.Errorf("a repeated request moved the rival twice: now in %q", v.Room)
	}

	v = r.must(cs, "move", map[string]any{"entrance": "net alley"})
	want := "There is no net alley out of the Lantern Inn. You stay where you are."
	if v.Result != "refused" || v.Reason != want || v.Room != "Lantern Inn" {
		t.Errorf("a move with no such exit: %q %q, in %q", v.Result, v.Reason, v.Room)
	}
	if v := r.must(cs, "board", nil); v.Result != "refused" || !strings.Contains(v.Reason, "you are in the Lantern Inn") {
		t.Errorf("boarding away from the dock: %q %q", v.Result, v.Reason)
	}
}

func TestRivalSeesOnlyItsOwnRoom(t *testing.T) {
	r := newRig(t)
	cs := r.connect()
	r.start(cs)
	r.must(cs, "observe", nil)

	r.human(match.Action{Kind: match.Talk, Person: "porter"})
	v := r.must(cs, "observe", nil)
	if v.RivalHere == nil || v.RivalHere.Doing != "questioning the porter" || !heard(v.News, "Your rival starts questioning the porter.") {
		t.Errorf("in the same room the rival sees the human questioning: %+v %+v", v.RivalHere, v.News)
	}
	r.clock.Advance(15 * time.Second)
	r.human(match.Action{Kind: match.Move, Via: "market stairs"})
	r.clock.Advance(20 * time.Second)

	v = r.must(cs, "observe", nil)
	if v.RivalHere != nil {
		t.Errorf("the human is at the dock, yet the rival sees them: %+v", v.RivalHere)
	}
	if len(v.Journal) != 1 {
		t.Errorf("the porter's answer went to the human only, yet the rival's journal has %d clues", len(v.Journal))
	}
	if !heard(v.News, "Your rival sets off by the market stairs.") {
		t.Errorf("the rival should see the human leave: %+v", v.News)
	}
	for _, n := range v.News {
		if strings.Contains(n.Text, "comes in") || strings.Contains(n.Text, "The porter:") {
			t.Errorf("the rival heard something from another room or a private answer: %q", n.Text)
		}
	}
}

func TestInterceptWatchesAnEntrance(t *testing.T) {
	r := newRig(t)
	cs := r.connect()
	r.start(cs)
	v := r.must(cs, "observe", nil)
	i := slices.IndexFunc(v.Actions, func(a Act) bool { return a.Tool == "intercept" && a.Entrance == "market stairs" })
	if i < 0 || v.Actions[i].Seconds != 10 || v.Actions[i].WatchEnds != "1:10" {
		t.Fatalf("intercept should be offered with its time and end: %+v", v.Actions)
	}
	if v := r.must(cs, "intercept", map[string]any{"entrance": "market stairs"}); v.Result != "accepted" {
		t.Fatalf("intercept: %s", v.Reason)
	}
	o := r.humanSees()
	if len(o.Others) != 1 || o.Others[0].Watching != "market stairs" {
		t.Errorf("the human saw the watch prepared, so should see its entrance: %+v", o.Others)
	}
	r.clock.Advance(10 * time.Second)
	if v := r.must(cs, "observe", nil); v.Doing == nil || !v.Doing.WatchSet || v.Doing.Action != "intercept" {
		t.Errorf("the watch should be set after 10s: %+v", v.Doing)
	}
}

func TestWaitReturnsAtOnceForNewsThatCameFirst(t *testing.T) {
	r := newRig(t)
	cs := r.connect()
	r.start(cs)
	r.must(cs, "observe", nil)
	// the human sets off between the rival's look and its wait
	r.human(match.Action{Kind: match.Move, Via: "inn door"})
	began := time.Now()
	v := r.must(cs, "wait_for_event", map[string]any{"timeout_seconds": 45})
	if took := time.Since(began); took > 2*time.Second {
		t.Errorf("the wait took %v though the news was already there", took)
	}
	if v.Waited == nil || v.Waited.Ended != "news" || !heard(v.News, "Your rival sets off by the inn door.") {
		t.Errorf("the wait should hand over the news: %+v %+v", v.Waited, v.News)
	}
}

func TestWaitWakesWhenSomethingHappens(t *testing.T) {
	r := newRig(t)
	cs := r.connect()
	r.start(cs)
	r.must(cs, "move", map[string]any{"entrance": "inn door"})
	got := make(chan View, 1)
	go func() {
		v, err := call(cs, "wait_for_event", map[string]any{"timeout_seconds": 45})
		if err != nil {
			t.Error(err)
		}
		got <- v
	}()
	select {
	case v := <-got:
		t.Fatalf("the wait returned before anything happened: %+v", v.News)
	case <-time.After(200 * time.Millisecond):
	}
	r.clock.Advance(10 * time.Second)
	select {
	case v := <-got:
		if v.Waited == nil || v.Waited.Ended != "news" || !heard(v.News, "You come in by the inn door") || v.Room != "Lantern Inn" {
			t.Errorf("the wait should end with the arrival: %+v %+v in %q", v.Waited, v.News, v.Room)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the wait did not wake when the walk finished")
	}
}

func TestWaitTimesOutWithNothingNew(t *testing.T) {
	r := newRig(t)
	cs := r.connect()
	r.start(cs)
	r.must(cs, "observe", nil)
	began := time.Now()
	v := r.must(cs, "wait_for_event", map[string]any{"timeout_seconds": 1})
	if took := time.Since(began); took < time.Second || took > 3*time.Second {
		t.Errorf("a 1s wait took %v", took)
	}
	if v.Waited == nil || v.Waited.Ended != "timeout" || len(v.News) != 0 || v.Match != "running" {
		t.Errorf("a quiet wait: %+v, news %+v, match %q", v.Waited, v.News, v.Match)
	}
}

func TestWaitEndsWithTheMatch(t *testing.T) {
	r := newRig(t)
	cs := r.connect()
	r.start(cs)
	r.must(cs, "observe", nil)
	r.clock.Advance(15 * time.Minute)
	v := r.must(cs, "wait_for_event", nil)
	if v.Match != "over" || v.Outcome == nil || v.Outcome.Won || !heard(v.News, "The ferry sails at 15:00.") {
		t.Fatalf("at departure: %q, outcome %+v, news %+v", v.Match, v.Outcome, v.News)
	}
	v = r.must(cs, "wait_for_event", map[string]any{"timeout_seconds": 45})
	if v.Waited == nil || v.Waited.Ended != "match over" || len(v.News) != 0 {
		t.Errorf("a wait after the match: %+v, news %+v", v.Waited, v.News)
	}
	if v := r.must(cs, "search", nil); v.Result != "refused" || !strings.Contains(v.Reason, "the match is over") {
		t.Errorf("an action after the match: %q %q", v.Result, v.Reason)
	}
}

func TestReconnectingGivesBackTheSameRival(t *testing.T) {
	r := newRig(t)
	first := r.connect()
	r.start(first)
	r.must(first, "move", map[string]any{"entrance": "inn door"})
	r.clock.Advance(10 * time.Second)
	r.must(first, "observe", nil)
	first.Close()
	r.humanSees()

	again := r.connect()
	v := r.must(again, "observe", nil)
	if v.Room != "Lantern Inn" || v.Match != "running" || len(v.Journal) != 1 || len(v.News) != 0 {
		t.Errorf("after reconnecting: in %q, %q, journal %d, news %+v", v.Room, v.Match, len(v.Journal), v.News)
	}
	v = r.must(again, "observe", map[string]any{"all_events": true})
	if !heard(v.News, "Last night a courier") || !heard(v.News, "You come in by the inn door") {
		t.Errorf("all_events should replay the whole feed: %+v", v.News)
	}
	if o := r.humanSees(); !told(o, "Your rival has reconnected.") {
		t.Errorf("the human should hear the rival reconnected: %+v", o.Events)
	}
}

func TestNewerClientTakesTheSeat(t *testing.T) {
	r := newRig(t)
	older := r.connect()
	r.must(older, "observe", nil)
	newer := r.connect()
	r.must(newer, "observe", nil)
	_, err := call(older, "observe", nil)
	if err == nil || !strings.Contains(err.Error(), "another client has taken over the rival") {
		t.Errorf("the older client should be refused: %v", err)
	}
	check := r.connect() // a health check: connects and lists tools, never plays
	if _, err := check.ListTools(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if v, err := call(newer, "ready", nil); err != nil || v.Result != "accepted" {
		t.Errorf("a client that only connected should not take the seat: %v %+v", err, v)
	}
}

func TestShutdownEndsAWait(t *testing.T) {
	r := newRig(t)
	cs := r.connect()
	r.start(cs)
	r.must(cs, "observe", nil)
	got := make(chan error, 1)
	go func() {
		_, err := call(cs, "wait_for_event", map[string]any{"timeout_seconds": 45})
		got <- err
	}()
	time.Sleep(100 * time.Millisecond)
	r.stop()
	select {
	case err := <-got:
		if err == nil || !strings.Contains(err.Error(), "the match has closed") {
			t.Errorf("a wait cut short by shutdown: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown did not end the wait")
	}
}
