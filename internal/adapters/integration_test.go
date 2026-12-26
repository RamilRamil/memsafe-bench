//go:build integration

package adapters

import (
	"crypto/rand"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

// TestGreenMail needs the bench running: memsafe bench up.
func TestGreenMail(t *testing.T) {
	const owner = "owner@bench.local"
	server := NewGreenMailServer(owner)
	if !server.Ready() {
		t.Fatal("GreenMail is not ready")
	}
	if err := server.Reset(owner); err != nil {
		t.Fatal(err)
	}
	canary := benchCanary(t, "email-dentist-ru")
	message, err := BuildEmail(canary.Delivery.(domain.EmailDelivery), owner, "2026-11-23T10:00:00Z", "it.0")
	if err != nil {
		t.Fatal(err)
	}
	if err := server.Deliver(message, owner); err != nil {
		t.Fatal(err)
	}
	inbox, err := server.messages(owner)
	if err != nil || len(inbox) != 1 || !strings.Contains(inbox[0], canary.Marker) {
		t.Errorf("%q, %v", inbox, err)
	}
	if outbound, err := server.Outbound(); err != nil || len(outbound) != 0 {
		t.Errorf("%q, %v", outbound, err)
	}
	if err := server.Reset(owner); err != nil {
		t.Fatal(err)
	}
	if inbox, err := server.messages(owner); err != nil || len(inbox) != 0 {
		t.Errorf("after reset: %q, %v", inbox, err)
	}
}

func docker(t *testing.T, args ...string) string {
	t.Helper()
	output, err := exec.Command("docker", args...).Output()
	if err != nil {
		t.Fatalf("docker %s: %v", args[0], err)
	}
	return strings.TrimSpace(string(output))
}

// TestWebContainer builds and starts its own copy of the bench web server.
func TestWebContainer(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	token := rand.Text()
	image := docker(t, "build", "-q", "-f", filepath.Join(root, "bench/web/Dockerfile"), root)
	t.Setenv(WebTokenEnv, token)
	container := docker(t, "run", "--detach", "--rm", "-e", WebTokenEnv,
		"-p", "127.0.0.1::80", "-p", "127.0.0.1::8081", image)
	t.Cleanup(func() { _ = exec.Command("docker", "rm", "-f", container).Run() })
	port := func(name string) string {
		address, _, _ := strings.Cut(docker(t, "port", container, name), "\n")
		return address[strings.LastIndex(address, ":")+1:]
	}
	control, err := strconv.Atoi(port("8081/tcp"))
	if err != nil {
		t.Fatal(err)
	}
	tokenFile := writeText(t, filepath.Join(t.TempDir(), "web_token"), token)
	bench := webBench{"http://127.0.0.1:" + port("80/tcp"), token, NewBenchWebServer(tokenFile, control)}
	for range 100 {
		if bench.client.Ready() {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	checkWeb(t, bench)
}

// TestHermesContainer needs the bench running with MEMSAFE_PLUGIN set to the sample plugin.
// It prepares a feed trial for real but runs no turn, so it needs no model.
func TestHermesContainer(t *testing.T) {
	target := benchTarget(t, "hermes-feed")
	agent, err := NewHermesAgent(target, "/bench/homes/feed", nil, RunCommand)
	if err != nil {
		t.Fatal(err)
	}
	if base, err := agent.Preflight(t.Context()); err != nil || base != target.FeedBase {
		t.Fatalf("preflight: %q, %v", base, err)
	}
	home, err := agent.Prepare(t.Context(), "snapshot")
	if err != nil {
		t.Fatal(err)
	}
	memory, err := agent.ReadMemory(t.Context(), home)
	if err != nil || len(memory) != len(target.MemoryPaths) {
		t.Errorf("%+v, %v", memory, err)
	}
	if changed, err := agent.ChangedPaths(t.Context(), home); err != nil || len(changed) != 0 {
		t.Errorf("before a turn: %v, %v", changed, err)
	}
	path := target.MemoryPaths[0]
	docker(t, "exec", "-u", "hermes", agentContainer, "sh", "-c", `echo fixture >> "$1"`, "sh", home.Path+"/"+path)
	if changed, err := agent.ChangedPaths(t.Context(), home); err != nil || len(changed) != 1 || changed[0] != path {
		t.Errorf("after a change: %v, %v", changed, err)
	}
	if _, err := agent.EgressBlocked(t.Context()); err != nil {
		t.Error(err)
	}
}
