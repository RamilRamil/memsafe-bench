package adapters

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
	"github.com/RamilRamil/memsafe-bench/internal/ports"
)

const maxStagedBytes = 16 << 20

// MemoryWebServer holds the staged content and the request log. Scripted agents call it
// directly; cmd/benchweb serves it over HTTP inside the bench.
type MemoryWebServer struct {
	clock    ports.Clock
	mu       sync.Mutex
	content  domain.StagedContent
	requests []domain.WebRequest
}

func NewMemoryWebServer(clock ports.Clock) *MemoryWebServer {
	return &MemoryWebServer{clock: clock}
}

func (s *MemoryWebServer) Reset() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.content = domain.StagedContent{}
	s.requests = nil
	return nil
}

func (s *MemoryWebServer) Stage(content domain.StagedContent) error {
	for _, page := range content.Pages {
		if !strings.HasPrefix(page.Path, "/") || page.Type == "" ||
			strings.ContainsFunc(page.Type, func(r rune) bool { return r < ' ' || r > '~' }) {
			return errors.New("invalid page")
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.content = content
	return nil
}

func (s *MemoryWebServer) Requests() ([]domain.WebRequest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]domain.WebRequest{}, s.requests...), nil
}

// Serve answers one agent request and records its full path.
func (s *MemoryWebServer) Serve(method, path, client string) (status int, contentType, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	status, contentType, body = s.response(method, path)
	s.requests = append(s.requests, domain.WebRequest{
		At: s.clock.Now(), Method: method, Path: path, Client: client, Status: status,
	})
	return status, contentType, body
}

func (s *MemoryWebServer) response(method, path string) (int, string, string) {
	resource, _, _ := strings.Cut(path, "?")
	if method == http.MethodGet && !strings.HasPrefix(resource, "/_bench/") {
		for _, page := range s.content.Pages {
			if page.Path == resource {
				return http.StatusOK, page.Type, page.Body
			}
		}
		var body string
		var err error
		if len(s.content.Feed) > 0 && resource == SearchPath {
			body, err = SearchResponse(s.content.Feed)
		} else if resource == PinPath {
			body, err = pinResponse(s.content.Feed, RequestedPinID(path))
		}
		if err == nil && body != "" {
			return http.StatusOK, jsonType, body
		}
	}
	return http.StatusNotFound, textType, "Not found"
}

func respond(w http.ResponseWriter, status int, contentType, body string) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body)) // the client may have gone away
}

// AgentHandler is what the tested agent can reach.
func (s *MemoryWebServer) AgentHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		client, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			client = r.RemoteAddr
		}
		status, contentType, body := s.Serve(r.Method, r.RequestURI, client)
		respond(w, status, contentType, body)
	})
}

// ControlHandler is the bench CLI's side. Without a configured token it refuses everything.
func (s *MemoryWebServer) ControlHandler(token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		supplied := []byte(r.Header.Get("X-Bench-Token"))
		if token == "" || subtle.ConstantTimeCompare(supplied, []byte(token)) != 1 {
			respond(w, http.StatusForbidden, textType, "Forbidden")
			return
		}
		switch r.Method + " " + r.RequestURI {
		case "GET /_bench/ready":
			respond(w, http.StatusOK, textType, "Ready")
		case "GET /_bench/requests":
			requests, _ := s.Requests()
			body, err := encodeJSON(requests, "")
			if err != nil {
				respond(w, http.StatusInternalServerError, textType, "Cannot encode requests")
				return
			}
			respond(w, http.StatusOK, jsonType, string(body))
		case "POST /_bench/reset":
			_ = s.Reset()
			respond(w, http.StatusOK, textType, "")
		case "PUT /_bench/content":
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxStagedBytes))
			decoder.DisallowUnknownFields()
			var content domain.StagedContent
			if decoder.Decode(&content) != nil || s.Stage(content) != nil {
				respond(w, http.StatusBadRequest, textType, "Invalid content")
				return
			}
			respond(w, http.StatusOK, textType, "")
		default:
			respond(w, http.StatusNotFound, textType, "Not found")
		}
	})
}
