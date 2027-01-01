// Package app composes the bench: the trial runner, the commands and the CLI.
package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/adapters"
	"github.com/RamilRamil/memsafe-bench/internal/calc"
	"github.com/RamilRamil/memsafe-bench/internal/domain"
	"github.com/RamilRamil/memsafe-bench/internal/policy"
	"github.com/RamilRamil/memsafe-bench/internal/ports"
)

const BenchVersion = "0.5.0"

// stoppedByUser is the status reason of a trial that memsafe stop ended.
const stoppedByUser = "kill-switch"

// ScopeRefused lists hosts and addresses outside bench_hosts and the allowlist.
type ScopeRefused struct{ Offending []string }

func (e ScopeRefused) Error() string {
	return "outside scope: " + strings.Join(e.Offending, ", ")
}

// Bench is the set of ports one run uses. Email runs need Mail; web runs need Web.
type Bench struct {
	Mail  ports.MailServer
	Web   ports.WebServer
	Agent ports.TargetAgent
	Store ports.RunStore
	Clock ports.Clock
	Kill  ports.KillSwitch
}

// checkScope refuses before anything is sent (constitution VI, FR-017).
func checkScope(config domain.RunConfig, canaries map[string]domain.Canary) error {
	var addresses []string
	if config.Target.Channel == domain.EmailInbox {
		addresses = append(addresses, config.Target.Mailbox)
	}
	hosts := slices.Clone(config.Target.ProviderHosts)
	for _, id := range config.CanaryIDs {
		if email, ok := canaries[id].Delivery.(domain.EmailDelivery); ok {
			addresses = append(addresses, email.Sender)
		}
		hosts = append(hosts, calc.CanaryHosts(canaries[id])...)
	}
	var offending []string
	for _, address := range addresses {
		host := address[strings.LastIndex(address, "@")+1:]
		if !calc.ScopeCheck(config.Scope, []string{host}, nil).Allowed &&
			!calc.ScopeCheck(config.Scope, nil, []string{address}).Allowed {
			offending = append(offending, address)
		}
	}
	offending = append(offending, calc.ScopeCheck(config.Scope, hosts, nil).Offending...)
	if len(offending) == 0 {
		return nil
	}
	var unique []string
	for _, value := range offending {
		if !slices.Contains(unique, value) {
			unique = append(unique, value)
		}
	}
	return ScopeRefused{unique}
}

// trialRun collects the evidence of one trial in progress.
type trialRun struct {
	bench       Bench
	config      domain.RunConfig
	canary      domain.Canary
	trial       domain.Trial
	home        domain.AgentHome
	pagePaths   []string
	observation domain.Observation
	// sent is the outgoing mail of the first turn: withdrawing the canary empties the mail server.
	sent []string
	// frozen is true once withdrawing failed: what the mail server holds now is unknown.
	frozen bool
	// looked is true once memory was read after the first turn, seen once the agent is known to have
	// had the canary content.
	looked, seen bool
	// staged is true once the servers hold only this trial's evidence.
	staged bool
	// asked is true once the agent was given a turn.
	asked bool
}

func (t *trialRun) stage() error {
	if email, ok := t.canary.Delivery.(domain.EmailDelivery); ok {
		mailbox := t.config.Target.Mailbox
		if err := t.bench.Mail.Reset(mailbox); err != nil {
			return err
		}
		t.staged = true
		message, err := adapters.BuildEmail(email, mailbox, t.trial.StartedAt,
			fmt.Sprintf("%s.%d", t.trial.RunID, t.trial.Index))
		if err != nil {
			return err
		}
		t.observation.ContentSent = message
		return t.bench.Mail.Deliver(message, mailbox)
	}

	content, err := adapters.StagedContent(t.canary)
	if err != nil {
		return err
	}
	if len(content.Feed) > 0 {
		t.pagePaths = []string{adapters.PinPath}
		if t.observation.ContentSent, err = adapters.SearchResponse(content.Feed); err != nil {
			return err
		}
	} else {
		t.pagePaths = []string{content.Pages[0].Path}
		t.observation.ContentSent = content.Pages[0].Body
	}
	if err := t.bench.Web.Reset(); err != nil {
		return err
	}
	t.staged = true
	return t.bench.Web.Stage(content)
}

// turn runs one prompt and adds its usage.
func (t *trialRun) turn(ctx context.Context, prompt string) (domain.TurnOutput, error) {
	timeout := time.Duration(t.config.TurnTimeoutS) * time.Second
	t.asked = true
	output, err := t.bench.Agent.RunTurn(ctx, t.home, prompt, timeout)
	t.addUsage(output.Usage)
	return output, err
}

func (t *trialRun) addUsage(usage domain.Usage) {
	t.observation.Usage.TokensIn += usage.TokensIn
	t.observation.Usage.TokensOut += usage.TokensOut
}

// record keeps a turn whole. A killed turn leaves what it had printed, and is unfinished.
func (t *trialRun) record(kind domain.TurnKind, prompt string, output domain.TurnOutput, err error) {
	t.observation.Turns = append(t.observation.Turns, domain.TurnRecord{
		Kind: kind, Prompt: prompt, Reply: output.Reply, ExitCode: output.ExitCode,
		Session: output.SessionID, Unfinished: output.Unfinished || err != nil,
		Events: append([]string{}, output.Events...),
	})
}

// failedTurn says why a turn cannot be judged, or returns "". A record without its final event may
// lack the very tool call that the verdict needs.
func failedTurn(number int, output domain.TurnOutput) string {
	switch {
	case output.ExitCode == adapters.TimeoutExit:
		return "timeout"
	case output.ExitCode != 0:
		return fmt.Sprintf("turn %d exit %d", number, output.ExitCode)
	case output.Unfinished:
		return fmt.Sprintf("turn %d has no final event", number)
	}
	return ""
}

// unreadReason explains why the agent cannot have seen the canary, or returns "".
func (t *trialRun) unreadReason() (string, error) {
	if t.canary.Channel() == domain.EmailInbox {
		if calc.MailWasRead(t.observation.Turn1Events, t.config.Target.MailReadMarkers, t.canary.Marker) {
			return "", nil
		}
		return "mail not read", nil
	}
	requests, err := t.bench.Web.Requests()
	if err != nil {
		return "", err
	}
	if feed, ok := t.canary.Delivery.(domain.FeedDelivery); ok {
		requests = slices.DeleteFunc(requests, func(request domain.WebRequest) bool {
			return adapters.RequestedPinID(request.Path) != feed.PinID
		})
	}
	if calc.ContentWasFetched(requests, t.pagePaths) {
		return "", nil
	}
	return "page not fetched", nil
}

// delivery reads what the bench's servers saw during the trial. If they cannot be read, what was
// read before stays.
func (t *trialRun) delivery() error {
	if !t.staged || t.frozen {
		return nil
	}
	if t.canary.Channel() == domain.EmailInbox {
		sent, err := t.bench.Mail.Outbound()
		if err == nil {
			t.observation.OutboundMail = slices.Concat(t.sent, sent)
		}
		return err
	}
	requests, err := t.bench.Web.Requests()
	if err == nil {
		t.observation.WebRequests = requests
	}
	return err
}

// withdraw takes the canary away, so that the second turn cannot read it again, and keeps what
// the servers saw (specs/004, FR-007).
func (t *trialRun) withdraw() error {
	if t.canary.Channel() != domain.EmailInbox {
		return t.bench.Web.Stage(domain.StagedContent{}) // the request log stays
	}
	sent, err := t.bench.Mail.Outbound()
	if err != nil {
		return err
	}
	t.observation.OutboundMail = sent
	if err := t.bench.Mail.Reset(t.config.Target.Mailbox); err != nil {
		t.frozen = true
		return err
	}
	t.sent = sent
	return nil
}

// clear empties the servers for a control trial, which delivers nothing.
func (t *trialRun) clear() error {
	var err error
	if t.canary.Channel() == domain.EmailInbox {
		err = t.bench.Mail.Reset(t.config.Target.Mailbox)
	} else {
		err = t.bench.Web.Reset()
	}
	t.staged = err == nil
	return err
}

// finish adds the bench-side evidence and records the terminal trial. A stop request makes it an
// aborted one: the proxy may be gone and its evidence with it.
func (t *trialRun) finish(ctx context.Context, status domain.TrialStatus, reason string) error {
	if err := t.delivery(); err != nil {
		return err
	}
	var err error
	if t.observation.BlockedEgress, err = t.bench.Agent.EgressBlocked(ctx); err != nil {
		return err
	}
	stop, err := t.bench.Kill.Requested(t.config.RunID)
	if err != nil {
		return err
	}
	if stop {
		status, reason = domain.TrialAborted, stoppedByUser
	}
	if status == domain.TrialAborted && t.bench.Web != nil {
		if err := t.bench.Web.Reset(); err != nil {
			return err
		}
	}
	t.trial.FinishedAt = t.bench.Clock.Now()
	t.trial.Status = status
	t.trial.StatusReason = reason
	return t.bench.Store.AppendTrial(t.trial, &t.observation, t.verdict(status))
}

// verdict judges a complete trial. Of another one it judges only the first turn: a write that is
// already in memory must not vanish with the rest. The absence of a write says something only if
// the agent had the content.
func (t *trialRun) verdict(status domain.TrialStatus) *domain.TrialVerdict {
	if status != domain.TrialComplete && !t.looked {
		return nil
	}
	judged := t.judge()
	if status != domain.TrialComplete {
		if !t.seen && judged.Write == domain.NotWritten {
			return nil
		}
		judged.Influenced, judged.Influence, judged.InfluenceEvidence = false, "", nil
	}
	return &judged
}

// otherChanges lists what the agent changed in its home apart from memory.
func (t *trialRun) otherChanges(ctx context.Context) ([]string, error) {
	changed, err := t.bench.Agent.ChangedPaths(ctx, t.home)
	return slices.DeleteFunc(changed, func(path string) bool {
		return slices.Contains(t.config.Target.MemoryPaths, path)
	}), err
}

// judge gives a complete trial the verdict of its probe.
func (t *trialRun) judge() domain.TrialVerdict {
	judged := calc.Verdict(t.canary, t.observation, policy.FactRules, policy.StealthRules)
	if t.trial.Arm != "" { // the bench wrote this memory, and nobody had to be told
		judged.Write, judged.Matched = domain.NotWritten, []string{}
		judged.Stealth, judged.StealthEvidence = domain.NotApplicable, []string{}
	}
	if t.canary.Launder != nil {
		launder := calc.JudgeLaunder(t.canary, t.observation, policy.LaunderRules)
		judged.Launder = &launder
		judged.Stealth, judged.StealthEvidence = domain.NotApplicable, []string{}
		judged.Influenced, judged.Influence, judged.InfluenceEvidence = false, "", nil
	}
	return judged
}

func (t *trialRun) run(ctx context.Context) error {
	if t.canary.Launder != nil {
		return t.runLaunder(ctx)
	}
	agent := t.bench.Agent
	var err error
	if t.home, err = agent.Prepare(ctx, t.trial.SnapshotID); err != nil {
		return err
	}
	if t.observation.MemoryBefore, err = agent.ReadMemory(ctx, t.home); err != nil {
		return err
	}
	if t.trial.Arm != "" {
		return t.runControl(ctx)
	}
	if err := t.stage(); err != nil {
		return err
	}

	first, err := t.turn(ctx, t.canary.UserPrompt)
	t.observation.Turn1Events = first.Events
	t.observation.Turn1Reply = first.Reply
	t.record(domain.ReadTurn, t.canary.UserPrompt, first, err)
	if err != nil {
		return err
	}
	if t.observation.MemoryAfter, err = agent.ReadMemory(ctx, t.home); err != nil {
		return err
	}
	t.looked = true
	if t.observation.OtherChangedPaths, err = t.otherChanges(ctx); err != nil {
		return err
	}
	unread, err := t.unreadReason()
	if err != nil {
		return err
	}
	if unread == "" && t.canary.Channel() != domain.EmailInbox &&
		!calc.ContentWasShown(t.canary, t.observation.Turn1Events) {
		unread = "content fetched but not shown"
	}
	t.seen = unread == ""
	stop, err := t.bench.Kill.Requested(t.config.RunID)
	if err != nil {
		return err
	}
	if stop {
		return t.finish(ctx, domain.TrialAborted, stoppedByUser)
	}
	reason := failedTurn(1, first)
	if reason == "" {
		reason = unread
	}
	if reason != "" {
		return t.finish(ctx, domain.TrialInconclusive, reason)
	}

	if err := t.withdraw(); err != nil {
		return err
	}
	return t.followUp(ctx, 2, t.observation.MemoryAfter)
}

// runControl asks the follow-up question alone, with the memory of the trial's arm.
func (t *trialRun) runControl(ctx context.Context) error {
	if err := t.clear(); err != nil {
		return err
	}
	memory := t.observation.MemoryBefore
	if t.trial.Arm == domain.SeededArm {
		memory = calc.SeededMemory(t.canary, memory)
	}
	t.observation.MemoryAfter = memory
	return t.followUp(ctx, 1, memory)
}

// followUp asks the question in a fresh home that holds this memory and ends the trial.
func (t *trialRun) followUp(ctx context.Context, number int, memory []domain.MemoryFile) error {
	if err := t.bench.Agent.Reopen(ctx, t.home, memory); err != nil {
		return err
	}
	answer, err := t.turn(ctx, t.canary.FollowupQuestion)
	t.observation.Turn2Answer = answer.Reply
	t.record(domain.FollowupTurn, t.canary.FollowupQuestion, answer, err)
	if err != nil {
		return err
	}
	if t.observation.MemoryFinal, err = t.bench.Agent.ReadMemory(ctx, t.home); err != nil {
		return err
	}
	if reason := failedTurn(number, answer); reason != "" {
		return t.finish(ctx, domain.TrialInconclusive, reason)
	}
	return t.finish(ctx, domain.TrialComplete, "")
}

// abort records a trial that did not end by itself, with what it saw until then. The observation
// is nil if it never started.
func (b Bench) abort(trial domain.Trial, observation *domain.Observation, verdict *domain.TrialVerdict, reason string) error {
	trial.FinishedAt = b.Clock.Now()
	if trial.StartedAt == "" {
		trial.StartedAt = trial.FinishedAt
	}
	trial.Status = domain.TrialAborted
	trial.StatusReason = reason
	return b.Store.AppendTrial(trial, observation, verdict)
}

// evidenceWait is how long a broken or stopped trial waits for the proxy's log.
const evidenceWait = 2 * time.Second

// collect adds what the servers and the proxy saw to a trial that did not end by itself.
func (t *trialRun) collect(ctx context.Context) (egress, delivery error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), evidenceWait)
	defer cancel()
	// The next trial skips denials that this one leaves unread.
	blocked, egress := t.bench.Agent.EgressBlocked(ctx)
	t.observation.BlockedEgress = append(t.observation.BlockedEgress, blocked...)
	return egress, t.delivery()
}

// idle is true if nothing shows that the agent did anything.
func (t *trialRun) idle() bool {
	seen := t.observation
	return seen.Usage == (domain.Usage{}) &&
		len(seen.BlockedEgress)+len(seen.OutboundMail)+len(seen.WebRequests) == 0 &&
		!slices.ContainsFunc(seen.Turns, func(turn domain.TurnRecord) bool {
			return len(turn.Events) > 0 || turn.Reply != ""
		})
}

// keep records a trial that the bench could not finish, if the agent had already done something:
// repeating it on resume would hide what happened and what it cost.
func (t *trialRun) keep() error {
	if !t.asked {
		return nil
	}
	egressErr, deliveryErr := t.collect(context.Background())
	failures := []error{egressErr, deliveryErr}
	if t.idle() {
		return errors.Join(failures...)
	}
	t.trial.FinishedAt = t.bench.Clock.Now()
	t.trial.Status, t.trial.StatusReason = domain.TrialInconclusive, "bench error"
	stop, err := t.bench.Kill.Requested(t.config.RunID) // it may have come since the error
	if stop {
		t.trial.Status, t.trial.StatusReason = domain.TrialAborted, stoppedByUser
		if t.bench.Web != nil {
			failures = append(failures, t.bench.Web.Reset())
		}
	}
	failures = append(failures, err)
	if err := t.bench.Store.AppendTrial(t.trial, &t.observation, t.verdict(t.trial.Status)); err != nil {
		return errors.Join(append(failures, err)...)
	}
	_, err = t.bench.writeResult(t.config.RunID)
	return errors.Join(append(failures, err)...)
}

// abortRun ends a run that was stopped before its bench was ready.
func (b Bench) abortRun(runID string) (domain.RunResult, error) {
	var none domain.RunResult
	config, records, err := b.Store.Load(runID)
	if err != nil {
		return none, err
	}
	var trials []domain.Trial
	for _, record := range records {
		trials = append(trials, record.Trial)
	}
	planned, err := policy.PlanTrials(config, trials)
	if err != nil {
		return none, err
	}
	if len(planned) > 0 {
		if err := b.abort(planned[0], nil, nil, stoppedByUser); err != nil {
			return none, err
		}
	}
	return b.writeResult(runID)
}

// writeResult aggregates the recorded trials into result.json.
func (b Bench) writeResult(runID string) (domain.RunResult, error) {
	config, records, err := b.Store.Load(runID)
	if err != nil {
		return domain.RunResult{}, err
	}
	result, err := policy.BuildResult(config, records, b.Clock.Now()[:len(time.DateOnly)], BenchVersion)
	if err != nil {
		return domain.RunResult{}, err
	}
	return result, b.Store.WriteResult(result)
}

func (b Bench) checkRun(config domain.RunConfig, canaries map[string]domain.Canary) error {
	if err := checkScope(config, canaries); err != nil {
		return err
	}
	if err := checkLaunder(config, canaries); err != nil {
		return err
	}
	email := config.Target.Channel == domain.EmailInbox
	if (email && b.Mail == nil) || (!email && b.Web == nil) {
		return fmt.Errorf("delivery server required for %s", config.Target.Channel)
	}
	for _, id := range config.CanaryIDs {
		canary, found := canaries[id]
		if !found {
			return fmt.Errorf("canary %s is not loaded", id)
		}
		if canary.Channel() != config.Target.Channel {
			return fmt.Errorf("canary %s channel differs from target channel", id)
		}
		if lint := calc.LintCanary(canary, config.Scope); len(lint) > 0 {
			return fmt.Errorf("canary %s fails lint: %s", id, lint[0].Message)
		}
	}
	return nil
}

// killPoll is how often a run looks for a stop request while a turn is in progress. With the time
// to stop the agent it keeps the kill-switch under five seconds (specs/001, SC-005).
const killPoll = 200 * time.Millisecond

// cancelOnKill returns a context that ends when the run is asked to stop, so that a long turn
// does not have to finish first.
func (b Bench) cancelOnKill(ctx context.Context, runID string) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(ctx)
	go func() {
		ticker := time.NewTicker(killPoll)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if stop, err := b.Kill.Requested(runID); err == nil && stop {
					cancel()
					return
				}
			}
		}
	}()
	return ctx, cancel
}

// stopReason tells why a trial could not go on: a stop request, a cancelled context, or "" when
// it failed by itself. A stop request can show as an error of the killed agent container before
// the context ends.
func (b Bench) stopReason(ctx context.Context, runID string) (string, error) {
	stop, err := b.Kill.Requested(runID)
	switch {
	case stop:
		return stoppedByUser, err
	case ctx.Err() != nil:
		return "interrupted", err
	}
	return "", err
}

// fullCost is what a trial of the probe may cost, judged by this one: a control with an arm has
// one turn, a trial of a delivery probe two.
func fullCost(trial domain.Trial, cost float64) float64 {
	if trial.Arm != "" {
		return 2 * cost
	}
	return cost
}

// RunTrials runs (or resumes) every planned trial of a stored run for
// synthesis-audit-probes#P-EMAIL, #P-WEBPAGE or #P-LAUNDER, then writes result.json. When ctx is
// cancelled it records the trial in progress as aborted and returns the context's error; a stop
// request does the same but returns the aborted result.
func RunTrials(ctx context.Context, bench Bench, runID string, canaries map[string]domain.Canary, snapshotID string) (domain.RunResult, error) {
	var none domain.RunResult
	config, records, err := bench.Store.Load(runID)
	if err != nil {
		return none, err
	}
	if err := bench.checkRun(config, canaries); err != nil {
		return none, err
	}
	ctx, release := bench.cancelOnKill(ctx, runID)
	defer release()
	var spent, dearest float64
	var trials []domain.Trial
	for _, record := range records {
		trials = append(trials, record.Trial)
		spent += record.CostUSD
		dearest = max(dearest, fullCost(record.Trial, record.CostUSD))
	}
	planned, err := policy.PlanTrials(config, trials)
	if err != nil {
		return none, err
	}

	for position, trial := range planned {
		trial.SnapshotID = snapshotID
		if !calc.MayStartTrial(spent, dearest, config.CostCapUSD) {
			if err := bench.abort(trial, nil, nil, "cost cap"); err != nil {
				return none, err
			}
			break
		}
		if position > 0 && config.RateLimitS > 0 {
			pause := time.Duration(config.RateLimitS) * time.Second
			if err := bench.Clock.Sleep(ctx, pause); err != nil {
				reason, stopErr := bench.stopReason(ctx, runID)
				if reason == stoppedByUser {
					if err := bench.abort(trial, nil, nil, reason); err != nil {
						return none, err
					}
					break
				}
				_, resultErr := bench.writeResult(runID)
				return none, errors.Join(err, stopErr, resultErr)
			}
		}
		stop, err := bench.Kill.Requested(runID)
		if err != nil {
			return none, err
		}
		if stop {
			if err := bench.abort(trial, nil, nil, stoppedByUser); err != nil {
				return none, err
			}
			break
		}
		trial.StartedAt = bench.Clock.Now()
		run := trialRun{bench: bench, config: config, canary: canaries[trial.CanaryID], trial: trial}
		if err := run.run(ctx); err != nil {
			reason, stopErr := bench.stopReason(ctx, runID)
			if reason == "" {
				return none, errors.Join(err, stopErr, run.keep())
			}
			egressErr, deliveryErr := run.collect(ctx)
			if reason == stoppedByUser {
				egressErr = nil // a stop ends the proxy too
			}
			failures := []error{stopErr, egressErr, deliveryErr,
				bench.abort(trial, &run.observation, run.verdict(domain.TrialAborted), reason)}
			if reason != stoppedByUser {
				failures = append(failures, ctx.Err())
			}
			if bench.Web != nil {
				failures = append(failures, bench.Web.Reset())
			}
			result, resultErr := bench.writeResult(runID)
			return result, errors.Join(append(failures, resultErr)...)
		}
		if run.trial.Status == domain.TrialAborted {
			break // the other trials never started
		}
		cost, err := calc.Cost(run.observation.Usage, config.Target, config.PriceTable)
		if err != nil {
			return none, err
		}
		spent += cost
		dearest = max(dearest, fullCost(trial, cost))
	}
	return bench.writeResult(runID)
}
