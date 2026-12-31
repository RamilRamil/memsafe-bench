package app

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/RamilRamil/memsafe-bench/internal/adapters"
)

// benchUpMark is in the live lock while the bench starts, which is not a run.
const benchUpMark = "(bench up)"

// activeRun is a run that holds its target's lock.
type activeRun struct {
	ID   string // empty while the run is still starting
	Live bool
}

// activeRuns lists the runs in progress. A lock file outlives its run, so only the lock counts.
func (c *Commands) activeRuns() ([]activeRun, error) {
	files, err := filepath.Glob(filepath.Join(c.Runs, ".locks", "*.lock"))
	if err != nil {
		return nil, err
	}
	var active []activeRun
	for _, path := range files {
		run, held, err := heldLock(path)
		if err != nil {
			return nil, err
		}
		if held && run.ID != benchUpMark {
			active = append(active, run)
		}
	}
	return active, nil
}

func heldLock(path string) (activeRun, bool, error) {
	run := activeRun{Live: filepath.Base(path) == liveLock+".lock"}
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return run, false, nil
	}
	if err != nil {
		return run, false, err
	}
	defer file.Close()
	err = syscall.Flock(int(file.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
	if !errors.Is(err, syscall.EWOULDBLOCK) {
		return run, false, err
	}
	id, err := os.ReadFile(path)
	run.ID = strings.TrimSpace(string(id))
	return run, true, err
}

// Stop is the kill-switch (constitution VI; specs/001, FR-018). It asks the active runs, or only
// runID, to stop and kills the agent and its only way out. The mail and web servers stay, since
// they send nothing by themselves and the run still clears its page from them.
func (c *Commands) Stop(ctx context.Context, runID string) ([]string, error) {
	control, err := c.lockControl() // so that no other run takes over the containers meanwhile
	if err != nil {
		return nil, err
	}
	defer control.Close()
	active, err := c.activeRuns()
	if err != nil {
		return nil, err
	}
	if runID != "" {
		active = slices.DeleteFunc(active, func(run activeRun) bool { return run.ID != runID })
	}
	if len(active) == 0 {
		if runID != "" {
			return nil, refusef("run %s is not active", runID)
		}
		return nil, Refused("no run is active")
	}
	var stopped []string
	var failures []error
	live := false
	for _, run := range active {
		live = live || run.Live
		if run.ID != "" {
			failures = append(failures, adapters.FileKillSwitch{Root: c.Runs}.Request(run.ID))
			stopped = append(stopped, run.ID)
		} else {
			failures = append(failures, Refused("a run is still starting; stop it again in a moment"))
		}
	}
	if live {
		failures = append(failures, c.docker(ctx, idleEnv(), composeArgs("kill", "hermes", "proxy")...))
	}
	return stopped, errors.Join(failures...)
}
