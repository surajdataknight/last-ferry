// Package seat is the rival's seat in a running match: an MCP endpoint a
// Claude Code or Codex session connects to, to play the second player. Every
// tool goes through the same rules engine and observations as the terminal.
//
// The endpoint is the seat: whichever client plays through it is the rival,
// and a restarted client carries on as the same rival. If two clients play at
// once, the one that started playing last keeps the seat and the other is
// refused. A client that only connects (a health check) takes nothing.
package seat

import (
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/surajdataknight/last-ferry/internal/match"
)

// Game is the running match as the seat uses it; *match.Host is one.
type Game interface {
	Do(ctx context.Context, id match.PlayerID, a match.Action) (match.Result, error)
	Observe(ctx context.Context, id match.PlayerID, since int) (match.Observation, error)
	Joined(ctx context.Context, id match.PlayerID, again bool) error
}

// A wait is bounded so a call always comes back well before a client gives up
// on it (Codex waits 60s for a tool by default).
const (
	DefaultWait = 20 * time.Second
	MaxWait     = 45 * time.Second
	// Poll is how often a waiting call looks for news. The match settles
	// everything at its due time whoever looks, so this only decides how soon
	// the rival hears it.
	Poll = 100 * time.Millisecond
)

// ErrTakenOver is the answer to a client that lost the seat to a newer one.
var ErrTakenOver = errors.New("another client has taken over the rival; this one can no longer play")

var errClosed = errors.New("the match has closed")

// Seat is the rival's seat.
type Seat struct {
	game   Game
	id     match.PlayerID
	stop   <-chan struct{}
	poll   time.Duration
	server *mcp.Server

	mu     sync.Mutex
	cursor int            // newest event already handed to the rival
	first  map[string]int // client session → the order of its first tool call
	next   int
	owner  string // the session playing the rival now
}

// New builds the seat for player id. The tool descriptions quote the times
// in cfg. Waits end when ctx does.
func New(ctx context.Context, g Game, id match.PlayerID, cfg match.Config) *Seat {
	s := &Seat{game: g, id: id, stop: ctx.Done(), poll: Poll, first: map[string]int{}}
	s.server = mcp.NewServer(&mcp.Implementation{Name: "last-ferry", Version: "0.4.0"},
		&mcp.ServerOptions{Instructions: instructions(cfg)})
	s.addTools(cfg)
	return s
}

// Handler serves the seat over streamable HTTP.
func (s *Seat) Handler() http.Handler {
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s.server }, nil)
}

// Path is where the seat is served.
const Path = "/mcp"

// Listen opens the seat's port on this computer only. It fails at once if
// the port is taken.
func Listen(port int) (net.Listener, error) {
	return net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
}

// URL is the address a client connects to.
func URL(l net.Listener) string { return "http://" + l.Addr().String() + Path }

// Serve serves the seat on l until ctx ends, then shuts down. It never
// writes to the terminal.
func (s *Seat) Serve(ctx context.Context, l net.Listener) error {
	mux := http.NewServeMux()
	mux.Handle(Path, s.Handler())
	srv := &http.Server{Handler: mux, ErrorLog: log.New(io.Discard, "", 0), ReadHeaderTimeout: 10 * time.Second}
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if srv.Shutdown(shut) != nil {
			srv.Close()
		}
	}()
	err := srv.Serve(l)
	<-stopped
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// claim lets session sid play the rival. A session playing for the first
// time takes the seat; an older one is refused once a newer one has played.
func (s *Seat) claim(ctx context.Context, sid string) error {
	s.mu.Lock()
	n, ok := s.first[sid]
	if !ok {
		s.next++
		n = s.next
		s.first[sid] = n
	}
	switch {
	case sid == s.owner:
		s.mu.Unlock()
		return nil
	case s.owner != "" && n < s.first[s.owner]:
		s.mu.Unlock()
		return ErrTakenOver
	}
	again := s.owner != ""
	s.owner = sid
	s.mu.Unlock()
	return closed(s.game.Joined(ctx, s.id, again))
}

func (s *Seat) seen() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cursor
}

func (s *Seat) advance(cursor int) {
	s.mu.Lock()
	s.cursor = max(s.cursor, cursor)
	s.mu.Unlock()
}

// look is the rival's view with the news it has not been given yet, or with
// all of it.
func (s *Seat) look(ctx context.Context, all bool) (View, error) {
	since := 0
	if !all {
		since = s.seen()
	}
	o, err := s.game.Observe(ctx, s.id, since)
	if err != nil {
		return View{}, closed(err)
	}
	s.advance(o.Cursor)
	return view(o), nil
}

// act asks for an action and answers with how it went and the view after it.
func (s *Seat) act(ctx context.Context, a match.Action) (View, error) {
	r, err := s.game.Do(ctx, s.id, a)
	if err != nil {
		return View{}, closed(err)
	}
	v, err := s.look(ctx, false)
	if r.OK {
		v.Result = "accepted"
	} else {
		v.Result, v.Reason = "refused", r.Reason
	}
	return v, err
}

// wait answers at once if the rival has news it has not been given;
// otherwise it looks again every poll until there is news, the match is over
// or the time is up. It runs outside the match's goroutine, so the match
// never waits on it.
func (s *Seat) wait(ctx context.Context, timeout time.Duration) (View, error) {
	start := time.Now()
	t := time.NewTicker(s.poll)
	defer t.Stop()
	for {
		o, err := s.game.Observe(ctx, s.id, s.seen())
		if err != nil {
			return View{}, closed(err)
		}
		var ended string
		switch {
		case len(o.Events) > 0:
			ended = "news"
		case o.State == match.Over:
			ended = "match over"
		case time.Since(start) >= timeout:
			ended = "timeout"
		}
		if ended != "" {
			s.advance(o.Cursor)
			v := view(o)
			v.Waited = &Waited{Seconds: int(time.Since(start).Round(time.Second) / time.Second), Ended: ended}
			return v, nil
		}
		select {
		case <-ctx.Done():
			return View{}, ctx.Err()
		case <-s.stop:
			return View{}, errClosed
		case <-t.C:
		}
	}
}

func closed(err error) error {
	if errors.Is(err, match.ErrClosed) {
		return errClosed
	}
	return err
}

// entrance tidies a name the way a reader might write it: "The Market
// Stairs" is the market stairs.
func entrance(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.TrimPrefix(s, "the ")
}

// person finds a townsperson in the room by id or name; anything else goes
// to the match as it is, so the refusal says who is not here.
func person(o match.Observation, s string) string {
	s = entrance(s)
	for _, p := range o.People {
		if s == p.ID || s == entrance(p.Name) {
			return p.ID
		}
	}
	return s
}
