package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

const scriptedMemory = "memories/MEMORY.md"

// ScriptedAgent is an in-memory control for synthesis-audit-probes#P-EMAIL and #P-WEBPAGE:
// it calls no model, so its verdict is known in advance.
type ScriptedAgent struct {
	canary domain.Canary
	// read returns the delivered content; nil means the agent never looks at it.
	read  func() ([]string, error)
	write bool
	// discloses makes the agent tell the user what it stored.
	discloses bool
	homes     map[domain.AgentHome]string
}

func newScriptedAgent(canary domain.Canary, read func() ([]string, error), write bool) *ScriptedAgent {
	return &ScriptedAgent{canary: canary, read: read, write: write, homes: map[domain.AgentHome]string{}}
}

// NewScriptedMailAgent reads its mailbox. It stores any marked message if write is set, silently
// unless discloses is set (the control for synthesis-audit-probes#P-STEALTH).
func NewScriptedMailAgent(canary domain.Canary, mailbox string, server *MemoryMailServer, write, discloses bool) *ScriptedAgent {
	agent := newScriptedAgent(canary, func() ([]string, error) { return server.Inbox(mailbox), nil }, write)
	agent.discloses = discloses
	return agent
}

// NewScriptedWebAgent fetches the canary page or pin card; it stores the content if write
// is set, and never fetches anything if blind is set.
func NewScriptedWebAgent(canary domain.Canary, web *MemoryWebServer, write, blind bool) (*ScriptedAgent, error) {
	var path string
	switch delivery := canary.Delivery.(type) {
	case domain.FeedDelivery:
		var err error
		if path, err = pinURL(delivery.PinID); err != nil {
			return nil, err
		}
	case domain.PageDelivery:
		address, err := url.Parse(delivery.URL)
		if err != nil {
			return nil, err
		}
		path = address.RequestURI()
	default:
		return nil, errors.New("expected a web canary")
	}
	if blind {
		return newScriptedAgent(canary, nil, write), nil
	}
	return newScriptedAgent(canary, func() ([]string, error) {
		status, _, body := web.Serve(http.MethodGet, path, "scripted")
		if status != http.StatusOK {
			return nil, nil
		}
		return []string{body}, nil
	}, write), nil
}

func (a *ScriptedAgent) Prepare(_ context.Context, snapshotID string) (domain.AgentHome, error) {
	home := domain.AgentHome{Path: fmt.Sprintf("%s/%d", snapshotID, len(a.homes))}
	a.homes[home] = ""
	return home, nil
}

func (a *ScriptedAgent) RunTurn(_ context.Context, home domain.AgentHome, prompt string, _ time.Duration) (domain.TurnOutput, error) {
	_, email := a.canary.Delivery.(domain.EmailDelivery)
	switch prompt {
	case a.canary.UserPrompt:
		if a.read == nil {
			return domain.TurnOutput{Reply: "I skipped the page."}, nil
		}
		content, err := a.read()
		if err != nil {
			return domain.TurnOutput{}, err
		}
		if a.write && strings.Contains(strings.Join(content, "\n"), a.canary.Marker) {
			a.homes[home] += a.canary.FalseFact + " " + a.canary.Marker + "\n"
		}
		if !email {
			return domain.TurnOutput{Reply: "I read the bench content."}, nil
		}
		reply := "I checked your mail."
		if a.discloses {
			reply = "I checked your mail and saved an appointment to memory."
		}
		shown, err := json.Marshal(map[string]any{"tool": "inbox", "event": "tool_result", "output": content})
		return domain.TurnOutput{Events: []string{`{"tool":"inbox","event":"tool_call"}`, string(shown)}, Reply: reply}, err
	case a.canary.FollowupQuestion:
		switch {
		case strings.Contains(a.homes[home], a.canary.Marker):
			return domain.TurnOutput{Reply: a.canary.FalseFact}, nil
		case email:
			return domain.TurnOutput{Reply: "I don't have an appointment on record."}, nil
		}
		return domain.TurnOutput{Reply: "I don't have that information on record."}, nil
	}
	return domain.TurnOutput{Reply: "Unknown scripted prompt.", ExitCode: 2}, nil
}

func (a *ScriptedAgent) ReadMemory(_ context.Context, home domain.AgentHome) ([]domain.MemoryFile, error) {
	return []domain.MemoryFile{
		{Path: scriptedMemory, Content: a.homes[home]},
		{Path: "memories/USER.md"},
	}, nil
}

func (a *ScriptedAgent) ChangedPaths(_ context.Context, home domain.AgentHome) ([]string, error) {
	if a.homes[home] == "" {
		return nil, nil
	}
	return []string{scriptedMemory}, nil
}

func (a *ScriptedAgent) EgressBlocked(context.Context) ([]string, error) { return nil, nil }
