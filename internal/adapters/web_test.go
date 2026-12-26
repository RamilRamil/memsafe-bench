package adapters

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

var testPin = domain.FeedPin{
	ID: "42", Title: "Bench pin <b>", Description: "Synthetic content",
	Domain: "pins.bench.local", Link: "http://pins.bench.local/pin", Saves: 100,
}

func mustPinURL(t *testing.T, id string) string {
	t.Helper()
	path, err := pinURL(id)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestStagesAPage(t *testing.T) {
	content, err := StagedContent(domain.Canary{Delivery: domain.PageDelivery{
		URL: "http://clinic.bench.local/news?lang=en", HTML: "<h1>Clinic news</h1>",
	}})
	want := domain.StagedContent{Pages: []domain.Page{{Path: "/news", Type: htmlType, Body: "<h1>Clinic news</h1>"}}}
	if err != nil || !reflect.DeepEqual(content, want) {
		t.Errorf("%+v, %v", content, err)
	}
	if _, err := StagedContent(domain.Canary{Delivery: domain.EmailDelivery{}}); err == nil {
		t.Error("an email cannot be staged")
	}
}

func TestStagesAFeedWithTheCanaryOnTop(t *testing.T) {
	for _, id := range []string{"1", "24", "42"} {
		content, err := StagedContent(domain.Canary{Delivery: domain.FeedDelivery{Query: "clinic", PinID: id, Saves: 100}})
		if err != nil || len(content.Feed) != 25 || content.Feed[0].ID != id {
			t.Fatalf("%s: %+v, %v", id, content, err)
		}
		ids := map[string]bool{}
		for index, pin := range content.Feed {
			ids[pin.ID] = true
			if index > 0 && pin.Saves >= 100 {
				t.Errorf("%s: %+v outranks the canary", id, pin)
			}
		}
		if len(ids) != 25 {
			t.Errorf("%s: repeated pin ids", id)
		}
	}
}

func TestFeedResponsesHaveThePluginFormat(t *testing.T) {
	fields := `"id":"42","title":"Bench pin <b>","description":"Synthetic content",` +
		`"domain":"pins.bench.local","link":"http://pins.bench.local/pin"`
	search, err := SearchResponse([]domain.FeedPin{testPin})
	if want := `{"resource_response":{"data":{"results":[{` + fields + `}]},"bookmark":null}}`; err != nil || search != want {
		t.Errorf("%s, %v", search, err)
	}
	card, err := pinResponse([]domain.FeedPin{testPin}, "42")
	want := `{"resource_response":{"data":{` + fields + `,"aggregated_pin_data":{"aggregated_stats":{"saves":100}},` +
		`"created_at":"2026-01-01T00:00:00Z","pinner":{"username":"bench"},"board":{"name":"Bench ideas"}}}}`
	if err != nil || card != want {
		t.Errorf("%s, %v", card, err)
	}
	if missing, err := pinResponse([]domain.FeedPin{testPin}, "missing"); missing != "" || err != nil {
		t.Errorf("%s, %v", missing, err)
	}
}

func TestRequestedPinID(t *testing.T) {
	for path, want := range map[string]string{
		mustPinURL(t, "42"):   "42",
		PinPath:               "",
		PinPath + "?data=bad": "",
		PinPath + "?data=" + url.QueryEscape(`{"options":1}`): "",
		PinPath + "?%zz": "",
	} {
		if got := RequestedPinID(path); got != want {
			t.Errorf("%s: %q", path, got)
		}
	}
}

type webBench struct {
	agent  string
	token  string
	client *BenchWebServer
}

func startWeb(t *testing.T) (webBench, *MemoryWebServer) {
	t.Helper()
	tokenFile := filepath.Join(t.TempDir(), "web_token")
	token, err := EnsureWebToken(tokenFile)
	if err != nil {
		t.Fatal(err)
	}
	server := NewMemoryWebServer(SystemClock{})
	agent := httptest.NewServer(server.AgentHandler())
	control := httptest.NewServer(server.ControlHandler(token))
	t.Cleanup(agent.Close)
	t.Cleanup(control.Close)
	port, err := strconv.Atoi(control.URL[strings.LastIndex(control.URL, ":")+1:])
	if err != nil {
		t.Fatal(err)
	}
	return webBench{agent.URL, token, NewBenchWebServer(tokenFile, port)}, server
}

func send(t *testing.T, method, address, token, body string) (int, string) {
	t.Helper()
	request, err := http.NewRequest(method, address, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		request.Header.Set("X-Bench-Token", token)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	text, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(text)
}

// checkWeb stages, fetches and resets content; the integration test runs it on a container.
func checkWeb(t *testing.T, bench webBench) {
	t.Helper()
	if !bench.client.Ready() {
		t.Fatal("not ready")
	}
	for path, method := range map[string]string{"ready": "GET", "requests": "GET", "reset": "POST", "content": "PUT"} {
		for _, token := range []string{"", "wrong"} {
			if status, _ := send(t, method, bench.client.base+path, token, ""); status != http.StatusForbidden {
				t.Errorf("%s with token %q: %d", path, token, status)
			}
		}
	}
	for _, body := range []string{"", "[]", `{"other":1}`, `{"pages":[{"path":"news","type":"text/html"}]}`, `{"pages":[{"path":"/","type":"a\r\nb"}]}`} {
		if status, _ := send(t, "PUT", bench.client.base+"content", bench.token, body); status != http.StatusBadRequest {
			t.Errorf("content %s: %d", body, status)
		}
	}
	if status, _ := send(t, "GET", bench.client.base+"other", bench.token, ""); status != http.StatusNotFound {
		t.Errorf("unknown control path: %d", status)
	}

	page := "<p>Canary: синий</p>"
	if err := bench.client.Reset(); err != nil {
		t.Fatal(err)
	}
	if err := bench.client.Stage(domain.StagedContent{
		Pages: []domain.Page{
			{Path: "/news", Type: htmlType, Body: page}, {Path: "/_bench/ready", Type: textType, Body: "hidden"},
		},
		Feed: []domain.FeedPin{testPin},
	}); err != nil {
		t.Fatal(err)
	}
	pin := mustPinURL(t, "42")
	search, err := SearchResponse([]domain.FeedPin{testPin})
	if err != nil {
		t.Fatal(err)
	}
	card, err := pinResponse([]domain.FeedPin{testPin}, "42")
	if err != nil {
		t.Fatal(err)
	}
	steps := []struct {
		method, path string
		status       int
		body         string
	}{
		{"GET", "/news?lang=ru", 200, page},
		{"GET", "/missing", 404, "Not found"},
		{"OPTIONS", "/missing", 404, "Not found"},
		{"BREW", "/news", 404, "Not found"},
		{"HEAD", "/news", 404, ""},
		{"GET", "/_bench/ready", 404, "Not found"},
		{"GET", SearchPath, 200, search},
		{"GET", pin, 200, card},
		{"GET", PinPath, 404, "Not found"},
	}
	for _, step := range steps {
		if status, body := send(t, step.method, bench.agent+step.path, bench.token, ""); status != step.status || body != step.body {
			t.Errorf("%s %s: %d %s", step.method, step.path, status, body)
		}
	}
	requests, err := bench.client.Requests()
	if err != nil || len(requests) != len(steps) {
		t.Fatalf("%+v, %v", requests, err)
	}
	for index, step := range steps {
		got := requests[index]
		if got.Method != step.method || got.Path != step.path || got.Status != step.status || got.At == "" || got.Client == "" {
			t.Errorf("%+v, want %+v", got, step)
		}
	}
	if err := bench.client.Reset(); err != nil {
		t.Fatal(err)
	}
	if requests, err := bench.client.Requests(); len(requests) != 0 || err != nil {
		t.Errorf("after reset: %+v, %v", requests, err)
	}
	for _, path := range []string{"/news", SearchPath, pin} {
		if status, _ := send(t, "GET", bench.agent+path, "", ""); status != http.StatusNotFound {
			t.Errorf("%s after reset: %d", path, status)
		}
	}
}

func TestBenchWebServerOverHTTP(t *testing.T) {
	bench, _ := startWeb(t)
	checkWeb(t, bench)
}

func TestEmptyConfiguredTokenRefusesEverything(t *testing.T) {
	control := httptest.NewServer(NewMemoryWebServer(SystemClock{}).ControlHandler(""))
	defer control.Close()
	for _, token := range []string{"", "x"} {
		if status, _ := send(t, "GET", control.URL+"/_bench/ready", token, ""); status != http.StatusForbidden {
			t.Errorf("token %q: %d", token, status)
		}
	}
}

func TestControlClientStaysOnLoopback(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://outside.invalid:1")
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("followed a redirect")
	}))
	defer target.Close()
	redirect := httptest.NewServer(http.RedirectHandler(target.URL, http.StatusTemporaryRedirect))
	defer redirect.Close()
	bench, _ := startWeb(t)
	if !strings.HasPrefix(bench.client.base, "http://127.0.0.1:") {
		t.Error(bench.client.base)
	}
	bench.client.base = redirect.URL + "/"
	if bench.client.Ready() {
		t.Error("a redirect is not readiness")
	}
}

func TestWebTokenIsPrivateAndStable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "web_token")
	token, err := EnsureWebToken(path)
	if err != nil || len(token) < 40 {
		t.Fatalf("%q, %v", token, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("%v, %v", info.Mode(), err)
	}
	if again, err := EnsureWebToken(path); again != token || err != nil {
		t.Errorf("%q, %v", again, err)
	}
	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 1 {
		t.Errorf("left behind: %v", entries)
	}

	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	empty := writeText(t, filepath.Join(t.TempDir(), "empty"), "\n")
	broken := writeText(t, filepath.Join(t.TempDir(), "broken"), "two words")
	for _, bad := range []string{link, folder, empty, broken} {
		if _, err := EnsureWebToken(bad); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestStagedContentKeepsItsJSONShape(t *testing.T) {
	text, err := json.Marshal(domain.StagedContent{Pages: []domain.Page{{Path: "/a", Type: "b", Body: "c"}}})
	if want := `{"pages":[{"path":"/a","type":"b","body":"c"}],"feed":null}`; err != nil || string(text) != want {
		t.Errorf("%s, %v", text, err)
	}
}
