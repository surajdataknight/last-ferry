# Play against a rival in Claude Code or Codex

Start a match with `-rival mcp` and the game opens a seat for the rival at `http://127.0.0.1:7777/mcp`, on this
computer only. A Claude Code or Codex session connects there and plays the rival through the game's tools, under the
same rules and with the same sight as you.

Checked with Claude Code 2.1.333 and Codex CLI 0.172.0 on Linux (WSL2 Ubuntu).

## 1. A play folder and the rival prompt (once)

Start the rival from an empty folder away from the game's source, and keep the prompt there:

```sh
mkdir -p ~/lastferry-play && cd ~/lastferry-play
cat > rival-prompt.txt <<'EOF'
You are the rival in a match of Last Ferry, played against a person. Play only through the lastferry tools. Start with observe with all_events true (it also catches you up if you are rejoining a match), then call ready if your actions list offers it. Keep playing until the match is over: pick an action from the actions list, and whenever you have nothing to decide, call wait_for_event. The clock runs in real time, so decide quickly and never stop to ask me anything. Play to win: be aboard the ferry with the relic when she sails.
EOF
```

## 2. Start the match

```sh
lastferry -rival mcp
```

(From the source: `go run ./cmd/lastferry -rival mcp`.) The header shows where the rival connects. Press `r` when you
are ready; the clock starts once the rival is ready too. If port 7777 is taken, add `-port 7778` and use 7778 in the
rival's command.

To play in a browser page instead, start with `lastferry -rival mcp -ui browser` and open the link it prints. The
page shows where the rival connects; press **Ready** when you are ready.

## 3a. Claude Code as the rival

In a second terminal, in `~/lastferry-play`:

```sh
claude --tools "" --strict-mcp-config \
  --mcp-config '{"mcpServers":{"lastferry":{"type":"http","url":"http://127.0.0.1:7777/mcp"}}}' \
  --allowedTools mcp__lastferry \
  --append-system-prompt "$(cat rival-prompt.txt)"
```

When Claude Code is open, type `play` and press Enter.

- `--tools ""` and `--strict-mcp-config` leave it only the game's tools: no shell, no files, no other servers or
  connectors from your account.
- `--allowedTools mcp__lastferry` lets the game's tools run without asking each time.
- The first time in this folder it asks whether you trust the folder, with "No, exit" picked. Pick
  "Yes, I trust this folder" (it is empty).

## 3b. Codex as the rival

Once, add the game to Codex (this adds it to every Codex session; `codex mcp remove lastferry` takes it away):

```sh
codex mcp add lastferry --url http://127.0.0.1:7777/mcp
```

It says the server "may or may not require login"; the game needs none.

For each match, in a second terminal, in `~/lastferry-play`:

```sh
codex --disable shell_tool --disable unified_exec "$(cat rival-prompt.txt)"
```

- The two `--disable` flags take away Codex's shell. What it keeps (a code runner with no file system or network,
  file patching inside the play folder, images, helpers) cannot read the game's source.
- If Codex's background server is running, it asks every time: "Background server has incompatible feature
  settings". Pick `1. Run without daemon this time`. Option 2 would turn the shell off for all your Codex sessions.
- It asks nothing else: the game marks its tools as changing nothing outside the game.

## Rejoining a match

If the rival's window closes or crashes, start it again with the same command (in Claude Code, type `play` again).
It takes back the same seat: same room, same action, same clues, and it reads the story so far. The events show
"Your rival has reconnected." After a Claude Code restart you may see that line twice: the closing window
reconnects once on its way out. If two rival windows play at once, the one that started playing last keeps the seat
and the other's moves are refused with "another client has taken over the rival".

## Troubleshooting

What players met in real matches, and what to do:

| You see | Do this |
|---|---|
| `lastferry: cannot open port 7777 for the rival (is another match still running?); pick another with -port: ...` | Quit the other match, or start with `-port 7778` and use 7778 in the rival's command. |
| Claude Code answers that it has no lastferry tools | It was asked to play before the game's tools had connected. Type `play` again. `/mcp` should list `lastferry ✔ 10 tools`. |
| Claude Code exits at once: "... was read as a value of --allowedTools, not as a prompt" | A prompt was added at the end of the command. Use the command above, or put `--` before the prompt. |
| Codex: "Background server has incompatible feature settings" | Pick 1, "Run without daemon this time". |
| The events show "Your rival has reconnected." twice | Normal after a Claude Code restart; the new window has the seat. |

The rival thinks for a few seconds between moves, so it is slower than you in a short match; the default 15-minute
match gives it room.
