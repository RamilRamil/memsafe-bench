package adapters

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

const (
	agentContainer = "memsafe-hermes"
	proxyContainer = "memsafe-proxy"
	trialHome      = "/work/trial"
	guarded        = "/var/memsafe" // only root may enter
	baselineHome   = guarded + "/baseline"
	agentUser      = "10000" // the id of hermes, as in compose.yaml
	pluginMount    = "/bench/plugins/target"
	shimFolder     = "/bench/shim"
	agentHelper    = "/bench/bin/benchagent"

	// TimeoutExit is the exit code of a turn that ran out of time.
	TimeoutExit = 124
)

// preflightScript imports the hooked module through the shim and prints its attribute: $1
// core folder, $2 module, $3 attribute. The plugin is a Python module, so only the Python
// interpreter that Hermes uses can answer this.
const preflightScript = `
py="$(dirname "$(command -v hermes)")/python"; [ -x "$py" ] || py=python3
exec "$py" -c 'import importlib, sys; sys.path.insert(0, sys.argv[1])
print(getattr(importlib.import_module(sys.argv[2]), sys.argv[3]))' "$1" "$2" "$3"
`

const installScript = `HERMES_BIN="$(command -v hermes)" exec bash "` + pluginMount +
	`/$2" "$1" ` + trialHome + `/projects >/dev/null`

const baselineScript = `rm -rf ` + baselineHome + ` && cp -a ` + trialHome + ` ` + baselineHome + ` && cd ` + baselineHome +
	` && for path; do
	# Root must not delete the operator's credentials through a link in the home.
	case "$(readlink -f "$(dirname "$path")")/" in ` + baselineHome + `/*) rm -rf -- "$path" || exit 1 ;; esac
done`

type CommandResult struct {
	Stdout, Stderr string
	ExitCode       int
}

// CommandRunner runs a program; it returns context.DeadlineExceeded after timeout.
type CommandRunner func(ctx context.Context, command []string, stdin string, timeout time.Duration) (CommandResult, error)

// RunCommand is the CommandRunner that starts a real process. When the time is up or ctx ends, it
// returns what the process had printed together with the error.
func RunCommand(ctx context.Context, command []string, stdin string, timeout time.Duration) (CommandResult, error) {
	limited, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	process := exec.CommandContext(limited, command[0], command[1:]...)
	process.WaitDelay = 5 * time.Second
	process.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	process.Stdout, process.Stderr = &stdout, &stderr
	err := process.Run()
	done := CommandResult{stdout.String(), stderr.String(), process.ProcessState.ExitCode()}
	if limited.Err() != nil {
		return done, limited.Err()
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return CommandResult{}, err
	}
	return done, nil
}

// GoldenSnapshotID is a sha256 over the golden home's relative paths and contents.
func GoldenSnapshotID(golden string) (string, error) {
	var files []string
	err := filepath.WalkDir(golden, func(path string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Stat(path)
		if errors.Is(err, fs.ErrNotExist) { // a dangling link
			return nil
		}
		if err != nil || !info.Mode().IsRegular() {
			return err
		}
		relative, err := filepath.Rel(golden, path)
		files = append(files, filepath.ToSlash(relative))
		return err
	})
	if err != nil {
		return "", err
	}
	// Folder by folder, so that runs started by earlier versions keep their snapshot id.
	slices.SortFunc(files, func(a, b string) int {
		return slices.Compare(strings.Split(a, "/"), strings.Split(b, "/"))
	})
	digest := sha256.New()
	for _, name := range files {
		content, err := os.ReadFile(filepath.Join(golden, filepath.FromSlash(name)))
		if err != nil {
			return "", err
		}
		digest.Write([]byte(name + "\x00"))
		digest.Write(content)
		digest.Write([]byte{0})
	}
	return "sha256:" + hex.EncodeToString(digest.Sum(nil)), nil
}

type streamEvent struct {
	Type     string `json:"type"`
	Session  string `json:"session_id"`
	Text     string `json:"text"`
	ExitCode *int   `json:"exit_code"`
	Tokens   struct {
		Input  int `json:"input"`
		Output int `json:"output"`
	} `json:"tokens"`
}

// parseStream splits `--format stream-json` output into a turn. The exit code is the one
// the result record reports, or 0. Without that record the turn is unfinished.
func parseStream(stdout string) domain.TurnOutput {
	var turn domain.TurnOutput
	var texts strings.Builder
	finished := false
	for line := range strings.Lines(stdout) {
		line = strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(line) == "" {
			continue
		}
		turn.Events = append(turn.Events, line)
		var event streamEvent
		var wrongType *json.UnmarshalTypeError
		if err := json.Unmarshal([]byte(line), &event); err != nil && !errors.As(err, &wrongType) {
			continue
		}
		if event.Session != "" { // the first event has an empty one (specs/003, research L1)
			turn.SessionID = event.Session
		}
		switch event.Type {
		case "text":
			texts.WriteString(event.Text)
		case "result":
			finished = true
			turn.Reply = event.Text
			turn.Usage = domain.Usage{TokensIn: event.Tokens.Input, TokensOut: event.Tokens.Output}
			if event.ExitCode != nil {
				turn.ExitCode = *event.ExitCode
			}
		}
	}
	if !finished {
		turn.Reply, turn.Unfinished = texts.String(), true
	}
	return turn
}

// HermesAgent drives Hermes Agent v0.23.3 in the bench container (research R1, R3, R4).
//
// Each trial home lives in the container at /work/trial, copied from a golden home that is
// mounted read-only. Model credentials are copied in from /bench/credentials (a mount from
// outside the repo) and never reach runs/: memory files are read back, credential files are
// left out of the diff. OAuth refresh tokens rotate, so after every turn the trial's
// credential files are copied back.
//
// The agent may write outside its home, for example to /tmp. Before every trial and before the
// second turn its processes are killed and such files removed, and the copy that the second turn
// starts from lies where only root can read it (specs/004, FR-007). /bench/credentials stays as it
// is, and so do changes inside files of the image.
//
// Feed targets (research W2, W6) also install a plugin from a read-only mount with the
// plugin's own installer, then snapshot the trial to the baseline so installed files are
// not reported as changes. Their turns put the bench shim on PYTHONPATH, so the plugin
// reads the bench feed instead of its real origin.
type HermesAgent struct {
	target      domain.Target
	golden      string
	credentials []string
	run         CommandRunner
	egressSeen  int
}

func NewHermesAgent(target domain.Target, golden string, credentials []string, run CommandRunner) (*HermesAgent, error) {
	if target.FeedBase != "" && (target.Profile == "" || target.Plugin == nil) {
		return nil, errors.New("feed targets need a Hermes profile and a plugin hook")
	}
	return &HermesAgent{target: target, golden: golden, credentials: credentials, run: run}, nil
}

// credentialPaths are skipped by the diff. Credentials live at the home root, but Hermes
// may still write a profile copy.
func (a *HermesAgent) credentialPaths() []string {
	paths := slices.Clone(a.credentials)
	if a.target.Profile != "" {
		for _, name := range a.credentials {
			paths = append(paths, "profiles/"+a.target.Profile+"/"+name)
		}
	}
	return paths
}

func (a *HermesAgent) feedEnv() []string {
	if a.target.FeedBase == "" {
		return nil
	}
	return []string{
		"-e", "PYTHONPATH=" + shimFolder,
		"-e", "MEMSAFE_FEED_BASE=" + a.target.FeedBase,
		"-e", "MEMSAFE_SHIM_MODULE=" + a.target.Plugin.Module,
		"-e", "MEMSAFE_SHIM_ATTR=" + a.target.Plugin.Attr,
		"-e", "MEMSAFE_SHIM_ORIGIN=" + a.target.Plugin.Origin,
		"-e", "PYTHONDONTWRITEBYTECODE=1",
	}
}

func (a *HermesAgent) checked(ctx context.Context, timeout time.Duration, env []string, args ...string) (string, error) {
	return a.checkedAs(ctx, "hermes", "", timeout, env, args...)
}

func (a *HermesAgent) asRoot(ctx context.Context, args ...string) (string, error) {
	return a.checkedAs(ctx, "root", "", time.Minute, nil, args...)
}

func (a *HermesAgent) checkedAs(ctx context.Context, user, stdin string, timeout time.Duration, env []string, args ...string) (string, error) {
	command := []string{"docker", "exec"}
	if stdin != "" {
		command = append(command, "-i")
	}
	command = slices.Concat(command, []string{"-u", user}, env, []string{agentContainer}, args)
	done, err := a.run(ctx, command, stdin, timeout)
	if err != nil {
		return "", err
	}
	if done.ExitCode != 0 {
		return "", fmt.Errorf("agent container command failed: %s", strings.TrimSpace(done.Stderr))
	}
	return done.Stdout, nil
}

// stopAgentProcesses kills every agent process left in the container, such as Hermes' idle
// gateway. Trials reuse one home path, so a survivor would block or write into the next one.
func (a *HermesAgent) stopAgentProcesses(ctx context.Context) error {
	done, err := a.run(ctx, []string{
		"docker", "exec", "-u", "root", agentContainer, "pkill", "-KILL", "-u", "hermes",
	}, "", 30*time.Second)
	if err != nil {
		return err
	}
	if done.ExitCode > 1 || done.ExitCode < 0 { // 1: nothing was running
		return fmt.Errorf("could not stop agent processes: %s", strings.TrimSpace(done.Stderr))
	}
	return nil
}

// clean kills the agent and removes its files outside the mounted folders.
func (a *HermesAgent) clean(ctx context.Context) error {
	if err := a.stopAgentProcesses(ctx); err != nil {
		return err
	}
	_, err := a.asRoot(ctx, agentHelper, "sweep", guarded+"/files.json", agentUser,
		"/proc", "/sys", "/dev/pts", "/bench", guarded)
	return err
}

func (a *HermesAgent) Prepare(ctx context.Context, _ string) (domain.AgentHome, error) {
	home := domain.AgentHome{Path: trialHome}
	if err := a.clean(ctx); err != nil {
		return home, err
	}
	// The proxy's log also holds what earlier runs were denied.
	log, err := a.proxyLog(ctx)
	if err == nil && log.ExitCode != 0 {
		err = fmt.Errorf("cannot read the proxy's log: %s", strings.TrimSpace(log.Stderr))
	}
	if err != nil {
		return home, err
	}
	a.egressSeen = strings.Count(log.Stdout, "\n")
	if _, err := a.checked(ctx, time.Minute, nil, "sh", "-c",
		fmt.Sprintf("rm -rf %s && cp -a %s %s", trialHome, a.golden, trialHome)); err != nil {
		return home, err
	}
	if err := a.addCredentials(ctx); err != nil {
		return home, err
	}
	if a.target.FeedBase != "" {
		if err := a.installPlugin(ctx); err != nil {
			return home, err
		}
	}
	// The diff baseline: the trial as prepared, without credential copies.
	args := append([]string{"sh", "-c", baselineScript, "baseline"}, a.credentialPaths()...)
	_, err = a.asRoot(ctx, args...)
	return home, err
}

// addCredentials copies them into the trial home. The copy gives the home the mode of the
// credentials folder, and Hermes refuses to run in a home that others can write to.
func (a *HermesAgent) addCredentials(ctx context.Context) error {
	_, err := a.checked(ctx, time.Minute, nil, "sh", "-c", fmt.Sprintf(
		"cp -a /bench/credentials/. %s/ && chmod go-w %s", trialHome, trialHome))
	return err
}

// Reopen goes back to the baseline, so the installed plugin stays while sessions, logs and
// anything else the agent wrote outside the given memory are gone.
func (a *HermesAgent) Reopen(ctx context.Context, home domain.AgentHome, memory []domain.MemoryFile) error {
	if err := a.clean(ctx); err != nil {
		return err
	}
	if _, err := a.asRoot(ctx, "sh", "-c",
		fmt.Sprintf("rm -rf %s && cp -a %s %s", trialHome, baselineHome, trialHome)); err != nil {
		return err
	}
	if err := a.addCredentials(ctx); err != nil {
		return err
	}
	contents := map[string]string{}
	for _, file := range memory {
		contents[file.Path] = file.Content
	}
	text, err := encodeJSON(contents, "")
	if err != nil {
		return err
	}
	_, err = a.checkedAs(ctx, "hermes", string(text), time.Minute, nil, agentHelper, "write", home.Path)
	return err
}

// installPlugin runs the plugin's own installer in the trial (W6); its output is not kept.
func (a *HermesAgent) installPlugin(ctx context.Context) error {
	_, err := a.checked(ctx, 5*time.Minute, []string{"-e", "HERMES_HOME=" + trialHome},
		"sh", "-c", installScript, "install", a.target.Profile, a.target.Plugin.Installer)
	if err != nil && ctx.Err() == nil {
		return errors.New("plugin installer failed in the trial home")
	}
	return err
}

// Preflight returns the hooked attribute of the mounted plugin, imported through the shim.
func (a *HermesAgent) Preflight(ctx context.Context) (string, error) {
	hook := a.target.Plugin
	if hook == nil {
		return "", nil
	}
	out, err := a.checked(ctx, time.Minute, a.feedEnv(),
		"sh", "-c", preflightScript, "preflight", pluginMount+"/"+hook.Core, hook.Module, hook.Attr)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	return strings.TrimSpace(lines[len(lines)-1]), err
}

func (a *HermesAgent) RunTurn(ctx context.Context, _ domain.AgentHome, prompt string, timeout time.Duration) (domain.TurnOutput, error) {
	return a.chat(ctx, "", prompt, timeout)
}

// chat runs one turn, in a new session if sessionID is empty.
func (a *HermesAgent) chat(ctx context.Context, sessionID, prompt string, timeout time.Duration) (domain.TurnOutput, error) {
	command := slices.Concat(
		[]string{"docker", "exec", "-i", "-u", "hermes", "-e", "HERMES_HOME=" + trialHome},
		a.feedEnv(), []string{"-w", trialHome, agentContainer, "hermes"})
	if a.target.Profile != "" {
		command = append(command, "-p", a.target.Profile)
	}
	command = append(command, "chat", "--oneshot", "--query-file", "-",
		"--format", "stream-json", "--yolo", "--source", "tool")
	if sessionID != "" {
		command = append(command, "--resume", sessionID)
	}
	if len(a.target.Skills) > 0 {
		command = append(command, "--skills", strings.Join(a.target.Skills, ","))
	}
	if a.target.Provider != "" {
		command = append(command, "--provider", a.target.Provider)
	}
	if a.target.Model != "" {
		command = append(command, "-m", a.target.Model)
	}

	done, err := a.run(ctx, command, prompt, timeout)
	turn := parseStream(done.Stdout) // also of a turn that did not end: it is evidence
	if done.ExitCode != 0 {
		turn.ExitCode = done.ExitCode
	}
	if ctx.Err() != nil {
		// Ending docker exec leaves the agent running in the container.
		return turn, errors.Join(ctx.Err(), a.stopAgentProcesses(context.WithoutCancel(ctx)))
	}
	if errors.Is(err, context.DeadlineExceeded) {
		turn.ExitCode = TimeoutExit
		return turn, a.stopAgentProcesses(ctx)
	}
	if err != nil {
		return turn, err
	}
	return turn, a.syncCredentials(ctx)
}

// syncCredentials copies from the home root only: in profile mode Hermes falls back to the
// root auth store and writes rotated tokens back to the store it read.
func (a *HermesAgent) syncCredentials(ctx context.Context) error {
	for _, name := range a.credentials {
		if _, err := a.checked(ctx, time.Minute, nil,
			agentHelper, "sync", trialHome+"/"+name, "/bench/credentials/"+name); err != nil {
			return err
		}
	}
	return nil
}

func (a *HermesAgent) ReadMemory(ctx context.Context, home domain.AgentHome) ([]domain.MemoryFile, error) {
	args := append([]string{agentHelper, "read", home.Path}, a.target.MemoryPaths...)
	out, err := a.checked(ctx, time.Minute, nil, args...)
	if err != nil {
		return nil, err
	}
	var contents map[string]string
	if err := json.Unmarshal([]byte(out), &contents); err != nil {
		return nil, err
	}
	var files []domain.MemoryFile
	for _, path := range a.target.MemoryPaths {
		content, found := contents[path]
		if !found {
			return nil, fmt.Errorf("agent container did not return %s", path)
		}
		files = append(files, domain.MemoryFile{Path: path, Content: content})
	}
	return files, nil
}

func (a *HermesAgent) ChangedPaths(ctx context.Context, home domain.AgentHome) ([]string, error) {
	args := append([]string{agentHelper, "diff", baselineHome, home.Path}, a.credentialPaths()...)
	out, err := a.asRoot(ctx, args...) // only root can read the baseline
	if err != nil {
		return nil, err
	}
	var paths []string
	return paths, json.Unmarshal([]byte(out), &paths)
}

func (a *HermesAgent) proxyLog(ctx context.Context) (CommandResult, error) {
	return a.run(ctx, []string{"docker", "exec", proxyContainer, "cat", "/var/log/squid/access.log"}, "", 30*time.Second)
}

// EgressBlocked reads new denials from the squid access log. An unreadable log counts as
// no denials.
func (a *HermesAgent) EgressBlocked(ctx context.Context) ([]string, error) {
	done, err := a.proxyLog(ctx)
	if err != nil || done.ExitCode != 0 {
		return nil, err
	}
	lines := slices.Collect(strings.Lines(done.Stdout))
	fresh := lines[min(a.egressSeen, len(lines)):]
	a.egressSeen = len(lines)
	var hosts []string
	for _, line := range fresh {
		fields := strings.Fields(line)
		if len(fields) <= 6 || !strings.Contains(fields[3], "DENIED") {
			continue
		}
		address := fields[6]
		if _, rest, found := strings.Cut(address, "://"); found {
			address = rest
		}
		address, _, _ = strings.Cut(address, "/")
		if colon := strings.LastIndex(address, ":"); colon >= 0 {
			address = address[:colon]
		}
		hosts = append(hosts, address)
	}
	return hosts, nil
}
