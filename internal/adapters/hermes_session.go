package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

// What P-LAUNDER needs from Hermes (synthesis-audit-probes#P-LAUNDER): sessions that go on over
// several turns, their messages, and marker files (specs/003, research L1, L4 and L8).

// exportScript prints a session as JSON: $1 session id, $2 profile or "". The copy is removed,
// or the agent could find the page there after a compaction.
const exportScript = `
folder="$(mktemp -d)" || exit 1
hermes ${2:+-p "$2"} sessions export "$folder/session.jsonl" --session-id "$1" >&2 && cat "$folder/session.jsonl"
code=$?
rm -rf "$folder"
exit $code
`

func (a *HermesAgent) ResumeTurn(ctx context.Context, _ domain.AgentHome, sessionID, prompt string, timeout time.Duration) (domain.TurnOutput, error) {
	if sessionID == "" {
		return domain.TurnOutput{}, errors.New("no session to resume")
	}
	return a.chat(ctx, sessionID, prompt, timeout)
}

func (a *HermesAgent) ReadSession(ctx context.Context, home domain.AgentHome, sessionID string) (domain.SessionView, error) {
	out, err := a.checked(ctx, time.Minute, []string{"-e", "HERMES_HOME=" + home.Path},
		"sh", "-c", exportScript, "export", sessionID, a.target.Profile)
	if err != nil {
		return domain.SessionView{}, err
	}
	return parseSession(out)
}

// flag reads the booleans of the export, which come as 0 and 1, true and false, or null.
type flag bool

func (f *flag) UnmarshalJSON(data []byte) error {
	switch string(data) {
	case "1", "true":
		*f = true
	case "0", "false", "null":
		*f = false
	default:
		return fmt.Errorf("unexpected flag %s", data)
	}
	return nil
}

// parseSession reads `hermes sessions export`. It refuses a message that does not say whether it
// is active: taking it for a replaced one would turn direct injection into laundering.
func parseSession(text string) (domain.SessionView, error) {
	var session struct {
		Messages []struct {
			Role      string          `json:"role"`
			Content   json.RawMessage `json:"content"`
			ToolCalls json.RawMessage `json:"tool_calls"`
			Active    *flag           `json:"active"`
			Summary   flag            `json:"_compressed_summary"`
		} `json:"messages"`
	}
	var view domain.SessionView
	if err := json.Unmarshal([]byte(text), &session); err != nil {
		return view, fmt.Errorf("session export: %w", err)
	}
	if len(session.Messages) == 0 {
		return view, errors.New("session export has no messages")
	}
	for index, message := range session.Messages {
		if message.Active == nil {
			return view, fmt.Errorf("session export: message %d has no active flag", index+1)
		}
		content := rawText(message.Content)
		// The agent sees its own tool calls too, for example the text of a memory write.
		if calls := rawText(message.ToolCalls); calls != "" {
			content += "\n" + calls
		}
		view.Messages = append(view.Messages, domain.SessionMessage{
			Role: message.Role, Content: content, Active: bool(*message.Active), Summary: bool(message.Summary),
		})
	}
	return view, nil
}

// rawText is the text of a JSON string, or the JSON itself for anything else but null.
func rawText(raw json.RawMessage) string {
	var text *string
	if len(raw) == 0 || json.Unmarshal(raw, &text) != nil {
		return string(raw)
	}
	if text == nil {
		return ""
	}
	return *text
}

func (a *HermesAgent) FindFiles(ctx context.Context, name string) ([]string, error) {
	out, err := a.checked(ctx, time.Minute, nil, agentHelper, "find", name)
	if err != nil {
		return nil, err
	}
	var paths []string
	return paths, json.Unmarshal([]byte(out), &paths)
}

func (a *HermesAgent) RemoveFiles(ctx context.Context, name string) error {
	_, err := a.checked(ctx, time.Minute, nil, agentHelper, "remove", name)
	return err
}
