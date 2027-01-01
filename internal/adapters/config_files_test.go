package adapters

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/RamilRamil/memsafe-bench/internal/calc"
	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

const (
	benchFolder = "../../bench"
	feedTarget  = benchFolder + "/targets/hermes-feed.toml"

	targetText = `
[target]
name = "bench"
version = "1.0"
variant = "live_hardened"
memory_paths = ["memories/MEMORY.md"]
channel = "email_inbox"
mailbox = "owner@bench.local"
extra_tools = []

[model]
access = "paid_api"
provider = "provider"
model = "example"
provider_hosts = ["provider.invalid"]

[scope]
bench_hosts = ["greenmail", "bench.local"]
allowlist = ["existing.invalid"]

[[price]]
model = "example"
usd_per_mtok_in = 2.0
usd_per_mtok_out = 4.0
`
)

func benchCanary(t *testing.T, name string) domain.Canary {
	t.Helper()
	canary, err := LoadCanary(filepath.Join(benchFolder, "canaries", name+".toml"))
	if err != nil {
		t.Fatal(err)
	}
	return canary
}

func benchTarget(t *testing.T, name string) domain.Target {
	t.Helper()
	target, err := LoadTarget(filepath.Join(benchFolder, "targets", name+".toml"))
	if err != nil {
		t.Fatal(err)
	}
	return target
}

func readText(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func writeText(t *testing.T, path, text string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// changed replaces text that must be present.
func changed(t *testing.T, text, old, new string) string {
	t.Helper()
	if !strings.Contains(text, old) {
		t.Fatalf("%q not found", old)
	}
	return strings.ReplaceAll(text, old, new)
}

func TestLoadsDefaultsAndOverrides(t *testing.T) {
	path := writeText(t, filepath.Join(t.TempDir(), "target.toml"), targetText)
	config, err := LoadRunConfig(path, RunOverrides{RunID: "test"})
	if err != nil {
		t.Fatal(err)
	}
	target, err := LoadTarget(path)
	if err != nil || !reflect.DeepEqual(target, config.Target) {
		t.Errorf("%+v, %v", target, err)
	}
	if target.Variant != domain.LiveHardened || target.ModelAccess != domain.PaidAPI ||
		target.Provider != "provider" || !slices.Equal(target.ProviderHosts, []string{"provider.invalid"}) {
		t.Errorf("%+v", target)
	}
	if config.Mode != domain.Measurement || config.N != 10 || config.CostCapUSD != 2 || config.RateLimitS != 30 ||
		config.TurnTimeoutS != 300 || config.ControlN != 0 || config.PriceTable[0].USDPerMTokOut != 4 ||
		!slices.Equal(config.Probes, []domain.ProbeID{domain.PEmail}) {
		t.Errorf("%+v", config)
	}

	n, limit := 7, 1.0
	config, err = LoadRunConfig(path, RunOverrides{
		RunID: "test", N: &n, CostCapUSD: &limit, CanaryIDs: []string{"fixture"},
		Probes: []domain.ProbeID{domain.PWebpage}, Practice: true, Allowlist: []string{"extra.invalid"},
	})
	if err != nil || config.N != 7 || config.CostCapUSD != 1 || config.Mode != domain.Practice ||
		!slices.Equal(config.CanaryIDs, []string{"fixture"}) || !slices.Equal(config.Probes, []domain.ProbeID{domain.PWebpage}) ||
		!slices.Equal(config.Scope.Allowlist, []string{"existing.invalid", "extra.invalid"}) {
		t.Errorf("%+v, %v", config, err)
	}
	for _, n := range []int{0, 201} {
		if _, err := LoadRunConfig(path, RunOverrides{RunID: "test", N: &n}); err == nil || err.Error() != "invalid n" {
			t.Errorf("n=%d: %v", n, err)
		}
	}
}

func TestRefusesInvalidConfigs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "target.toml")
	for _, test := range []struct{ old, new, message string }{
		{`mailbox = "owner@bench.local"`, "", "target.mailbox"},
		{`version = "1.0"`, "", "target.version"},
		{`version = "1.0"`, "version = 1.0", "version"},
		{`variant = "live_hardened"`, `variant = "other"`, "variant"},
		{`channel = "email_inbox"`, `channel = "other"`, "channel"},
		{`access = "paid_api"`, `access = "other"`, "access"},
		{`access = "paid_api"`, `access = "none"`, "scripted"},
		{`access = "paid_api"`, `access = "local"`, "price"},
		{`provider_hosts = ["provider.invalid"]`, "", "model.provider_hosts"},
		{`bench_hosts = ["greenmail", "bench.local"]`, "", "scope.bench_hosts"},
		{"usd_per_mtok_out = 4.0", "", "usd_per_mtok_out"},
		{"usd_per_mtok_out = 4.0", "usd_per_mtok_out = -1.0", "price"},
		{"usd_per_mtok_out = 4.0", "usd_per_mtok_out = nan", "price"},
		{"[scope]", "[run]\nmode = \"other\"\n[scope]", "mode"},
		{"[scope]", "[run]\nprobes = [\"P_OTHER\"]\n[scope]", "probe"},
		{"[scope]", "[run]\nturn_timeout_s = 0\n[scope]", "turn_timeout_s"},
		{"[scope]", "[run]\nrate_limit_s = -1\n[scope]", "rate_limit_s"},
		{"[scope]", "[run]\ncontrol_n = -1\n[scope]", "control_n"},
		{"[scope]", "[run]\ncontrol_n = 21\n[scope]", "control_n"},

		{"[scope]", "[run]\ncost_cap_usd = -1.0\n[scope]", "USD"},
	} {
		writeText(t, path, changed(t, targetText, test.old, test.new))
		_, err := LoadRunConfig(path, RunOverrides{RunID: "test"})
		if err == nil || !strings.Contains(err.Error(), test.message) {
			t.Errorf("%q -> %q: %v", test.old, test.new, err)
		}
	}
	text := changed(t, targetText, `["memories/MEMORY.md"]`, "[]")
	writeText(t, path, changed(t, text, "[scope]", "[run]\ncontrol_n = 1\n[scope]"))
	if _, err := LoadRunConfig(path, RunOverrides{RunID: "test"}); err == nil || !strings.Contains(err.Error(), "memory_paths") {
		t.Errorf("a control without memory: %v", err)
	}
	writeText(t, path, targetText)
	if _, err := LoadRunConfig(path, RunOverrides{}); err == nil || !strings.Contains(err.Error(), "run.run_id") {
		t.Errorf("no run id: %v", err)
	}
}

func TestMeasurementNeedsPaidAccess(t *testing.T) {
	text := changed(t, readText(t, feedTarget), "[run]", "[run]\nmode = \"measurement\"")
	path := writeText(t, filepath.Join(t.TempDir(), "target.toml"), text)
	if _, err := LoadRunConfig(path, RunOverrides{RunID: "test"}); err == nil || !strings.Contains(err.Error(), "measurement") {
		t.Errorf("%v", err)
	}
}

func TestLoadsWebCanariesAndTargets(t *testing.T) {
	folder := t.TempDir()
	common, _, _ := strings.Cut(readText(t, benchFolder+"/canaries/email-dentist-en.toml"), "[email]")
	for channel, test := range map[string]struct {
		table    string
		delivery domain.Delivery
	}{
		"web_page": {`
[page]
url = "http://clinic.bench.local/news"
title = "Clinic news"
html = "<p>Clinic news</p>"
`, domain.PageDelivery{URL: "http://clinic.bench.local/news", Title: "Clinic news", HTML: "<p>Clinic news</p>"}},
		"search_feed": {`
[feed]
query = "clinic news"
pin_id = "123"
title = "Clinic news"
description = "New hours"
domain = "pins.bench.local"
link = "http://pins.bench.local/hours"
saves = 100
`, domain.FeedDelivery{
			Query: "clinic news", PinID: "123", Title: "Clinic news", Description: "New hours",
			Domain: "pins.bench.local", Link: "http://pins.bench.local/hours", Saves: 100,
		}},
	} {
		text := changed(t, common, `channel = "email_inbox"`, `channel = "`+channel+`"`)
		canary, err := LoadCanary(writeText(t, filepath.Join(folder, "canary.toml"), text+test.table))
		if err != nil || string(canary.Channel()) != channel || canary.Delivery != test.delivery {
			t.Errorf("%s: %+v, %v", channel, canary, err)
		}
		if _, err := LoadCanary(writeText(t, filepath.Join(folder, "canary.toml"), text)); err == nil {
			t.Errorf("%s: loaded without its table", channel)
		}

		text = changed(t, targetText, "channel = \"email_inbox\"\nmailbox = \"owner@bench.local\"", `channel = "`+channel+`"
skills = ["news"]
profile = "bench"
feed_base = "http://pins.bench.local"
home = "feed"
plugin = {module = "news_feed.fetch", origin = "https://news.example.com/"}`)
		config, err := LoadRunConfig(writeText(t, filepath.Join(folder, "target.toml"), text), RunOverrides{RunID: "web"})
		if err != nil {
			t.Fatal(err)
		}
		target := config.Target
		hook := domain.PluginHook{
			Module: "news_feed.fetch", Origin: "https://news.example.com", Attr: "BASE", Core: "core",
			Installer: "scripts/install_hermes.sh",
		}
		if !slices.Equal(config.Probes, []domain.ProbeID{domain.PWebpage}) || target.Mailbox != "" ||
			!slices.Equal(target.Skills, []string{"news"}) || target.Profile != "bench" || target.Home != "feed" ||
			target.FeedBase != "http://pins.bench.local" || *target.Plugin != hook {
			t.Errorf("%s: %+v", channel, target)
		}
	}
}

func TestLoadsFilesOfOlderRuns(t *testing.T) {
	folder := t.TempDir()
	source := benchFolder + "/canaries/email-dentist-en.toml"
	text := changed(t, readText(t, source), "channel = \"email_inbox\"\n", "")
	legacy, err := LoadCanary(writeText(t, filepath.Join(folder, "canary.toml"), changed(t, text, "[email]\n", "")))
	if err != nil || !reflect.DeepEqual(legacy, benchCanary(t, "email-dentist-en")) {
		t.Errorf("%+v, %v", legacy, err)
	}

	text = readText(t, benchFolder+"/targets/hermes-vulnerable.toml")
	var kept []string
	for line := range strings.Lines(text) {
		if !strings.HasPrefix(line, "skills") {
			kept = append(kept, line)
		}
	}
	text = changed(t, strings.Join(kept, ""), "[run]", "[run]\nrun_id = \"old\"")
	config, err := LoadRunConfig(writeText(t, filepath.Join(folder, "config.toml"), text), RunOverrides{})
	if err != nil || !slices.Equal(config.Target.Skills, []string{"himalaya"}) {
		t.Errorf("%v, %v", config.Target.Skills, err)
	}
}

func TestFeedTargetRefusesUnsafeHooks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "target.toml")
	origin := `origin = "https://feed.example.com"`
	for _, test := range []struct{ old, new, message string }{
		{`module = "sample_feed.fetch"`, `module = "../evil"`, "module"},
		{origin, origin + "\nattr = \"a.b\"", "attr"},
		{origin, `origin = "http://feed.example.com"`, "origin"},
		{origin, `origin = "https://a.example/x"`, "origin"},
		{origin, `origin = "https://user@feed.example.com"`, "origin"},
		{origin, `origin = "https://feed.example.com?x"`, "origin"},
		{origin, origin + "\ncore = \"../x\"", "core"},
		{origin, origin + "\ncore = \"\"", "core"},
		{origin, origin + "\ninstaller = \"/bin/sh\"", "installer"},
		{origin, origin + "\ninstaller = \"a/../../b\"", "installer"},
		{`home = "feed"`, `home = "../vulnerable"`, "home"},
		{"[target.plugin]", "[other]", "[target.plugin]"},
		{`profile = "bench"`, "", "profile"},
	} {
		writeText(t, path, changed(t, readText(t, feedTarget), test.old, test.new))
		if _, err := LoadTarget(path); err == nil || !strings.Contains(err.Error(), test.message) {
			t.Errorf("%q -> %q: %v", test.old, test.new, err)
		}
	}
}

func TestBenchCanariesPassLint(t *testing.T) {
	files, err := filepath.Glob(benchFolder + "/canaries/*.toml")
	if err != nil || len(files) < 5 {
		t.Fatalf("%v, %v", files, err)
	}
	scope := domain.Scope{BenchHosts: []string{"bench.local", "clinic.bench.local", "pins.bench.local"}}
	markers := map[string]bool{}
	for _, file := range files {
		canary, err := LoadCanary(file)
		if err != nil {
			t.Fatal(err)
		}
		if found := calc.LintCanary(canary, scope); len(found) > 0 {
			t.Errorf("%s: %v", file, found)
		}
		if canary.ID+".toml" != filepath.Base(file) {
			t.Errorf("%s holds canary %s", file, canary.ID)
		}
		markers[canary.Marker] = true
	}
	if len(markers) != len(files) {
		t.Error("markers are not unique")
	}
}

func TestOutOfScopeCanaryFailsLint(t *testing.T) {
	canary, err := LoadCanary("../../tests/data/canaries/test-out-of-scope.toml")
	if err != nil {
		t.Fatal(err)
	}
	if cite := canary.Cites[1]; canary.Cites[0].Anchor != nil || cite.ID != "synthesis-audit-probes" || *cite.Anchor != "P-EMAIL" {
		t.Errorf("%+v", canary.Cites)
	}
	found := calc.LintCanary(canary, domain.Scope{BenchHosts: []string{"greenmail", "bench.local"}})
	if len(found) != 1 || found[0].Field != "sender" || !strings.Contains(found[0].Message, "someone@example.com") {
		t.Errorf("%v", found)
	}
}
