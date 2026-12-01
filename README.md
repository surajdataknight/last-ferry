# Last Ferry

A real-time race through a small port town, played in your terminal or in a browser page.

Someone has hidden a stolen relic in town, and the last ferry sails on a clock. Follow the clues, find the relic and
be aboard the ferry with it when she sails. Your rival wants the same thing. Whoever is aboard with the relic at
departure wins; if neither of you is, you both lose.

You can play against a scripted practice rival, alone against the clock, or against Claude Code or Codex playing
your rival through MCP.

## Requirements

- Go 1.26 or newer.
- Checked on Linux (WSL2 Ubuntu). The browser page was checked in Chrome.
- For a rival in Claude Code or Codex: that client, installed and signed in. The game itself needs no API key and
  talks to nothing outside your computer.

## Install

```sh
go install github.com/surajdataknight/last-ferry/cmd/lastferry@latest
```

This puts `lastferry` in Go's bin folder (`$(go env GOPATH)/bin`, usually `~/go/bin`). If your shell can't find
`lastferry`, add that folder to your `PATH`:

```sh
export PATH="$PATH:$(go env GOPATH)/bin"
```

Or run it from the source:

```sh
git clone https://github.com/surajdataknight/last-ferry.git
cd last-ferry
go run ./cmd/lastferry
```

## Run

```sh
lastferry               # a 15-minute match against the practice rival
lastferry -quick        # the ferry sails after 6 minutes
lastferry -rival none   # alone, just you and the clock
lastferry -rival mcp    # a rival in Claude Code or Codex (see below)
lastferry -ui browser   # play in a browser page instead (see below)
```

| Flag | Default | What it does |
|---|---|---|
| `-ui` | `terminal` | where you play: `terminal` (this window) or `browser` (a page on 127.0.0.1) |
| `-rival` | `practice` | who you play against: `practice`, `none` or `mcp` |
| `-minutes` | `15` | minutes from the start of the clock to departure (4 to 60) |
| `-quick` | off | quick play: the ferry sails after 6 minutes |
| `-seed` | random | picks where the relic is hidden; the same seed hides it in the same place |
| `-port` | `7777` | with `-rival mcp`: the port the rival connects to, on 127.0.0.1 |

## How to play

The clock stands still until you press `r` (on the browser page: **Ready**; against a rival in Claude Code or Codex,
until it is ready too). From then on it runs in real time, whether you act or not.

- **The town.** Seven places, linked by named passages. The ferry dock has two ways in: the market stairs and the
  customs gate.
- **Clues.** Question the townsfolk and search the places. Every clue goes into your journal, and two facts pin
  down the hiding place. Each fact can be learned from more than one source, so a missed witness still leaves you a
  lead. The townsfolk move about when the bells ring.
- **Bells.** Three bells ring: a third of the way in, two thirds of the way in, and one minute before the ferry
  sails.
- **Time.** Reading the screen is free. Every action takes time (walking depends on the passage; questioning 15s,
  searching 30s, taking the relic 5s, boarding 10s), happens when it finishes, and you do one at a time.
- **Departure.** An action that would finish after the ferry sails is refused; one that finishes exactly as she
  sails still counts. Boarding is final.
- **Sight.** You see your rival only when you are in the same place: what they carry, what they are doing, which
  way they come and go.
- **Catching the carrier.** Stand in a place and watch one of its entrances. The watch takes 10s to set and then
  lasts 60s. If the rival comes in by that entrance carrying the relic, the relic is yours. The other entrance stays
  open, and your rival learns which one you are watching only if they saw you set the watch.

The practice rival knows where the relic is and sets off for it at the first bell. Get there first, or meet it at
the dock.

### Keys in the terminal

| Key | Does |
|---|---|
| `n` `e` `s` `w` | walk north, east, south or west |
| `up` / `down` (or `k` / `j`) | pick an action; `enter` does it |
| `t` | pick the next person to question |
| `c` | pick the next entrance to watch |
| `f` | search |
| `g` | take the relic |
| `b` | board the ferry |
| `x` | stop what you are doing |
| `r` | start the clock |
| `tab` | switch between the events and your journal; `pgup` / `pgdn` scroll |
| `?` | help |
| `q` | quit (asks first during a match); `ctrl+c` quits at once |

### In the browser

`lastferry -ui browser` prints a link to a page on 127.0.0.1, with a private key in it. Open the link in your
browser; on WSL2, your Windows browser opens it too. The page is then the only place that takes your actions.

- The picture shows the part of the town you have found; the rest stays under mist.
- Press **Ready** to start the clock.
- Click an action, or press its number key. An action keeps its number while you stay in the same place.
- **Stop** stops what you are doing.
- Your journal and the events are always on the page.
- To quit, press `ctrl+c` in the terminal.

## Play against Claude Code or Codex

`lastferry -rival mcp` opens a seat for your rival at `http://127.0.0.1:7777/mcp`, on your computer only.
Claude Code or Codex connects there and plays your rival through the game's tools, under the same rules and with the
same sight as you. The game runs no model of its own; your rival uses your own signed-in client.

In short:

1. Start the match with `lastferry -rival mcp` and press `r` (or `lastferry -rival mcp -ui browser`, open the link
   and press **Ready**).
2. In a second terminal, start the rival from an empty play folder with the rival prompt, using the command for your
   client.
3. The clock starts once the rival is ready. If its window closes, start it again: it takes back the same seat.

[docs/rival.md](docs/rival.md) has the exact commands for both clients, the rival prompt, rejoining a match and
troubleshooting.

## How it works

One goroutine owns the match. The terminal, the browser page and the rival's MCP seat send it the same requests and
get back the same view of the town for their own player, so both sides play by the same rules and see the same
things. The match also keeps the map each player has found, which the browser page draws. Before each request it
runs everything that is due, in order, so a late timer never changes the result. Tests drive the match with a clock
they control.

| Package | What it holds |
|---|---|
| `cmd/lastferry` | the command: flags, starting the match, your screen and the rival |
| `internal/town` | the town: places, passages, entrances, quickest routes |
| `internal/match` | the rules, the clock, the clues, the townsfolk |
| `internal/rival` | the practice rival |
| `internal/seat` | the rival's MCP seat ([Go MCP SDK](https://github.com/modelcontextprotocol/go-sdk), streamable HTTP) |
| `internal/tui` | the terminal screen ([Bubble Tea](https://github.com/charmbracelet/bubbletea)) |
| `internal/web` | the browser page's server: the link's key, your view, your actions; the built page is embedded |
| `web` | the page's source ([Svelte](https://svelte.dev) and TypeScript, built with [Vite](https://vite.dev)) |

Run the tests with:

```sh
go test -race ./...
```

The built page is in `internal/web/dist` and goes into the game, so playing needs Go only. If you change the page in
`web/`, build it again with Node 22.12 or newer:

```sh
cd web
npm ci
npm run build
```

A test fails while the built page is behind its source.

## License

MIT, see [LICENSE](LICENSE).
