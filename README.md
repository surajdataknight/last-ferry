# Last Ferry

A real-time race through a small port town, played in your terminal.

Someone has hidden a stolen relic in town, and the last ferry sails on a clock. Follow the clues, find the relic and
be aboard the ferry with it when she sails. Your rival wants the same thing. Whoever is aboard with the relic at
departure wins; if neither of you is, you both lose.

You can play against a scripted practice rival, alone against the clock, or against Claude Code or Codex playing
your rival through MCP.

## Requirements

- Go 1.26 or newer.
- Checked on Linux (WSL2 Ubuntu).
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
```

| Flag | Default | What it does |
|---|---|---|
| `-rival` | `practice` | who you play against: `practice`, `none` or `mcp` |
| `-minutes` | `15` | minutes from the start of the clock to departure (4 to 60) |
| `-quick` | off | quick play: the ferry sails after 6 minutes |
| `-seed` | random | picks where the relic is hidden; the same seed hides it in the same place |
| `-port` | `7777` | with `-rival mcp`: the port the rival connects to, on 127.0.0.1 |

## How to play

The clock stands still until you press `r` (against a rival in Claude Code or Codex, until it is ready too). From
then on it runs in real time, whether you act or not.

- **The town.** Seven places, linked by named passages. The ferry dock has two ways in: the market stairs and the
  customs gate.
- **Clues.** Question the townsfolk and search the places. Every clue goes into your journal (`tab`), and two facts
  pin down the hiding place. Each fact can be learned from more than one source, so a missed witness still leaves
  you a lead. The townsfolk move about when the bells ring.
- **Bells.** Three bells ring: a third of the way in, two thirds of the way in, and one minute before the ferry
  sails.
- **Time.** Reading the screen is free. Every action takes time (walking depends on the passage; questioning 15s,
  searching 30s, taking the relic 5s, boarding 10s), happens when it finishes, and you do one at a time.
- **Departure.** An action that would finish after the ferry sails is refused; one that finishes exactly as she
  sails still counts. Boarding is final.
- **Sight.** You see your rival only when you are in the same place: what they carry, what they are doing, which
  way they come and go.
- **Catching the carrier.** Stand in a place and watch one of its entrances (`c`, then `enter`). The watch takes 10s
  to set and then lasts 60s. If the rival comes in by that entrance carrying the relic, the relic is yours. The other
  entrance stays open, and your rival learns which one you are watching only if they saw you set the watch.

The practice rival knows where the relic is and sets off for it at the first bell. Get there first, or meet it at
the dock.

### Keys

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

## Play against Claude Code or Codex

`lastferry -rival mcp` opens a seat for your rival at `http://127.0.0.1:7777/mcp`, on your computer only.
Claude Code or Codex connects there and plays your rival through the game's tools, under the same rules and with the
same sight as you. The game runs no model of its own; your rival uses your own signed-in client.

In short:

1. Start the match with `lastferry -rival mcp` and press `r`.
2. In a second terminal, start the rival from an empty play folder with the rival prompt, using the command for your
   client.
3. The clock starts once the rival is ready. If its window closes, start it again: it takes back the same seat.

[docs/rival.md](docs/rival.md) has the exact commands for both clients, the rival prompt, rejoining a match and
troubleshooting.

## How it works

One goroutine owns the match. The terminal and the rival's MCP seat send it the same requests and get back the same
view of the town for their own player, so both sides play by the same rules and see the same things. Before each
request it runs everything that is due, in order, so a late timer never changes the result. Tests drive the match
with a clock they control.

| Package | What it holds |
|---|---|
| `cmd/lastferry` | the command: flags, starting the match, the terminal and the rival |
| `internal/town` | the town: places, passages, entrances, quickest routes |
| `internal/match` | the rules, the clock, the clues, the townsfolk |
| `internal/rival` | the practice rival |
| `internal/seat` | the rival's MCP seat ([Go MCP SDK](https://github.com/modelcontextprotocol/go-sdk), streamable HTTP) |
| `internal/tui` | the terminal screen ([Bubble Tea](https://github.com/charmbracelet/bubbletea)) |

Run the tests with:

```sh
go test -race ./...
```

## License

MIT, see [LICENSE](LICENSE).
