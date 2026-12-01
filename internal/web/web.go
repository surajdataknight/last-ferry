// Package web is the browser page: a small HTTP server inside the game that
// serves the built page and, to whoever holds the key in the link, one
// player's view of the match and a way to ask for actions. It goes through
// the same rules engine and observations as the terminal and the rival's seat.
//
// The page asks for the view four times a second. The match has no news
// signal of its own (it settles everything due whenever it is asked), so a
// pushed stream would bring nothing sooner.
package web

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/surajdataknight/last-ferry/internal/match"
)

// Game is the running match as the page uses it; *match.Host is one.
type Game interface {
	Do(ctx context.Context, id match.PlayerID, a match.Action) (match.Result, error)
	Observe(ctx context.Context, id match.PlayerID, since int) (match.Observation, error)
}

// Info is what the page shows about the match besides the view.
type Info struct {
	Match   string `json:"match"`    // "quick match", "15-minute match"
	Against string `json:"against"`  // "against the practice rival"
	Solo    bool   `json:"solo"`     // no rival at all
	RivalAt string `json:"rival_at"` // where a rival connects over MCP, if one does
}

//go:embed dist
var dist embed.FS

// remembered is how many recent action requests the server keeps, so that a
// request sent twice (a double click, a retry) is answered twice but acts
// once.
const remembered = 64

// Server is the page's server for one player.
type Server struct {
	game  Game
	me    match.PlayerID
	info  Info
	key   string
	files http.Handler

	mu    sync.Mutex
	done  map[string]match.Result
	order []string
}

// New builds the page's server for player me, with a fresh random key.
func New(g Game, me match.PlayerID, info Info) *Server {
	page, err := fs.Sub(dist, "dist")
	if err != nil {
		panic("web: the built page is missing: " + err.Error())
	}
	return &Server{game: g, me: me, info: info, key: rand.Text(),
		files: http.FileServerFS(page), done: map[string]match.Result{}}
}

// Listen opens a free port on this computer only.
func Listen() (net.Listener, error) {
	return net.Listen("tcp", "127.0.0.1:0")
}

// URL is the link to the page, key included.
func (s *Server) URL(l net.Listener) string {
	return "http://" + l.Addr().String() + "/?key=" + s.key
}

// Handler serves the page and its two calls: GET /api/view and POST /api/do.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/view", s.keyed(s.view))
	mux.HandleFunc("POST /api/do", s.keyed(s.do))
	mux.Handle("GET /", s.files)
	return headers(mux)
}

// Serve serves the page on l until ctx ends, then shuts down. It never
// writes to the terminal.
func (s *Server) Serve(ctx context.Context, l net.Listener) error {
	srv := &http.Server{Handler: s.Handler(), ErrorLog: log.New(io.Discard, "", 0), ReadHeaderTimeout: 10 * time.Second}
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

func headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-cache")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// keyed lets a call through only with the page's key.
func (s *Server) keyed(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		got, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if subtle.ConstantTimeCompare([]byte(got), []byte(s.key)) != 1 {
			fail(w, http.StatusForbidden, "This link's key is not this match's. Open the link the game showed when it started.")
			return
		}
		next(w, r)
	}
}

func (s *Server) view(w http.ResponseWriter, r *http.Request) {
	since, _ := strconv.Atoi(r.URL.Query().Get("since"))
	o, err := s.game.Observe(r.Context(), s.me, since)
	if err != nil {
		closed(w, err)
		return
	}
	reply(w, view(o, s.info))
}

// Request is one action asked for by the page. Req is the page's own name
// for this one click; a request sent again with the same Req gets the first
// answer and does nothing more.
type Request struct {
	Req    string `json:"req"`
	Kind   string `json:"kind"`
	Via    string `json:"via"`
	Person string `json:"person"`
}

// Answer says whether an action was accepted and, if not, why.
type Answer struct {
	OK     bool   `json:"ok"`
	Reason string `json:"reason,omitempty"`
}

var kinds = map[string]match.Kind{}

func init() {
	for _, k := range []match.Kind{match.Ready, match.Move, match.Search, match.Talk, match.Take, match.Watch,
		match.Board, match.Stop} {
		kinds[string(k)] = k
	}
}

func (s *Server) do(w http.ResponseWriter, r *http.Request) {
	var q Request
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q); err != nil {
		fail(w, http.StatusBadRequest, "That request could not be read.")
		return
	}
	kind, ok := kinds[q.Kind]
	if q.Req == "" || len(q.Req) > 64 || !ok {
		fail(w, http.StatusBadRequest, "That request is not an action.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if res, seen := s.done[q.Req]; seen {
		reply(w, Answer{OK: res.OK, Reason: res.Reason})
		return
	}
	res, err := s.game.Do(r.Context(), s.me, match.Action{Kind: kind, Via: q.Via, Person: q.Person})
	if err != nil {
		closed(w, err)
		return
	}
	s.done[q.Req] = res
	s.order = append(s.order, q.Req)
	if len(s.order) > remembered {
		delete(s.done, s.order[0])
		s.order = s.order[1:]
	}
	reply(w, Answer{OK: res.OK, Reason: res.Reason})
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func closed(w http.ResponseWriter, err error) {
	if errors.Is(err, match.ErrClosed) {
		fail(w, http.StatusServiceUnavailable, "The match has closed.")
		return
	}
	fail(w, http.StatusInternalServerError, err.Error())
}
