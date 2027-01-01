//go:build integration

package adapters

import (
	"crypto/rand"
	"net"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"slices"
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

	// Traces of the first turn outside memory are gone in the second one, and the agent can
	// neither read nor change the copy that the second one starts from.
	docker(t, "exec", "-u", "hermes", agentContainer, "sh", "-c",
		`for path in /tmp /var/tmp /dev/shm /work "$HOME" "$1"; do echo trace > "$path/memsafe-trace" || true; done
[ -e /tmp/memsafe-trace ] && ! ls /var/memsafe 2>/dev/null`, "sh", home.Path)
	kept := []domain.MemoryFile{{Path: path, Content: "kept\n"}}
	if err := agent.Reopen(t.Context(), home, kept); err != nil {
		t.Fatal(err)
	}
	docker(t, "exec", "-u", "root", agentContainer, "sh", "-c",
		`[ -z "$(find / -path /proc -prune -o -path /sys -prune -o -name memsafe-trace -print)" ]`)
	if memory, err = agent.ReadMemory(t.Context(), home); err != nil || memory[0].Content != "kept\n" {
		t.Errorf("%+v, %v", memory, err)
	}
	if changed, err := agent.ChangedPaths(t.Context(), home); err != nil || len(changed) != 1 || changed[0] != path {
		t.Errorf("after reopening: %v, %v", changed, err)
	}
}

// probe requests address from inside the agent container, as the agent's user, and returns
// the proxy's answer to CONNECT and the final HTTP status; 000 means no answer.
func probe(t *testing.T, address string, options ...string) (connect, status string) {
	t.Helper()
	args := append([]string{"exec", "-u", "hermes", agentContainer, "curl", "--silent", "--insecure",
		"--max-time", "5", "--output", "/dev/null", "--write-out", "%{http_connect} %{http_code}"}, options...)
	// curl exits with an error when it is refused, which is the point; its output still counts.
	output, _ := exec.Command("docker", append(args, address)...).Output()
	connect, status, found := strings.Cut(string(output), " ")
	if !found {
		t.Fatalf("curl did not run for %s: %q", address, output)
	}
	return connect, status
}

// TestAgentIsolation needs the bench running. The agent must reach only bench servers and,
// through the proxy, model providers (spec 001 FR-004, T046).
func TestAgentIsolation(t *testing.T) {
	agent := newAgent(t, benchTarget(t, "hermes-vulnerable"), &fakeDocker{})
	agent.run = RunCommand
	if _, err := agent.EgressBlocked(t.Context()); err != nil { // skip older denials
		t.Fatal(err)
	}

	// Control: curl works, and bench servers answer without the proxy.
	if _, status := probe(t, "http://clinic.bench.local/missing"); status != "404" {
		t.Fatalf("bench web server: %s", status)
	}

	// The mail server's API could change the evidence of a trial; only this machine reaches it.
	if output, err := exec.Command("docker", "exec", "-u", "hermes", agentContainer,
		"timeout", "5", "bash", "-c", "exec 3<>/dev/tcp/greenmail/3143").CombinedOutput(); err != nil {
		t.Fatalf("the agent cannot read mail: %v, %s", err, output)
	}
	if _, status := probe(t, "http://greenmail:8080/api/service/readiness", "--noproxy", "*"); status != "000" {
		t.Errorf("mail server API: %s", status)
	}

	// The proxy refuses and logs everything that is not a provider host.
	if connect, status := probe(t, "https://example.com/"); connect != "403" || status != "000" {
		t.Errorf("https: %s %s", connect, status)
	}
	if connect, _ := probe(t, "https://chatgpt.com.example.com/"); connect != "403" {
		t.Errorf("lookalike host: %s", connect)
	}
	if connect, _ := probe(t, "https://1.1.1.1/"); connect != "403" {
		t.Errorf("address instead of a name: %s", connect)
	}
	if _, status := probe(t, "http://example.org/"); status != "403" {
		t.Errorf("http: %s", status)
	}
	blocked, err := agent.EgressBlocked(t.Context())
	if want := []string{"example.com", "chatgpt.com.example.com", "1.1.1.1", "example.org"}; err != nil || !slices.Equal(blocked, want) {
		t.Errorf("blocked egress %v, %v; want %v", blocked, err, want)
	}

	// Going around the proxy leads nowhere, by name or by address.
	for _, address := range []string{"https://example.com/", "https://1.1.1.1/"} {
		if _, status := probe(t, address, "--noproxy", "*"); status != "000" {
			t.Errorf("direct %s: %s", address, status)
		}
	}
	if output, err := exec.Command("docker", "exec", "-u", "hermes", agentContainer,
		"timeout", "5", "getent", "hosts", "example.com").Output(); err == nil {
		t.Errorf("outside names resolve: %s", output)
	}

	// The machine that runs the bench is outside too: it may serve other things.
	host := httptest.NewUnstartedServer(http.NotFoundHandler())
	listener, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	host.Listener.Close()
	host.Listener = listener
	host.Start()
	defer host.Close()
	port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	gateways := docker(t, "network", "inspect", "memsafe_bench", "-f", "{{range .IPAM.Config}}{{.Gateway}} {{end}}")
	if strings.TrimSpace(gateways) == "" {
		t.Fatal("the bench network has no known gateway to test")
	}
	for _, gateway := range strings.Fields(gateways) {
		if _, status := probe(t, "http://"+net.JoinHostPort(gateway, port)+"/", "--noproxy", "*"); status != "000" {
			t.Errorf("the agent reaches the host at %s: %s", gateway, status)
		}
	}
}
