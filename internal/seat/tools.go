package seat

import (
	"context"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/surajdataknight/last-ferry/internal/match"
)

type noInput struct{}

type observeInput struct {
	AllEvents bool `json:"all_events,omitempty" jsonschema:"true to get your whole event history again, e.g. after a restart"`
}

type entranceInput struct {
	Entrance string `json:"entrance" jsonschema:"the entrance's name as the exits list shows it, e.g. market stairs"`
}

type personInput struct {
	Person string `json:"person" jsonschema:"the person's id or name as the people list shows it, e.g. porter"`
}

type waitInput struct {
	TimeoutSeconds int `json:"timeout_seconds,omitempty" jsonschema:"how long to wait at most, 1 to 45 seconds; 20 if left out"`
}

func instructions(c match.Config) string {
	return fmt.Sprintf(`Last Ferry: you are the rival, a smuggler in a small port town, playing against a human player.
A stolen relic is hidden in one room. Whoever is aboard the ferry carrying the relic when she sails wins; if nobody is, you both lose.
Call ready; the clock starts when both players are ready and then runs in real time (the ferry sails at %s), even while you think or wait.
Reading is free: observe and wait_for_event take no match time. Every other action takes match time and takes effect only when it finishes; you have one action at a time, and stop drops it with no effect. An action that would finish after the ferry sails is refused; one that finishes exactly as she sails counts. Boarding is final.
Clues go into your journal and always mean what they say. You only see your own room: the other player is "your rival", and you see them only when you share a room.
Each answer lists the actions you can take now and the news since your last call. When you have nothing to decide, call wait_for_event.`, clock(c.Length))
}

func (s *Seat) addTools(c match.Config) {
	no := false
	read := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &no}
	game := &mcp.ToolAnnotations{DestructiveHint: &no, OpenWorldHint: &no}

	add(s, &mcp.Tool{Name: "ready", Annotations: game, Description: "Say you are ready. The match clock starts when both " +
		"players are ready; from then on it runs in real time."},
		func(ctx context.Context, _ noInput) (View, error) { return s.act(ctx, match.Action{Kind: match.Ready}) })

	add(s, &mcp.Tool{Name: "observe", Annotations: read, Description: "Look around: your room, its exits by entrance " +
		"name, who is here, what you carry, what you are doing, the clock, the actions you can take now, your journal " +
		"and the news since your last call. Free: takes no match time."},
		func(ctx context.Context, in observeInput) (View, error) { return s.look(ctx, in.AllEvents) })

	add(s, &mcp.Tool{Name: "move", Annotations: game, Description: "Walk out through an exit, named by its entrance " +
		"(e.g. market stairs). Takes the exit's walk time; you stay in this room until you arrive. A player watching " +
		"that entrance on the far side catches you if you carry the relic."},
		func(ctx context.Context, in entranceInput) (View, error) {
			return s.act(ctx, match.Action{Kind: match.Move, Via: entrance(in.Entrance)})
		})

	add(s, &mcp.Tool{Name: "talk", Annotations: game, Description: fmt.Sprintf("Question a person in your room, by id "+
		"(e.g. porter). Takes %s; if they walk off first you get no answer. The answer goes into your journal.", short(c.Talk))},
		func(ctx context.Context, in personInput) (View, error) {
			o, err := s.game.Observe(ctx, s.id, s.seen())
			if err != nil {
				return View{}, closed(err)
			}
			return s.act(ctx, match.Action{Kind: match.Talk, Person: person(o, in.Person)})
		})

	add(s, &mcp.Tool{Name: "search", Annotations: game, Description: fmt.Sprintf("Search your room (%s). In the right "+
		"room you find the relic's hiding place; elsewhere you may find a clue.", short(c.Search))},
		func(ctx context.Context, _ noInput) (View, error) {
			return s.act(ctx, match.Action{Kind: match.Search})
		})

	add(s, &mcp.Tool{Name: "take", Annotations: game, Description: fmt.Sprintf("Take the relic once your search has "+
		"found it (%s). If your rival takes it first, you get nothing.", short(c.Take))},
		func(ctx context.Context, _ noInput) (View, error) { return s.act(ctx, match.Action{Kind: match.Take}) })

	add(s, &mcp.Tool{Name: "intercept", Annotations: game, Description: fmt.Sprintf("Watch one entrance of your room "+
		"to catch the relic carrier: %s to get ready, then the watch is set for %s (it ends when the ferry sails at the "+
		"latest). It catches only someone who comes in by that entrance carrying the relic, and the relic becomes "+
		"yours. Whoever is in the room while you get ready sees which entrance you watch; anyone who comes in later "+
		"only sees you keeping watch. Not possible while you carry the relic.", short(c.WatchPrep), short(c.WatchFor))},
		func(ctx context.Context, in entranceInput) (View, error) {
			return s.act(ctx, match.Action{Kind: match.Watch, Via: entrance(in.Entrance)})
		})

	add(s, &mcp.Tool{Name: "board", Annotations: game, Description: fmt.Sprintf("Board the ferry at the Ferry Dock "+
		"(%s). Final: there is no getting off. You win if you are aboard with the relic when she sails.", short(c.Board))},
		func(ctx context.Context, _ noInput) (View, error) { return s.act(ctx, match.Action{Kind: match.Board}) })

	add(s, &mcp.Tool{Name: "stop", Annotations: game, Description: "Drop the action in progress, with no effect. " +
		"Takes no time."},
		func(ctx context.Context, _ noInput) (View, error) { return s.act(ctx, match.Action{Kind: match.Stop}) })

	add(s, &mcp.Tool{Name: "wait_for_event", Annotations: read, Description: fmt.Sprintf("Wait for news. Returns at "+
		"once if anything happened since your last call; otherwise as soon as something does (your action finishes, "+
		"someone comes or goes, a bell rings, the match ends), or after timeout_seconds (default %d, at most %d). "+
		"Takes no match time, but the clock keeps running while you wait. Use it whenever you have nothing to decide.",
		int(DefaultWait/time.Second), int(MaxWait/time.Second))},
		func(ctx context.Context, in waitInput) (View, error) {
			d := DefaultWait
			if in.TimeoutSeconds > 0 {
				d = min(time.Duration(in.TimeoutSeconds)*time.Second, MaxWait)
			}
			return s.wait(ctx, d)
		})
}

// add registers a tool that first claims the seat for the calling client.
func add[In any](s *Seat, t *mcp.Tool, run func(context.Context, In) (View, error)) {
	mcp.AddTool(s.server, t, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, View, error) {
		if err := s.claim(ctx, req.Session.ID()); err != nil {
			return nil, View{}, err
		}
		v, err := run(ctx, in)
		return nil, v, err
	})
}

func short(d time.Duration) string { return fmt.Sprintf("%ds", int(d/time.Second)) }
