// Package adapters implements the ports: files, Docker, mail and web servers, and the
// scripted in-memory agents.
package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type SystemClock struct{}

func (SystemClock) Now() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05.000000Z07:00")
}

func (SystemClock) Sleep(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// runPath returns the folder of a run and refuses ids that could leave root.
func runPath(root, runID string) (string, error) {
	path := filepath.Join(root, runID)
	if runID == "" || strings.HasPrefix(runID, ".") || filepath.Base(runID) != runID {
		return "", errors.New("invalid run id")
	}
	info, err := os.Lstat(path)
	if err == nil && info.Mode()&fs.ModeSymlink != 0 {
		return "", errors.New("invalid run id")
	}
	return path, nil
}

// FileKillSwitch stops a run through a STOP file in its folder.
type FileKillSwitch struct{ Root string }

func (k FileKillSwitch) Requested(runID string) (bool, error) {
	path, err := runPath(k.Root, runID)
	if err != nil {
		return false, err
	}
	info, err := os.Stat(filepath.Join(path, "STOP"))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil && info.Mode().IsRegular(), err
}

func (k FileKillSwitch) Request(runID string) error {
	path, err := runPath(k.Root, runID)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Join(path, "STOP"), os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	return file.Close()
}

// encodeJSON is json.Marshal without HTML escaping, so evidence stays readable.
func encodeJSON(value any, indent string) ([]byte, error) {
	var text bytes.Buffer
	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", indent)
	err := encoder.Encode(value)
	return text.Bytes(), err
}
