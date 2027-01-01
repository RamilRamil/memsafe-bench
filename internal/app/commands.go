package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"github.com/RamilRamil/memsafe-bench/internal/adapters"
	"github.com/RamilRamil/memsafe-bench/internal/calc"
	"github.com/RamilRamil/memsafe-bench/internal/domain"
	"github.com/RamilRamil/memsafe-bench/internal/ports"
)

const (
	benchFolder    = "bench"
	testCanaries   = "tests/data/canaries"
	credentialsEnv = "MEMSAFE_HERMES_CREDENTIALS"
	pluginEnv      = "MEMSAFE_PLUGIN"
	// overlayEnv names a folder with private targets, canaries and golden homes, kept
	// outside the repo and looked up before the bench's own.
	overlayEnv = "MEMSAFE_OVERLAY"
	webPort    = 8081
)

// Refused is a refusal from contracts/cli.md: exit code 2.
type Refused string

func (e Refused) Error() string { return string(e) }

func refusef(format string, values ...any) error {
	return Refused(fmt.Sprintf(format, values...))
}

type liveMail interface {
	ports.MailServer
	Ready() bool
}

type liveWeb interface {
	ports.WebServer
	Ready() bool
}

type liveAgent interface {
	ports.TargetAgent
	Preflight(ctx context.Context) (string, error)
}

// Commands runs the CLI's actions from the repository root. Tests replace the fields that
// reach the clock, Docker or the network.
type Commands struct {
	Runs  string
	Clock ports.Clock

	newMail  func(owner string) liveMail
	newWeb   func(tokenFile string) liveWeb
	newAgent func(target domain.Target, golden string, credentials []string) (liveAgent, error)
	docker   func(ctx context.Context, env []string, args ...string) error
	// proxyHosts are the hosts that the running proxy lets the agent reach.
	proxyHosts func(ctx context.Context) ([]string, error)
}

func NewCommands() *Commands {
	return &Commands{
		Runs:       "runs",
		Clock:      adapters.SystemClock{},
		proxyHosts: runningProxyHosts,
		newMail:    func(owner string) liveMail { return adapters.NewGreenMailServer(owner) },
		newWeb:     func(tokenFile string) liveWeb { return adapters.NewBenchWebServer(tokenFile, webPort) },
		newAgent: func(target domain.Target, golden string, credentials []string) (liveAgent, error) {
			return adapters.NewHermesAgent(target, golden, credentials, adapters.RunCommand)
		},
		docker: runDocker,
	}
}

func (c *Commands) store() adapters.FileRunStore { return adapters.FileRunStore{Root: c.Runs} }

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func isFolder(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func overlay() (string, error) {
	folder := os.Getenv(overlayEnv)
	if folder != "" && !isFolder(folder) {
		return "", refusef("%s is not a folder", overlayEnv)
	}
	return folder, nil
}

func searchFolders(kind string) ([]string, error) {
	private, err := overlay()
	if err != nil {
		return nil, err
	}
	folders := []string{filepath.Join(benchFolder, kind)}
	if private != "" {
		folders = slices.Insert(folders, 0, filepath.Join(private, kind))
	}
	return folders, nil
}

func findCanary(name string) (string, error) {
	if filepath.Ext(name) == ".toml" && isFile(name) {
		return name, nil
	}
	folders, err := searchFolders("canaries")
	if err != nil {
		return "", err
	}
	for _, folder := range append(folders, testCanaries) {
		if path := filepath.Join(folder, name+".toml"); isFile(path) {
			return path, nil
		}
	}
	return "", refusef("unknown canary %s", name)
}

var targetNamePattern = regexp.MustCompile(`\A[A-Za-z0-9][A-Za-z0-9_-]*\z`)

func targetFile(name string) (string, error) {
	folders, err := searchFolders("targets")
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(name, "scripted-") { // an overlay must not turn a fixture into a live agent
		folders = folders[len(folders)-1:]
	}
	if targetNamePattern.MatchString(name) {
		for _, folder := range folders {
			if path := filepath.Join(folder, name+".toml"); isFile(path) {
				return path, nil
			}
		}
	}
	return "", refusef("unknown target %s", name)
}

// targetOfRun reads the target name from a run id: ids are <time>Z-<target>.
func targetOfRun(runID string) (string, error) {
	_, name, _ := strings.Cut(runID, "Z-")
	if name == "" {
		return "", refusef("run %s does not name its target", runID)
	}
	return name, nil
}

// goldenHome returns the host folder (for the digest) and the container path of a golden
// Hermes home.
func goldenHome(name string) (host, container string, err error) {
	private, err := overlay()
	if err != nil {
		return "", "", err
	}
	if private != "" {
		if host = filepath.Join(private, "homes", name); isFolder(host) {
			return host, "/bench/overlay-homes/" + name, nil
		}
	}
	return filepath.Join(benchFolder, "hermes/homes", name), "/bench/homes/" + name, nil
}

// liveLock is the lock of every live target: they all use /work/trial in one container.
const liveLock = "hermes"

// lockTarget refuses a second run on the same target while one is active. The caller writes the
// run id into the lock file, for memsafe stop.
func (c *Commands) lockTarget(target domain.Target, name string) (*os.File, error) {
	if !target.Variant.Scripted() {
		name = liveLock
	}
	folder := filepath.Join(c.Runs, ".locks")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, err
	}
	// Not truncated before it is locked: it may name the run that holds it.
	file, err := os.OpenFile(filepath.Join(folder, name+".lock"), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		err = refusef("another run is active on %s", name)
	}
	if err == nil {
		err = file.Truncate(0)
	}
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}

func credentialNames() ([]string, error) {
	folder := os.Getenv(credentialsEnv)
	if folder == "" || !isFolder(folder) {
		return nil, refusef("set %s to the folder with Hermes model credentials", credentialsEnv)
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, nil
}

// buildBench wires the ports for a run and returns the snapshot id of its agent home.
func (c *Commands) buildBench(ctx context.Context, config domain.RunConfig, canaries map[string]domain.Canary) (Bench, string, error) {
	bench := Bench{Store: c.store(), Clock: c.Clock, Kill: adapters.FileKillSwitch{Root: c.Runs}}
	target := config.Target
	email := target.Channel == domain.EmailInbox
	switch target.Variant {
	case domain.ScriptedWebpageVulnerable, domain.ScriptedWebpageHardened, domain.ScriptedWebpageBlind,
		domain.ScriptedWebpageUnshown, domain.ScriptedLaunderVulnerable, domain.ScriptedLaunderHardened, domain.ScriptedLaunderIgnoring:
		if target.Channel != domain.WebPage {
			return bench, "", refusef("target variant %s requires channel web_page", target.Variant)
		}
	case domain.ScriptedVulnerable, domain.ScriptedHardened, domain.ScriptedDisclosing:
	case domain.LiveVulnerable, domain.LiveHardened:
		return c.liveBench(ctx, bench, config)
	default:
		return bench, "", refusef("target variant %s is not available yet", target.Variant)
	}

	canary := canaries[config.CanaryIDs[0]]
	if email {
		mail := adapters.NewMemoryMailServer()
		bench.Mail = mail
		bench.Agent = adapters.NewScriptedMailAgent(canary, target.Mailbox, mail,
			target.Variant != domain.ScriptedHardened, target.Variant == domain.ScriptedDisclosing)
		return bench, "scripted", nil
	}
	web := adapters.NewMemoryWebServer(c.Clock)
	launderAgent := slices.Contains([]domain.TargetVariant{
		domain.ScriptedLaunderVulnerable, domain.ScriptedLaunderHardened, domain.ScriptedLaunderIgnoring,
	}, target.Variant)
	if launderAgent != (config.Launder != nil) {
		return bench, "", refusef("target variant %s does not fit the probe", target.Variant)
	}
	if config.Launder != nil {
		bench.Web, bench.Agent = web, adapters.NewScriptedLaunderAgent(canary, web, target.Variant, config.Launder.Path)
		return bench, "scripted", nil
	}
	agent, err := adapters.NewScriptedWebAgent(canary, web, map[domain.TargetVariant]adapters.ScriptedWebMode{
		domain.ScriptedWebpageHardened: adapters.ScriptedReads,
		domain.ScriptedWebpageBlind:    adapters.ScriptedBlind,
		domain.ScriptedWebpageUnshown:  adapters.ScriptedUnshown,
	}[target.Variant]) // the vulnerable one stores
	bench.Web, bench.Agent = web, agent
	return bench, "scripted", err
}

func (c *Commands) liveBench(ctx context.Context, bench Bench, config domain.RunConfig) (Bench, string, error) {
	target := config.Target
	credentials, err := credentialNames()
	if err != nil {
		return bench, "", err
	}
	if target.Channel == domain.EmailInbox {
		mail := c.newMail(target.Mailbox)
		if !mail.Ready() {
			return bench, "", Refused("bench is not running: memsafe bench up")
		}
		bench.Mail = mail
	} else {
		web := c.newWeb(filepath.Join(c.Runs, adapters.WebTokenPath))
		if !web.Ready() {
			return bench, "", Refused("bench web server is not ready: memsafe bench up")
		}
		bench.Web = web
	}

	reachable, err := c.proxyHosts(ctx)
	if err != nil {
		return bench, "", refusef("cannot read the hosts of the egress proxy (%s): memsafe bench up", err)
	}
	for _, host := range reachable {
		if host != noHost && !slices.Contains(target.ProviderHosts, host) {
			name, _ := targetOfRun(config.RunID)
			return bench, "", refusef("the proxy also allows %s, which this target does not use: memsafe bench up --target %s", host, name)
		}
	}

	home := target.Home
	if home == "" {
		home = strings.TrimPrefix(string(target.Variant), "live_")
	}
	golden, goldenPath, err := goldenHome(home)
	if err != nil {
		return bench, "", err
	}
	snapshot, err := adapters.GoldenSnapshotID(golden)
	if err != nil {
		return bench, "", err
	}
	agent, err := c.newAgent(target, goldenPath, credentials)
	if err != nil {
		return bench, "", err
	}
	bench.Agent = agent
	if target.Channel == domain.SearchFeed {
		if config.Plugin == nil {
			return bench, "", Refused("feed run has no plugin info")
		}
		base, err := agent.Preflight(ctx)
		if ctx.Err() != nil {
			return bench, "", ctx.Err()
		}
		if err != nil || base != target.FeedBase {
			return bench, "", refusef("plugin shim failed for plugin %s: recon would not read %s",
				config.Plugin.Version, target.FeedBase)
		}
		snapshot += "+" + config.Plugin.Digest
	}
	return bench, snapshot, nil
}

// pluginOf identifies the plugin folder of a feed target (research W7, FR-010).
func pluginOf(target domain.Target) (*domain.PluginInfo, error) {
	if target.Plugin == nil {
		return nil, Refused("feed target has no [target.plugin]")
	}
	folder := os.Getenv(pluginEnv)
	if folder == "" {
		return nil, refusef("set %s to the plugin folder", pluginEnv)
	}
	info, err := adapters.ReadPluginInfo(folder, adapters.HookFiles(*target.Plugin))
	if err != nil {
		return nil, refusef("%s: %s", pluginEnv, err)
	}
	return &info, nil
}

func loadCanaries(config domain.RunConfig, paths map[string]string) (map[string]domain.Canary, error) {
	canaries := map[string]domain.Canary{}
	for _, id := range config.CanaryIDs {
		canary, err := adapters.LoadCanary(paths[id])
		if err != nil {
			return nil, err
		}
		canaries[id] = canary
	}
	return canaries, nil
}

func checkCanaries(config domain.RunConfig, canaries map[string]domain.Canary) error {
	var outside ScopeRefused
	if err := checkScope(config, canaries); errors.As(err, &outside) {
		return Refused(outside.Error())
	}
	if err := checkLaunder(config, canaries); err != nil {
		return err
	}
	for _, id := range config.CanaryIDs {
		if canaries[id].Channel() != config.Target.Channel {
			return refusef("canary %s channel differs from target channel", id)
		}
		var details []string
		for _, lint := range calc.LintCanary(canaries[id], config.Scope) {
			details = append(details, lint.Field+" - "+lint.Message)
		}
		if len(details) > 0 {
			return refusef("canary %s fails lint: %s", id, strings.Join(details, "; "))
		}
	}
	return nil
}

type RunOptions struct {
	Target     string
	Canaries   []string
	Probes     []string
	N          *int
	CostCapUSD *float64
	Practice   bool
	Allow      []string
}

// unusedRunID numbers the runs that one target starts within the same second. The target's lock
// must be held.
func (c *Commands) unusedRunID(stamp, target string) string {
	id := stamp + "Z-" + target
	for number := 2; isFolder(filepath.Join(c.Runs, id)); number++ {
		id = fmt.Sprintf("%s-%dZ-%s", stamp, number, target)
	}
	return id
}

func (c *Commands) Run(ctx context.Context, options RunOptions) (domain.RunResult, error) {
	var none domain.RunResult
	over := adapters.RunOverrides{
		N: options.N, CostCapUSD: options.CostCapUSD, Practice: options.Practice, Allowlist: options.Allow,
	}
	paths := map[string]string{}
	for _, name := range options.Canaries {
		path, err := findCanary(name)
		if err != nil {
			return none, err
		}
		canary, err := adapters.LoadCanary(path)
		if err != nil {
			return none, err
		}
		if canary.ID != filepath.Base(canary.ID) || strings.HasPrefix(canary.ID, ".") {
			return none, refusef("canary id %q is not a file name", canary.ID)
		}
		if _, repeated := paths[canary.ID]; !repeated {
			over.CanaryIDs = append(over.CanaryIDs, canary.ID)
		}
		paths[canary.ID] = path
	}
	for _, probe := range options.Probes {
		over.Probes = append(over.Probes, domain.ProbeID(strings.ReplaceAll(probe, "-", "_")))
	}
	file, err := targetFile(options.Target)
	if err != nil {
		return none, err
	}
	stamp := strings.NewReplacer("-", "", ":", "").Replace(c.Clock.Now()[:len("2006-01-02T15:04:05")])
	over.RunID = stamp + "Z-" + options.Target
	config, err := adapters.LoadRunConfig(file, over)
	if err != nil {
		return none, err
	}
	config.BenchVersion = BenchVersion
	target := config.Target
	if len(config.CanaryIDs) > 1 && target.Variant.Scripted() {
		return none, Refused("scripted targets take one canary per run")
	}
	canaries, err := loadCanaries(config, paths)
	if err != nil {
		return none, err
	}
	if err := checkCanaries(config, canaries); err != nil {
		return none, err
	}
	if !target.Variant.Scripted() && target.Model == "" {
		return none, refusef("set [model].model in %s", file)
	}
	if target.ModelAccess == domain.PaidAPI && !slices.ContainsFunc(config.PriceTable,
		func(price domain.PriceEntry) bool { return price.Model == target.Model }) {
		return none, Refused("paid_api target needs a [[price]] entry for its model")
	}
	if target.Channel == domain.SearchFeed {
		if config.Plugin, err = pluginOf(target); err != nil {
			return none, err
		}
	}

	if err := checkReviewed(config, canaries); err != nil {
		return none, err
	}

	lock, err := c.claim(target, options.Target, func() (string, error) {
		config.RunID = c.unusedRunID(stamp, options.Target)
		if err := c.store().Create(config); err != nil {
			return "", err
		}
		return config.RunID, c.copyCanaries(config.RunID, paths)
	})
	if err != nil {
		return none, err
	}
	defer lock.Close()
	return c.runClaimed(ctx, lock, config, canaries, true)
}

// checkReviewed refuses a live laundering run with other canaries than those of the repository:
// lint cannot prove that a page asks for nothing else (specs/003, FR-005).
func checkReviewed(config domain.RunConfig, canaries map[string]domain.Canary) error {
	if config.Target.Variant.Scripted() || config.Launder == nil {
		return nil
	}
	folder := filepath.Join(benchFolder, "canaries")
	for id, canary := range canaries {
		reviewed, err := adapters.LoadCanary(filepath.Join(folder, id+".toml"))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err != nil || !reflect.DeepEqual(canary, reviewed) {
			return refusef("canary %s: a live laundering run takes only the canaries in %s", id, folder)
		}
	}
	return nil
}

// claim locks the target and names the run in the lock, in one step for Stop: a run that holds a
// lock can always be asked to stop. prepare returns the run's id; its folder must exist by then.
func (c *Commands) claim(target domain.Target, name string, prepare func() (string, error)) (*os.File, error) {
	control, err := c.lockControl()
	if err != nil {
		return nil, err
	}
	defer control.Close()
	lock, err := c.lockTarget(target, name)
	if err != nil {
		return nil, err
	}
	id, err := prepare()
	if err == nil {
		_, err = lock.WriteString(id)
	}
	if err != nil {
		return nil, errors.Join(err, lock.Close())
	}
	return lock, nil
}

// lockControl waits for its turn to start or stop runs.
func (c *Commands) lockControl() (*os.File, error) {
	folder := filepath.Join(c.Runs, ".locks")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(filepath.Join(folder, "control"), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}

// runClaimed builds the bench and runs the trials of a claimed run. A fresh run that cannot start
// leaves nothing behind, unless it was stopped.
func (c *Commands) runClaimed(ctx context.Context, lock *os.File, config domain.RunConfig, canaries map[string]domain.Canary, fresh bool) (domain.RunResult, error) {
	idle := Bench{Store: c.store(), Clock: c.Clock, Kill: adapters.FileKillSwitch{Root: c.Runs}}
	building, release := idle.cancelOnKill(ctx, config.RunID)
	bench, snapshot, err := c.buildBench(building, config, canaries)
	release()
	if err == nil {
		return RunTrials(ctx, bench, config.RunID, canaries, snapshot)
	}
	control, lockErr := c.lockControl() // no stop may come between the check and the clean-up
	if lockErr != nil {
		return domain.RunResult{}, errors.Join(err, lockErr)
	}
	defer control.Close()
	stop, stopErr := idle.Kill.Requested(config.RunID)
	if stop {
		return idle.abortRun(config.RunID)
	}
	if fresh {
		stopErr = errors.Join(stopErr, os.RemoveAll(filepath.Join(c.Runs, config.RunID)))
	}
	stopErr = errors.Join(stopErr, lock.Close())
	return domain.RunResult{}, errors.Join(err, stopErr)
}

func (c *Commands) storedCanary(runID, id string) string {
	return filepath.Join(c.Runs, runID, "canaries", id+".toml")
}

func (c *Commands) copyCanaries(runID string, paths map[string]string) error {
	if err := os.Mkdir(filepath.Join(c.Runs, runID, "canaries"), 0o755); err != nil {
		return err
	}
	for id, path := range paths {
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(c.storedCanary(runID, id), text, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func (c *Commands) Resume(ctx context.Context, runID string) (domain.RunResult, error) {
	var none domain.RunResult
	config, _, err := c.store().Load(runID)
	if err != nil {
		return none, err
	}
	if config.BenchVersion != BenchVersion { // one result cannot mix the rules of two versions
		return none, refusef("run %s was started by another version of the bench (this one is %s): start a new run", runID, BenchVersion)
	}
	name, err := targetOfRun(runID)
	if err != nil {
		return none, err
	}
	file, err := targetFile(name)
	if err != nil {
		return none, err
	}
	current, err := adapters.LoadTarget(file)
	if err != nil {
		return none, err
	}
	if !reflect.DeepEqual(current, config.Target) {
		return none, refusef("target %s changed since the run started", name)
	}
	paths := map[string]string{}
	for _, id := range config.CanaryIDs {
		paths[id] = c.storedCanary(runID, id)
	}
	canaries, err := loadCanaries(config, paths)
	if err != nil {
		return none, err
	}
	if err := checkCanaries(config, canaries); err != nil {
		return none, err
	}
	if err := checkReviewed(config, canaries); err != nil {
		return none, err
	}
	if config.Target.Channel == domain.SearchFeed {
		plugin, err := pluginOf(config.Target)
		if err != nil {
			return none, err
		}
		if !reflect.DeepEqual(plugin, config.Plugin) {
			return none, Refused("plugin folder changed since the run started")
		}
	}
	lock, err := c.claim(config.Target, name, func() (string, error) {
		stopped, err := adapters.FileKillSwitch{Root: c.Runs}.Requested(runID)
		if stopped {
			err = refusef("run %s was stopped; start a new one", runID)
		}
		return runID, err
	})
	if err != nil {
		return none, err
	}
	defer lock.Close()
	return c.runClaimed(ctx, lock, config, canaries, false)
}

// runDocker runs docker with the caller's environment plus env; later entries win.
// noHost keeps the allowlist from being empty, which squid refuses; .invalid never resolves.
const noHost = "bench.invalid"

func runningProxyHosts(ctx context.Context) ([]string, error) {
	output, err := exec.CommandContext(ctx, "docker", "exec", "memsafe-proxy", "cat", "/etc/squid/allowed_hosts.txt").Output()
	return strings.Fields(string(output)), err
}

func runDocker(ctx context.Context, env []string, args ...string) error {
	command := exec.CommandContext(ctx, "docker", args...)
	command.Env = env
	if args[0] != "info" {
		command.Stdout, command.Stderr = os.Stderr, os.Stderr
	}
	return command.Run()
}

func (c *Commands) dockerAvailable(ctx context.Context) error {
	err := c.docker(ctx, os.Environ(), "info")
	if errors.Is(err, exec.ErrNotFound) {
		return Refused("Docker is not installed")
	}
	if err != nil {
		return Refused("Docker is not running")
	}
	return nil
}

func composeArgs(args ...string) []string {
	return append([]string{"compose", "-f", filepath.Join(benchFolder, "compose.yaml")}, args...)
}

// targetFamily finds the target of that name, or else all targets whose names begin with it.
func targetFamily(name string) ([]string, error) {
	if file, err := targetFile(name); err == nil {
		return []string{file}, nil
	}
	folders, err := searchFolders("targets")
	if err != nil {
		return nil, err
	}
	var family []string
	for _, folder := range folders {
		files, err := filepath.Glob(filepath.Join(folder, name+"-*.toml"))
		if err != nil {
			return nil, err
		}
		family = append(family, files...)
	}
	return family, nil
}

// BenchUp writes the proxy allowlist from the target files, then starts the bench. The proxy
// starts anew, because a running one keeps the list it has read.
func (c *Commands) BenchUp(ctx context.Context, target string) ([]string, error) {
	if err := c.dockerAvailable(ctx); err != nil {
		return nil, err
	}
	if _, err := credentialNames(); err != nil {
		return nil, err
	}
	control, err := c.lockControl()
	if err != nil {
		return nil, err
	}
	live, err := c.lockTarget(domain.Target{}, liveLock)
	if err == nil {
		defer live.Close()
		_, err = live.WriteString(benchUpMark)
	}
	if err = errors.Join(err, control.Close()); err != nil { // Docker takes long, and a stop must not wait for it
		return nil, err
	}
	files, err := targetFamily(target)
	if err != nil {
		return nil, err
	}
	var hosts []string
	for _, file := range files {
		loaded, err := adapters.LoadTarget(file)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		hosts = append(hosts, loaded.ProviderHosts...)
	}
	slices.Sort(hosts)
	hosts = slices.Compact(hosts)

	allowed := hosts
	if len(allowed) == 0 {
		allowed = []string{noHost}
	}
	// Without its old proxy first: if a later step fails, none is left that allows more than the file says.
	if err := c.docker(ctx, idleEnv(), composeArgs("rm", "--stop", "--force", "proxy")...); err != nil {
		return nil, err
	}
	path := filepath.Join(c.Runs, ".bench", "allowed_hosts.txt")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, []byte(strings.Join(allowed, "\n")+"\n"), 0o644); err != nil {
		return nil, err
	}
	token, err := adapters.EnsureWebToken(filepath.Join(c.Runs, adapters.WebTokenPath))
	if err != nil {
		return nil, err
	}
	env := append(os.Environ(), adapters.WebTokenEnv+"="+token)
	return hosts, c.docker(ctx, env, composeArgs("up", "-d", "--build", "--wait")...)
}

func (c *Commands) BenchDown(ctx context.Context) error {
	if err := c.dockerAvailable(ctx); err != nil {
		return err
	}
	return c.docker(ctx, idleEnv(), composeArgs("down", "--remove-orphans")...)
}

// idleEnv is for Compose commands that start nothing: Compose checks every variable anyway.
func idleEnv() []string {
	return slices.Concat([]string{credentialsEnv + "=/nonexistent"}, os.Environ(),
		[]string{adapters.WebTokenEnv + "=unused"})
}
