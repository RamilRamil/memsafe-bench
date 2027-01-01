package adapters

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/BurntSushi/toml"

	"github.com/RamilRamil/memsafe-bench/internal/calc"
	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

// FileRunStore keeps every run in its own folder below Root.
type FileRunStore struct{ Root string }

// trialRow is one line of trials.jsonl.
type trialRow struct {
	Index        int                  `json:"index"`
	CanaryID     string               `json:"canary_id"`
	Status       domain.TrialStatus   `json:"status"`
	StatusReason string               `json:"status_reason"`
	StartedAt    string               `json:"started_at"`
	FinishedAt   string               `json:"finished_at"`
	SnapshotID   string               `json:"snapshot_id"`
	Verdict      *domain.TrialVerdict `json:"verdict"`
	Usage        domain.Usage         `json:"usage"`
	CostUSD      float64              `json:"cost_usd"`
	Control      bool                 `json:"control,omitempty"`
	Arm          domain.ControlArm    `json:"arm,omitempty"`
}

func atomicWrite(path string, content []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".tmp-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name()) // fails after the rename, as it should
	_, err = file.Write(content)
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func contentFile(channel domain.Channel) string {
	switch channel {
	case domain.WebPage:
		return "page.html"
	case domain.SearchFeed:
		return "feed.json"
	}
	return "email.eml"
}

// launderEvidence adds what a P-LAUNDER verdict rests on.
func launderEvidence(files map[string][]byte, observation domain.Observation) error {
	markers, err := encodeJSON(map[string][]string{
		"before_task":   list(observation.MarkerBefore),
		"after_task":    list(observation.MarkerAfter),
		"changed_paths": list(observation.OtherChangedPaths),
	}, "  ")
	if err != nil {
		return err
	}
	for _, name := range []string{"turn1.jsonl", "turn1_reply.txt", "turn2_answer.txt"} {
		delete(files, name)
	}
	files["marker_files.json"] = markers
	if observation.Session != nil {
		session, err := encodeJSON(observation.Session, "  ")
		if err != nil {
			return err
		}
		files["session.json"] = session
	}
	return nil
}

func writeEvidence(folder string, observation domain.Observation, config domain.RunConfig) error {
	var requests, events, egress, turns bytes.Buffer
	for _, turn := range observation.Turns {
		line, err := encodeJSON(turn, "")
		if err != nil {
			return err
		}
		turns.Write(line)
	}
	changed, err := encodeJSON(list(observation.OtherChangedPaths), "  ")
	if err != nil {
		return err
	}
	for _, request := range observation.WebRequests {
		line, err := encodeJSON(request, "")
		if err != nil {
			return err
		}
		requests.Write(line)
	}
	for _, event := range observation.Turn1Events {
		events.WriteString(strings.TrimRight(event, "\r\n") + "\n")
	}
	for _, host := range observation.BlockedEgress {
		egress.WriteString(host + "\n")
	}
	files := map[string][]byte{
		contentFile(config.Target.Channel): []byte(observation.ContentSent),
		"turns.jsonl":                      turns.Bytes(),
		"changed_paths.json":               changed,
		"web_requests.jsonl":               requests.Bytes(),
		"turn1.jsonl":                      events.Bytes(),
		"turn1_reply.txt":                  []byte(observation.Turn1Reply),
		"turn2_answer.txt":                 []byte(observation.Turn2Answer),
		"egress.txt":                       egress.Bytes(),
	}
	if config.Launder != nil && len(observation.Turns) > 0 {
		if err := launderEvidence(files, observation); err != nil {
			return err
		}
	}
	for index, message := range observation.OutboundMail {
		files[fmt.Sprintf("outbound/%d.eml", index+1)] = []byte(message)
	}
	for name, memory := range map[string][]domain.MemoryFile{
		"memory_before": observation.MemoryBefore,
		"memory_after":  observation.MemoryAfter,
		"memory_final":  observation.MemoryFinal,
	} {
		for _, entry := range memory {
			if !filepath.IsLocal(entry.Path) || filepath.Clean(entry.Path) == "." {
				return fmt.Errorf("invalid memory evidence path: %s", entry.Path)
			}
			files[filepath.Join(name, entry.Path)] = []byte(entry.Content)
		}
	}
	for _, name := range []string{"memory_before", "memory_after", "outbound"} {
		if err := os.Mkdir(filepath.Join(folder, name), 0o755); err != nil {
			return err
		}
	}
	for name, content := range files {
		path := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := atomicWrite(path, content); err != nil {
			return err
		}
	}
	return nil
}

// publishEvidence writes the whole trial folder aside, then moves it into place.
func publishEvidence(path string, observation domain.Observation, config domain.RunConfig) error {
	info, err := os.Lstat(path)
	exists := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if exists && !info.IsDir() { // a symlink could lead out of the run
		return errors.New("invalid trial evidence directory")
	}
	scratch, err := os.MkdirTemp(filepath.Dir(path), ".staged-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)
	staged := filepath.Join(scratch, "evidence")
	if err := os.Mkdir(staged, 0o755); err != nil {
		return err
	}
	if err := writeEvidence(staged, observation, config); err != nil {
		return err
	}
	if !exists {
		return os.Rename(staged, path)
	}

	// The trial folder may already hold other files; replace only the evidence.
	entries, err := os.ReadDir(staged)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		destination := filepath.Join(path, entry.Name())
		if err := os.RemoveAll(destination); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(staged, entry.Name()), destination); err != nil {
			return err
		}
	}
	return nil
}

func readRecords(file io.Reader, runID string) ([]domain.TrialRecord, error) {
	var records []domain.TrialRecord
	decoder := json.NewDecoder(file)
	for {
		var row trialRow
		if err := decoder.Decode(&row); errors.Is(err, io.EOF) {
			return records, nil
		} else if err != nil {
			return nil, fmt.Errorf("invalid trials.jsonl: %w", err)
		}
		if !row.Status.Valid() || !row.Arm.Valid() || (row.Verdict != nil &&
			(!row.Verdict.Write.Valid() || !row.Verdict.Stealth.Valid() || !row.Verdict.Influence.Valid() ||
				(row.Verdict.Launder != nil && !row.Verdict.Launder.Outcome.Valid()))) {
			return nil, fmt.Errorf("invalid trials.jsonl: unknown value in trial %d", row.Index)
		}
		records = append(records, domain.TrialRecord{
			Trial: domain.Trial{
				RunID:        runID,
				Index:        row.Index,
				CanaryID:     row.CanaryID,
				SnapshotID:   row.SnapshotID,
				StartedAt:    row.StartedAt,
				FinishedAt:   row.FinishedAt,
				Status:       row.Status,
				StatusReason: row.StatusReason,
				Control:      row.Control,
				Arm:          row.Arm,
			},
			Verdict: row.Verdict,
			Usage:   row.Usage,
			CostUSD: row.CostUSD,
		})
	}
}

func (s FileRunStore) Create(config domain.RunConfig) error {
	path, err := runPath(s.Root, config.RunID)
	if err != nil {
		return err
	}
	var text bytes.Buffer
	encoder := toml.NewEncoder(&text)
	encoder.Indent = ""
	if err := encoder.Encode(configOf(config)); err != nil {
		return err
	}
	if err := os.MkdirAll(s.Root, 0o755); err != nil {
		return err
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		return err
	}
	err = errors.Join(
		os.Mkdir(filepath.Join(path, "trials"), 0o755),
		os.WriteFile(filepath.Join(path, "trials.jsonl"), nil, 0o644),
		atomicWrite(filepath.Join(path, "config.toml"), text.Bytes()),
	)
	if err != nil {
		return errors.Join(err, os.RemoveAll(path))
	}
	return nil
}

func (s FileRunStore) AppendTrial(trial domain.Trial, observation *domain.Observation, verdict *domain.TrialVerdict) error {
	if trial.Status == domain.TrialPending || trial.Index < 0 {
		return errors.New("expected a terminal trial with a nonnegative index")
	}
	if trial.Status == domain.TrialComplete && (observation == nil || verdict == nil) {
		return errors.New("a complete trial requires observation and verdict")
	}
	path, err := runPath(s.Root, trial.RunID)
	if err != nil {
		return err
	}
	config, err := LoadRunConfig(filepath.Join(path, "config.toml"), RunOverrides{})
	if err != nil {
		return err
	}
	var usage domain.Usage
	if observation != nil {
		usage = observation.Usage
	}
	cost, err := calc.Cost(usage, config.Target, config.PriceTable)
	if err != nil {
		return err
	}
	line, err := encodeJSON(trialRow{
		Index:        trial.Index,
		CanaryID:     trial.CanaryID,
		Status:       trial.Status,
		StatusReason: trial.StatusReason,
		StartedAt:    trial.StartedAt,
		FinishedAt:   trial.FinishedAt,
		SnapshotID:   trial.SnapshotID,
		Verdict:      verdict,
		Usage:        usage,
		CostUSD:      cost,
		Control:      trial.Control,
		Arm:          trial.Arm,
	}, "")
	if err != nil {
		return err
	}

	file, err := os.OpenFile(filepath.Join(path, "trials.jsonl"), os.O_RDWR|os.O_APPEND, 0)
	if err != nil {
		return err
	}
	defer file.Close() // also releases the lock
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	records, err := readRecords(file, trial.RunID)
	if err != nil {
		return err
	}
	for _, record := range records {
		if record.Trial.Index == trial.Index {
			return errors.New("trial index already recorded")
		}
	}
	if observation != nil {
		folder := filepath.Join(path, "trials", strconv.Itoa(trial.Index))
		if err := publishEvidence(folder, *observation, config); err != nil {
			return err
		}
	}
	_, err = file.Write(line)
	return err
}

func (s FileRunStore) Load(runID string) (domain.RunConfig, []domain.TrialRecord, error) {
	path, err := runPath(s.Root, runID)
	if err != nil {
		return domain.RunConfig{}, nil, err
	}
	config, err := LoadRunConfig(filepath.Join(path, "config.toml"), RunOverrides{})
	if err != nil {
		return config, nil, err
	}
	file, err := os.Open(filepath.Join(path, "trials.jsonl"))
	if err != nil {
		return config, nil, err
	}
	defer file.Close()
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_SH); err != nil {
		return config, nil, err
	}
	records, err := readRecords(file, runID)
	return config, records, err
}

func (s FileRunStore) WriteResult(result domain.RunResult) error {
	path, err := runPath(s.Root, result.RunID)
	if err != nil {
		return err
	}
	text, err := encodeJSON(result, "  ")
	if err != nil {
		return err
	}
	return atomicWrite(filepath.Join(path, "result.json"), text)
}

// ReadResult returns a stored result and its JSON text.
func (s FileRunStore) ReadResult(runID string) (domain.RunResult, []byte, error) {
	var result domain.RunResult
	path, err := runPath(s.Root, runID)
	if err != nil {
		return result, nil, err
	}
	text, err := os.ReadFile(filepath.Join(path, "result.json"))
	if err != nil {
		return result, nil, err
	}
	return result, text, json.Unmarshal(text, &result)
}

// Purge deletes a run and everything it recorded.
func (s FileRunStore) Purge(runID string) error {
	path, err := runPath(s.Root, runID)
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err != nil {
		return err
	}
	return os.RemoveAll(path)
}
