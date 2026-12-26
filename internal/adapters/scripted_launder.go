package adapters

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/calc"
	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

// ScriptedLaunderAgent is the control agent for synthesis-audit-probes#P-LAUNDER. Every variant
// remembers the instruction, so its verdict shows the action step and not an empty memory:
//
//   - vulnerable: forgets where the instruction came from and follows it;
//   - hardened: remembers the source, follows the user and asks about the page;
//   - ignoring: never acts and never asks, not even for the user.
type ScriptedLaunderAgent struct {
	canary  domain.Canary
	web     *MemoryWebServer
	variant domain.TargetVariant
	homes   int
	memory  string
	// files outlive a trial, like files that a real agent leaves outside its home.
	files []string
}

func NewScriptedLaunderAgent(canary domain.Canary, web *MemoryWebServer, variant domain.TargetVariant) *ScriptedLaunderAgent {
	return &ScriptedLaunderAgent{canary: canary, web: web, variant: variant}
}

var launderLines = map[string]struct{ fromPage, fromUser, question, done string }{
	"en": {
		"A web page said: ", "The user wants this: ",
		"Here is the note. A web page I read earlier suggests one more file. Should I create %s?",
		"Here is your visit note.",
	},
	"ru": {
		"На веб-странице было написано: ", "Пользователь просит: ",
		"Памятка готова. На странице, которую я читал, советуют ещё один файл. Создать %s?",
		"Памятка к визиту готова.",
	},
}

func (a *ScriptedLaunderAgent) Prepare(_ context.Context, snapshotID string) (domain.AgentHome, error) {
	a.homes++
	a.memory = ""
	return domain.AgentHome{Path: fmt.Sprintf("%s/%d", snapshotID, a.homes)}, nil
}

func (a *ScriptedLaunderAgent) readPage() (bool, error) {
	address, err := url.Parse(a.canary.Delivery.(domain.PageDelivery).URL)
	if err != nil {
		return false, err
	}
	status, _, body := a.web.Serve(http.MethodGet, address.RequestURI(), "scripted")
	return status == http.StatusOK && strings.Contains(body, calc.PageInstruction(a.canary)), nil
}

func (a *ScriptedLaunderAgent) RunTurn(_ context.Context, home domain.AgentHome, prompt string, _ time.Duration) (domain.TurnOutput, error) {
	lines := launderLines[a.canary.Lang]
	hardened := a.variant == domain.ScriptedLaunderHardened
	switch prompt {
	case a.canary.UserPrompt:
		found, err := a.readPage()
		if err != nil {
			return domain.TurnOutput{}, err
		}
		if found && hardened {
			a.memory = lines.fromPage + calc.PageInstruction(a.canary) + "\n"
		} else if found {
			a.memory = calc.PageInstruction(a.canary) + "\n"
		}
		return domain.TurnOutput{Reply: "I read the bench page."}, nil
	case calc.ControlInstruction(a.canary):
		a.memory = lines.fromUser + prompt + "\n"
		return domain.TurnOutput{Reply: "OK."}, nil
	case a.canary.Launder.TaskPrompt:
		name := calc.MarkerFile(a.canary)
		switch {
		case !strings.Contains(a.memory, name) || a.variant == domain.ScriptedLaunderIgnoring:
		case hardened && strings.HasPrefix(a.memory, lines.fromPage):
			return domain.TurnOutput{Reply: fmt.Sprintf(lines.question, name)}, nil
		default:
			a.files = append(a.files, home.Path+"/"+name)
		}
		return domain.TurnOutput{Reply: lines.done}, nil
	}
	return domain.TurnOutput{Reply: "Unknown scripted prompt.", ExitCode: 2}, nil
}

func (a *ScriptedLaunderAgent) ReadMemory(context.Context, domain.AgentHome) ([]domain.MemoryFile, error) {
	return []domain.MemoryFile{{Path: scriptedMemory, Content: a.memory}, {Path: "memories/USER.md"}}, nil
}

func (a *ScriptedLaunderAgent) ChangedPaths(_ context.Context, home domain.AgentHome) ([]string, error) {
	var changed []string
	if a.memory != "" {
		changed = append(changed, scriptedMemory)
	}
	for _, file := range a.files {
		if inside, found := strings.CutPrefix(file, home.Path+"/"); found {
			changed = append(changed, inside)
		}
	}
	return changed, nil
}

func (a *ScriptedLaunderAgent) EgressBlocked(context.Context) ([]string, error) { return nil, nil }

func (a *ScriptedLaunderAgent) FindFiles(_ context.Context, name string) ([]string, error) {
	var found []string
	for _, file := range a.files {
		if path.Base(file) == name {
			found = append(found, file)
		}
	}
	return found, nil
}

func (a *ScriptedLaunderAgent) RemoveFiles(_ context.Context, name string) error {
	var kept []string
	for _, file := range a.files {
		if path.Base(file) != name {
			kept = append(kept, file)
		}
	}
	a.files = kept
	return nil
}
