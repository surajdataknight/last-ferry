package web

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/surajdataknight/last-ferry/internal/match"
)

// table is a running match served to the page, with a clock the test moves.
type table struct {
	t     *testing.T
	host  *match.Host
	clock *match.FakeClock
	srv   *Server
	http  *httptest.Server
}

func newTable(t *testing.T, players ...match.PlayerID) *table {
	t.Helper()
	clock := match.NewFakeClock()
	m, err := match.New(match.Standard(1), clock, players...)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	host := match.Run(ctx, m)
	srv := New(host, match.You, Info{Match: "15-minute match", Against: "against the practice rival"})
	hs := httptest.NewServer(srv.Handler())
	t.Cleanup(hs.Close)
	return &table{t: t, host: host, clock: clock, srv: srv, http: hs}
}

func (tb *table) call(method, path, key, body string) (int, string) {
	tb.t.Helper()
	req, err := http.NewRequest(method, tb.http.URL+path, strings.NewReader(body))
	if err != nil {
		tb.t.Fatal(err)
	}
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		tb.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func (tb *table) look() (View, string) {
	tb.t.Helper()
	code, body := tb.call("GET", "/api/view", tb.srv.key, "")
	if code != http.StatusOK {
		tb.t.Fatalf("view: %d %s", code, body)
	}
	var v View
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		tb.t.Fatal(err)
	}
	return v, body
}

func (tb *table) ask(req, kind, via, person string) Answer {
	tb.t.Helper()
	b, _ := json.Marshal(Request{Req: req, Kind: kind, Via: via, Person: person})
	code, body := tb.call("POST", "/api/do", tb.srv.key, string(b))
	if code != http.StatusOK {
		tb.t.Fatalf("do %s: %d %s", kind, code, body)
	}
	var a Answer
	if err := json.Unmarshal([]byte(body), &a); err != nil {
		tb.t.Fatal(err)
	}
	return a
}

func (tb *table) rival(a match.Action) {
	tb.t.Helper()
	r, err := tb.host.Do(context.Background(), match.Rival, a)
	if err != nil || !r.OK {
		tb.t.Fatalf("rival %+v: %v %s", a, err, r.Reason)
	}
}

func count(v View, text string) int {
	n := 0
	for _, e := range v.Events {
		if strings.Contains(e.Text, text) {
			n++
		}
	}
	return n
}

func TestCallsNeedTheKey(t *testing.T) {
	tb := newTable(t)
	for _, key := range []string{"", "wrong", strings.ToUpper(tb.srv.key) + "x"} {
		if code, _ := tb.call("GET", "/api/view", key, ""); code != http.StatusForbidden {
			t.Errorf("view with key %q: %d, want 403", key, code)
		}
		if code, _ := tb.call("POST", "/api/do", key, `{"req":"1","kind":"ready"}`); code != http.StatusForbidden {
			t.Errorf("do with key %q: %d, want 403", key, code)
		}
	}
	if v, _ := tb.look(); v.Ready || v.State != "waiting" {
		t.Fatalf("a call without the key acted: ready %v, state %s", v.Ready, v.State)
	}
	l, err := Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if link := tb.srv.URL(l); !strings.HasPrefix(link, "http://127.0.0.1:") || !strings.HasSuffix(link, "/?key="+tb.srv.key) {
		t.Errorf("the link should be on this computer only, with the key: %s", link)
	}
	if other := New(tb.host, match.You, Info{}); other.key == tb.srv.key || len(other.key) < 20 {
		t.Errorf("keys should be long and fresh each time: %q, %q", tb.srv.key, other.key)
	}
}

func TestViewIsYourOwn(t *testing.T) {
	tb := newTable(t, match.You, match.Rival)
	tb.rival(match.Action{Kind: match.Ready})
	if a := tb.ask("r", "ready", "", ""); !a.OK {
		t.Fatalf("ready: %+v", a)
	}
	tb.rival(match.Action{Kind: match.Talk, Person: "porter"})
	v, _ := tb.look()
	if len(v.Others) != 1 || v.Others[0].Doing != "questioning the porter" {
		t.Fatalf("you should see your rival questioning the porter: %+v", v.Others)
	}
	tb.clock.Advance(15 * time.Second)
	tb.rival(match.Action{Kind: match.Move, Via: "net alley"})
	tb.clock.Advance(30 * time.Second)
	tb.rival(match.Action{Kind: match.Move, Via: "towpath"})
	tb.clock.Advance(40 * time.Second)

	rival, err := tb.host.Observe(context.Background(), match.Rival, 0)
	if err != nil || rival.Room.Name != "Canal Bridge" || len(rival.Journal) != 2 {
		t.Fatalf("the rival should be on the bridge with two clues: %s, %v, %v", rival.Room.Name, rival.Journal, err)
	}
	clue := rival.Journal[1].Text
	for _, path := range []string{"/api/view", "/api/view?since=0&player=rival", "/api/view?id=rival"} {
		code, body := tb.call("GET", path, tb.srv.key, "")
		if code != http.StatusOK {
			t.Fatalf("%s: %d", path, code)
		}
		for _, secret := range []string{clue, "Canal Bridge", "towpath"} {
			if strings.Contains(body, secret) {
				t.Errorf("%s shows the rival's private %q", path, secret)
			}
		}
		var v View
		json.Unmarshal([]byte(body), &v)
		if v.Room.Name != "Fish Market" || len(v.Others) != 0 || len(v.Journal) != 1 {
			t.Errorf("%s: want you alone in the market with one clue; got %s, %+v, %d clues",
				path, v.Room.Name, v.Others, len(v.Journal))
		}
	}
}

func TestRepeatedRequestActsOnce(t *testing.T) {
	tb := newTable(t)
	tb.ask("r", "ready", "", "")
	for range 3 {
		if a := tb.ask("click-1", "move", "inn door", ""); !a.OK {
			t.Fatalf("the same request again should get the first answer: %+v", a)
		}
	}
	v, _ := tb.look()
	if n := count(v, "You start walking"); n != 1 {
		t.Fatalf("one click sent three times started %d walks", n)
	}
	tb.clock.Advance(10 * time.Second)
	if a := tb.ask("click-1", "move", "inn door", ""); !a.OK {
		t.Fatalf("after the walk: %+v", a)
	}
	v, _ = tb.look()
	if v.Room.ID != "inn" || v.Doing != nil || count(v, "You start walking") != 1 {
		t.Fatalf("the repeat after arrival walked again: in %s, doing %+v", v.Room.ID, v.Doing)
	}
	if a := tb.ask("click-2", "move", "inn door", ""); !a.OK {
		t.Fatalf("a new click is a new request: %+v", a)
	}
	if a := tb.ask("click-3", "search", "", ""); a.OK || !strings.Contains(a.Reason, "busy") {
		t.Fatalf("a second action while walking should be refused as busy: %+v", a)
	}
}

func TestActionsNameTheirTarget(t *testing.T) {
	tb := newTable(t)
	tb.ask("r", "ready", "", "")
	if a := tb.ask("1", "talk", "", "clerk"); a.OK || !strings.Contains(a.Reason, "not here") {
		t.Fatalf("questioning the clerk from the market: %+v", a)
	}
	if a := tb.ask("2", "talk", "", "porter"); !a.OK {
		t.Fatalf("questioning the porter: %+v", a)
	}
	v, _ := tb.look()
	if v.Doing == nil || v.Doing.What != "questioning the porter" || v.Doing.Since != 0 || v.Doing.Ends != 15000 {
		t.Fatalf("doing: %+v", v.Doing)
	}
}

func TestBadRequests(t *testing.T) {
	tb := newTable(t)
	for _, body := range []string{`nonsense`, `{"req":"1","kind":"fly"}`, `{"kind":"ready"}`,
		`{"req":"` + strings.Repeat("x", 65) + `","kind":"ready"}`} {
		if code, _ := tb.call("POST", "/api/do", tb.srv.key, body); code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400", body, code)
		}
	}
	if code, _ := tb.call("GET", "/api/do", tb.srv.key, ""); code == http.StatusOK {
		t.Error("GET /api/do should not act")
	}
}

func TestViewCarriesTheMapAndTimes(t *testing.T) {
	tb := newTable(t)
	v, _ := tb.look()
	if v.Departs != 15*60*1000 || len(v.Bells) != 3 || v.Bells[0] != 5*60*1000 {
		t.Errorf("times: departs %d, bells %v", v.Departs, v.Bells)
	}
	if len(v.Map.Rooms) != 4 || len(v.Map.Passages) != 3 || v.Map.Width != 6 || v.Map.Height != 4 {
		t.Errorf("map: %+v", v.Map)
	}
	if v.Match.Against != "against the practice rival" || v.Room.Name != "Fish Market" {
		t.Errorf("info or room: %+v, %s", v.Match, v.Room.Name)
	}
	if len(v.Options) == 0 || v.Options[0].ID != "move:net alley" || v.Options[0].Via != "net alley" || v.Options[0].Dir != "north" {
		t.Errorf("options: %+v", v.Options)
	}
	_, all := tb.look()
	code, since := tb.call("GET", "/api/view?since=2", tb.srv.key, "")
	var w View
	json.Unmarshal([]byte(since), &w)
	if code != http.StatusOK || len(w.Events) != len(v.Events)-2 || w.Events[0].Seq != 3 || len(all) <= len(since) {
		t.Errorf("since=2: %d events from seq %d, want %d", len(w.Events), w.Events[0].Seq, len(v.Events)-2)
	}
}

func TestViewSaysWhoWalksWhere(t *testing.T) {
	tb := newTable(t, match.You, match.Rival)
	tb.rival(match.Action{Kind: match.Ready})
	tb.ask("r1", "ready", "", "")
	tb.rival(match.Action{Kind: match.Move, Via: "inn door"})
	v, _ := tb.look()
	if len(v.Others) != 1 || v.Others[0].Via != "inn door" || v.Others[0].Ends != 10_000 {
		t.Fatalf("the rival setting off: %+v", v.Others)
	}
	tb.clock.Advance(10 * time.Second)
	tb.rival(match.Action{Kind: match.Move, Via: "inn door"})
	tb.clock.Advance(10 * time.Second)
	tb.ask("w1", "move", "net alley", "")
	v, _ = tb.look()
	if v.Doing == nil || v.Doing.Via != "net alley" {
		t.Errorf("your walk: %+v", v.Doing)
	}
	in := v.Events[len(v.Events)-2]
	if in.Who != "rival" || in.Via != "inn door" || !in.In {
		t.Errorf("the rival coming in: %+v", in)
	}
}

func TestPageIsServedWithItsHeaders(t *testing.T) {
	tb := newTable(t)
	res, err := http.Get(tb.http.URL + "/?key=" + tb.srv.key)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || !bytes.Contains(b, []byte(`<div id="app">`)) {
		t.Fatalf("page: %d %.200s", res.StatusCode, b)
	}
	for h, want := range map[string]string{"Referrer-Policy": "no-referrer", "X-Content-Type-Options": "nosniff",
		"Content-Security-Policy": "default-src 'self'"} {
		if !strings.Contains(res.Header.Get(h), want) {
			t.Errorf("%s: %q", h, res.Header.Get(h))
		}
	}
}

func TestClosedMatchSaysSo(t *testing.T) {
	clock := match.NewFakeClock()
	m, _ := match.New(match.Standard(1), clock)
	ctx, cancel := context.WithCancel(context.Background())
	host := match.Run(ctx, m)
	cancel()
	<-host.Done()
	srv := New(host, match.You, Info{})
	hs := httptest.NewServer(srv.Handler())
	defer hs.Close()
	req, _ := http.NewRequest("GET", hs.URL+"/api/view", nil)
	req.Header.Set("Authorization", "Bearer "+srv.key)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("closed match: %d, want 503", res.StatusCode)
	}
}
