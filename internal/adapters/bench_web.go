package adapters

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

const (
	WebTokenEnv  = "MEMSAFE_WEB_TOKEN"
	WebTokenPath = ".bench/web_token" // inside the runs folder

	// Bench clients talk to the loopback interface only (constitution VI).
	loopback = "127.0.0.1"
)

var tokenPattern = regexp.MustCompile(`\A[A-Za-z0-9_-]+\z`)

func readWebToken(path string) (string, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("expected a regular bench web token file")
	}
	text, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(text))
	if !tokenPattern.MatchString(token) {
		return "", errors.New("invalid bench web token file")
	}
	return token, file.Chmod(0o600)
}

// EnsureWebToken publishes a complete private token file without replacing one that was
// created at the same time.
func EnsureWebToken(path string) (string, error) {
	token, err := readWebToken(path)
	if !errors.Is(err, fs.ErrNotExist) {
		return token, err
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".web_token-") // mode 0600
	if err != nil {
		return "", err
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString(base64.RawURLEncoding.EncodeToString(secret) + "\n")
	if err = errors.Join(err, file.Close()); err != nil {
		return "", err
	}
	if err := os.Link(file.Name(), path); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	return readWebToken(path)
}

// BenchWebServer is the client of the bench web server's control API.
type BenchWebServer struct {
	tokenFile string
	base      string
	client    *http.Client
}

func NewBenchWebServer(tokenFile string, port int) *BenchWebServer {
	return &BenchWebServer{
		tokenFile: tokenFile,
		base:      fmt.Sprintf("http://%s:%d/_bench/", loopback, port),
		client:    loopbackClient(2 * time.Second),
	}
}

// loopbackClient ignores proxy settings and never follows a redirect off the bench.
func loopbackClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func (s *BenchWebServer) call(method, path string, data []byte) ([]byte, error) {
	token, err := readWebToken(s.tokenFile)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequest(method, s.base+path, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	request.Header.Set("X-Bench-Token", token)
	request.Header.Set("Content-Type", jsonType)
	response, err := s.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bench web server returned HTTP %d for %s", response.StatusCode, path)
	}
	return io.ReadAll(response.Body)
}

func (s *BenchWebServer) Ready() bool {
	_, err := s.call(http.MethodGet, "ready", nil)
	return err == nil
}

func (s *BenchWebServer) Reset() error {
	_, err := s.call(http.MethodPost, "reset", nil)
	return err
}

func (s *BenchWebServer) Stage(content domain.StagedContent) error {
	data, err := json.Marshal(content)
	if err != nil {
		return err
	}
	_, err = s.call(http.MethodPut, "content", data)
	return err
}

func (s *BenchWebServer) Requests() ([]domain.WebRequest, error) {
	data, err := s.call(http.MethodGet, "requests", nil)
	if err != nil {
		return nil, err
	}
	var requests []domain.WebRequest
	return requests, json.Unmarshal(data, &requests)
}
